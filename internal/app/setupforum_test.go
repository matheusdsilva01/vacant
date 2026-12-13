package app_test

import (
	"errors"
	"slices"
	"testing"

	"vacant/internal/app"
	"vacant/internal/testkit"
)

func TestSetupForumCreatesTheTagsInAFreshForum(t *testing.T) {
	inspector := testkit.NewFakeForumInspector()
	forum := testkit.NewFakeTagForum()

	report, err := app.NewSetupForum(inspector, syncTagsFor(t, forum)).Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(report.Missing) != 0 {
		t.Fatalf("missing = %v, want none", report.Missing)
	}
	if len(report.Tags.Created) != 20 || len(forum.TagNames()) != 20 {
		t.Fatalf("created %d, forum has %d, want 20 and 20", len(report.Tags.Created), len(forum.TagNames()))
	}
}

func TestSetupForumRunTwiceChangesNothingTheSecondTime(t *testing.T) {
	forum := testkit.NewFakeTagForum()
	setup := app.NewSetupForum(testkit.NewFakeForumInspector(), syncTagsFor(t, forum))
	first, err := setup.Run(t.Context())
	if err != nil || len(first.Tags.Created) != 20 {
		t.Fatalf("first Run = %+v, %v; want 20 tags created", first, err)
	}

	second, err := setup.Run(t.Context())
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}

	if len(second.Tags.Created) != 0 {
		t.Fatalf("second run created %v, want none", second.Tags.Created)
	}
	if forum.AddCalls() != 1 || len(forum.TagNames()) != 20 {
		t.Fatalf("AddTags called %d times and forum has %d tags, want 1 and 20", forum.AddCalls(), len(forum.TagNames()))
	}
}

func TestSetupForumListsEveryMissingPermissionAndChangesNothing(t *testing.T) {
	inspector := testkit.NewFakeForumInspector("ManageChannels", "ViewChannel")
	forum := testkit.NewFakeTagForum()

	report, err := app.NewSetupForum(inspector, syncTagsFor(t, forum)).Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if !slices.Equal(report.Missing, []string{"ManageChannels", "ViewChannel"}) {
		t.Fatalf("missing = %v, want both permissions", report.Missing)
	}
	if len(forum.TagNames()) != 0 || forum.AddCalls() != 0 {
		t.Fatalf("forum changed: %v after %d adds", forum.TagNames(), forum.AddCalls())
	}
}

func TestSetupForumNamesTheExtraTagBecauseTheCatalogFillsTheForum(t *testing.T) {
	forum := testkit.NewFakeTagForum("legacy")

	report, err := app.NewSetupForum(testkit.NewFakeForumInspector(), syncTagsFor(t, forum)).Run(t.Context())

	var tooMany *app.TooManyTagsError
	if !errors.As(err, &tooMany) || !slices.Equal(tooMany.Extra, []string{"legacy"}) {
		t.Fatalf("Run error = %v, want a TooManyTagsError naming legacy", err)
	}
	if len(report.Tags.Created) != 0 {
		t.Fatalf("created %v, want no tag", report.Tags.Created)
	}
}

func TestSetupForumNamesTheCLTAndPJTagsOfAForumSetUpBeforeTheContractTypesChanged(t *testing.T) {
	forum := testkit.NewFakeTagForum(tagsBeforeTheContractTypesChanged()...)

	report, err := app.NewSetupForum(testkit.NewFakeForumInspector(), syncTagsFor(t, forum)).Run(t.Context())

	var tooMany *app.TooManyTagsError
	if !errors.As(err, &tooMany) || !slices.Equal(tooMany.Extra, []string{"CLT", "PJ"}) {
		t.Fatalf("Run error = %v, want a TooManyTagsError naming CLT and PJ", err)
	}
	if len(report.Tags.Created) != 0 || forum.AddCalls() != 0 || len(forum.TagNames()) != 19 {
		t.Fatalf("setup changed the forum: %v, %d adds", forum.TagNames(), forum.AddCalls())
	}
}

func TestSetupForumReportsAnInspectionFailure(t *testing.T) {
	boom := errors.New("boom")
	inspector := testkit.NewFakeForumInspector()
	inspector.FailWith(boom)
	forum := testkit.NewFakeTagForum()

	report, err := app.NewSetupForum(inspector, syncTagsFor(t, forum)).Run(t.Context())

	if !errors.Is(err, boom) || len(report.Missing) != 0 {
		t.Fatalf("Run = %+v, %v; want the inspection failure", report, err)
	}
	if forum.AddCalls() != 0 {
		t.Fatalf("AddTags called %d times, want 0", forum.AddCalls())
	}
}

func TestSetupForumPassesOnTheTagSyncFailure(t *testing.T) {
	forum := testkit.NewFakeTagForum("legacy-1", "legacy-2", "T-backend")

	report, err := app.NewSetupForum(testkit.NewFakeForumInspector(), syncTagsFor(t, forum)).Run(t.Context())

	var tooMany *app.TooManyTagsError
	if !errors.As(err, &tooMany) || len(report.Tags.Created) != 0 {
		t.Fatalf("Run = %+v, %v; want a TooManyTagsError", report, err)
	}
}
