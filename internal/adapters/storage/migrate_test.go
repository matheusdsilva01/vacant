package storage

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"testing/fstest"
)

func memoryDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file::memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	return db
}

func versionOf(t *testing.T, db *sql.DB) int {
	t.Helper()
	var version int
	if err := db.QueryRowContext(context.Background(), "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	return version
}

func markers(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), "SELECT name FROM marker ORDER BY rowid")
	if err != nil {
		t.Fatalf("read markers: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close rows: %v", err)
		}
	}()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	return out
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var count int
	query := "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?"
	if err := db.QueryRowContext(context.Background(), query, name).Scan(&count); err != nil {
		t.Fatalf("look for table %s: %v", name, err)
	}
	return count == 1
}

func file(sqlText string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(sqlText)}
}

func twoMigrations() fstest.MapFS {
	return fstest.MapFS{
		"0001_first.sql":  file("CREATE TABLE marker (name TEXT NOT NULL);\nINSERT INTO marker (name) VALUES ('one');"),
		"0002_second.sql": file("INSERT INTO marker (name) VALUES ('two');"),
	}
}

func TestApplyMigrationsRunsEveryFileInOrderAndSetsTheVersion(t *testing.T) {
	db := memoryDB(t)
	if err := applyMigrations(context.Background(), db, twoMigrations()); err != nil {
		t.Fatalf("applyMigrations: %v", err)
	}
	if got := markers(t, db); !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("markers %v, want [one two]", got)
	}
	if got := versionOf(t, db); got != 2 {
		t.Fatalf("user_version %d, want 2", got)
	}
}

func TestApplyMigrationsSkipsTheOnesAlreadyApplied(t *testing.T) {
	db := memoryDB(t)
	first := fstest.MapFS{"0001_first.sql": twoMigrations()["0001_first.sql"]}
	if err := applyMigrations(context.Background(), db, first); err != nil {
		t.Fatalf("first run: %v", err)
	}
	for range 2 {
		if err := applyMigrations(context.Background(), db, twoMigrations()); err != nil {
			t.Fatalf("later run: %v", err)
		}
	}
	if got := markers(t, db); !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("markers %v, want [one two] with no repeat", got)
	}
	if got := versionOf(t, db); got != 2 {
		t.Fatalf("user_version %d, want 2", got)
	}
}

func TestApplyMigrationsRollsBackAFailingFileWithItsVersion(t *testing.T) {
	db := memoryDB(t)
	migrations := twoMigrations()
	migrations["0003_broken.sql"] = file("CREATE TABLE half (x INTEGER);\nSELECT * FROM no_such_table;")
	err := applyMigrations(context.Background(), db, migrations)
	if err == nil {
		t.Fatal("a failing migration did not fail the run")
	}
	if got := versionOf(t, db); got != 2 {
		t.Fatalf("user_version %d, want 2: the failing file must not count", got)
	}
	if tableExists(t, db, "half") {
		t.Fatal("the failing migration left a table behind")
	}
	if got := markers(t, db); !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("markers %v, want the first two files kept", got)
	}
}

func TestApplyMigrationsNamesTheFailingFile(t *testing.T) {
	db := memoryDB(t)
	err := applyMigrations(context.Background(), db, fstest.MapFS{"0001_broken.sql": file("NOT SQL AT ALL;")})
	if err == nil || !errors.Is(err, ErrMigrationFailed) {
		t.Fatalf("error %v, want ErrMigrationFailed", err)
	}
}

func TestApplyMigrationsRejectsAnInvalidSet(t *testing.T) {
	cases := []struct {
		name string
		fs   fstest.MapFS
	}{
		{"no file", fstest.MapFS{}},
		{"only other files", fstest.MapFS{"README.md": file("notes")}},
		{"a gap in the numbers", fstest.MapFS{"0001_a.sql": file("SELECT 1;"), "0003_c.sql": file("SELECT 1;")}},
		{"numbers that do not start at one", fstest.MapFS{"0002_b.sql": file("SELECT 1;")}},
		{"the same number twice", fstest.MapFS{"0001_a.sql": file("SELECT 1;"), "0001_b.sql": file("SELECT 1;")}},
		{"a name without a number", fstest.MapFS{"init.sql": file("SELECT 1;")}},
		{"a number that is too short", fstest.MapFS{"1_init.sql": file("SELECT 1;")}},
		{"a name without a description", fstest.MapFS{"0001.sql": file("SELECT 1;")}},
		{"capital letters in the name", fstest.MapFS{"0001_Init.sql": file("SELECT 1;")}},
		{"an empty file", fstest.MapFS{"0001_empty.sql": file("  \n")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := memoryDB(t)
			err := applyMigrations(context.Background(), db, c.fs)
			if !errors.Is(err, ErrInvalidMigrations) {
				t.Fatalf("error %v, want ErrInvalidMigrations", err)
			}
			if got := versionOf(t, db); got != 0 {
				t.Fatalf("user_version %d, want 0: nothing may run", got)
			}
		})
	}
}

func TestApplyMigrationsRefusesADatabaseNewerThanTheBinary(t *testing.T) {
	db := memoryDB(t)
	setVersion, err := db.ExecContext(context.Background(), "PRAGMA user_version = 7")
	if err != nil || setVersion == nil {
		t.Fatalf("set version: %v", err)
	}
	err = applyMigrations(context.Background(), db, twoMigrations())
	if !errors.Is(err, ErrDatabaseNewer) {
		t.Fatalf("error %v, want ErrDatabaseNewer", err)
	}
	if got := versionOf(t, db); got != 7 {
		t.Fatalf("user_version %d, want 7 unchanged", got)
	}
}

func TestApplyMigrationsStopsOnACancelledContext(t *testing.T) {
	db := memoryDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := applyMigrations(ctx, db, twoMigrations()); !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want context.Canceled", err)
	}
	if tableExists(t, db, "marker") {
		t.Fatal("a cancelled run applied a migration")
	}
}

func TestApplyMigrationsFailsWhenTheDatabaseIsClosed(t *testing.T) {
	db := memoryDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := applyMigrations(context.Background(), db, twoMigrations()); err == nil {
		t.Fatal("a closed database was migrated")
	}
}
