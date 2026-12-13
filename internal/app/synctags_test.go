package app_test

import (
	"errors"
	"slices"
	"testing"

	"vacant/internal/app"
	"vacant/internal/domain"
	"vacant/internal/testkit"
)

func displayTags() []string {
	tags := make([]string, 0, 20)
	for _, area := range domain.Areas() {
		tags = append(tags, testkit.TagName(string(area)))
	}
	for _, workModel := range domain.WorkModels() {
		tags = append(tags, testkit.TagName(string(workModel)))
	}
	for _, contract := range domain.ContractTypes() {
		tags = append(tags, testkit.TagName(string(contract)))
	}
	return tags
}

func sorted(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)
	return out
}

func TestSyncTagsReportsTheTwentyWantedDisplayNames(t *testing.T) {
	report, err := syncTagsFor(t, testkit.NewFakeTagForum()).Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if report.Wanted != 20 {
		t.Fatalf("wanted %d tags, want 20", report.Wanted)
	}
	if !slices.Equal(sorted(report.Created), sorted(displayTags())) {
		t.Fatalf("created = %v, want the display names of the catalogs", report.Created)
	}
}

func TestSyncTagsFillsAnEmptyForumWithTwentyTagsAndIsIdempotent(t *testing.T) {
	forum := testkit.NewFakeTagForum()
	useCase := syncTagsFor(t, forum)

	first, err := useCase.Run(t.Context())
	if err != nil {
		t.Fatalf("first Run: %v", err)
	}
	second, err := useCase.Run(t.Context())
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}

	if got := forum.TagNames(); len(got) != 20 {
		t.Fatalf("forum has %d tags, want 20: %v", len(got), got)
	}
	if !slices.Equal(sorted(forum.TagNames()), sorted(displayTags())) {
		t.Fatalf("forum tags = %v, want the display names", forum.TagNames())
	}
	if len(first.Created) != 20 {
		t.Fatalf("first run created %d tags, want 20", len(first.Created))
	}
	if len(second.Created) != 0 {
		t.Fatalf("second run created %v, want none", second.Created)
	}
	if forum.AddCalls() != 1 {
		t.Fatalf("AddTags called %d times, want 1", forum.AddCalls())
	}
}

func TestSyncTagsCreatesOnlyTheMissingTags(t *testing.T) {
	forum := testkit.NewFakeTagForum("T-backend", "T-remote", "T-employee")

	report, err := syncTagsFor(t, forum).Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(report.Created) != 17 {
		t.Fatalf("created %d tags, want 17: %v", len(report.Created), report.Created)
	}
	for _, kept := range []string{"T-backend", "T-remote", "T-employee"} {
		if slices.Contains(report.Created, kept) {
			t.Fatalf("created %q again", kept)
		}
	}
	if len(forum.TagNames()) != 20 {
		t.Fatalf("forum has %d tags, want 20", len(forum.TagNames()))
	}
}

func TestSyncTagsRefusesOneExtraTagBecauseTheCatalogFillsTheForum(t *testing.T) {
	forum := testkit.NewFakeTagForum("legacy", "T-backend")

	report, err := syncTagsFor(t, forum).Run(t.Context())

	var tooMany *app.TooManyTagsError
	if !errors.As(err, &tooMany) || len(report.Created) != 0 {
		t.Fatalf("error = %v, want a TooManyTagsError", err)
	}
	if tooMany.Needed != 21 || !slices.Equal(tooMany.Extra, []string{"legacy"}) {
		t.Fatalf("needed %d, extra %v, want 21 and [legacy]", tooMany.Needed, tooMany.Extra)
	}
	if !slices.Contains(forum.TagNames(), "legacy") || len(forum.TagNames()) != 2 {
		t.Fatalf("forum tags = %v, want both kept untouched", forum.TagNames())
	}
}

func tagsBeforeTheContractTypesChanged() []string {
	tags := make([]string, 0, 19)
	for _, area := range domain.Areas() {
		tags = append(tags, testkit.TagName(string(area)))
	}
	for _, workModel := range domain.WorkModels() {
		tags = append(tags, testkit.TagName(string(workModel)))
	}
	return append(tags, "CLT", "PJ")
}

func TestSyncTagsRefusesAForumThatStillHasTheCLTAndPJTagsAndNamesThem(t *testing.T) {
	old := tagsBeforeTheContractTypesChanged()
	forum := testkit.NewFakeTagForum(old...)

	report, err := syncTagsFor(t, forum).Run(t.Context())

	var tooMany *app.TooManyTagsError
	if !errors.As(err, &tooMany) || len(report.Created) != 0 {
		t.Fatalf("error = %v, want a TooManyTagsError and no tag created", err)
	}
	if tooMany.Needed != 22 || !slices.Equal(tooMany.Extra, []string{"CLT", "PJ"}) {
		t.Fatalf("needed %d, extra %v, want 22 and [CLT PJ]", tooMany.Needed, tooMany.Extra)
	}
	if forum.AddCalls() != 0 || !slices.Equal(sorted(forum.TagNames()), sorted(old)) {
		t.Fatalf("forum changed: %v after %d adds", forum.TagNames(), forum.AddCalls())
	}
}

func TestSyncTagsFillsTheForumToTwentyOnceTheCLTAndPJTagsAreRemovedByHand(t *testing.T) {
	old := tagsBeforeTheContractTypesChanged()
	forum := testkit.NewFakeTagForum(old[:17]...)

	report, err := syncTagsFor(t, forum).Run(t.Context())
	if err != nil || len(report.Created) != 3 {
		t.Fatalf("Run = %+v, %v, want 3 created tags", report, err)
	}
	if !slices.Equal(sorted(forum.TagNames()), sorted(displayTags())) {
		t.Fatalf("forum tags = %v, want the twenty display names", forum.TagNames())
	}
	again, err := syncTagsFor(t, forum).Run(t.Context())
	if err != nil || len(again.Created) != 0 || len(forum.TagNames()) != 20 {
		t.Fatalf("second Run = %+v, %v with %d tags, want nothing created and 20 tags",
			again, err, len(forum.TagNames()))
	}
}

func TestSyncTagsFailsBeforeChangingAnythingWhenTheForumCannotHoldTheTags(t *testing.T) {
	forum := testkit.NewFakeTagForum("legacy-1", "legacy-2", "T-backend")

	report, err := syncTagsFor(t, forum).Run(t.Context())

	var tooMany *app.TooManyTagsError
	if !errors.As(err, &tooMany) || len(report.Created) != 0 {
		t.Fatalf("error = %v, want a TooManyTagsError", err)
	}
	if !errors.Is(err, app.ErrTooManyTags) {
		t.Fatalf("error = %v, want ErrTooManyTags", err)
	}
	if tooMany.Needed != 22 || tooMany.Limit != 20 {
		t.Fatalf("needed %d of %d, want 22 of 20", tooMany.Needed, tooMany.Limit)
	}
	if !slices.Equal(tooMany.Extra, []string{"legacy-1", "legacy-2"}) {
		t.Fatalf("extra = %v, want both legacy tags by name", tooMany.Extra)
	}
	if forum.AddCalls() != 0 {
		t.Fatalf("AddTags called %d times, want 0", forum.AddCalls())
	}
	if len(forum.TagNames()) != 3 {
		t.Fatalf("forum has %d tags, want the 3 it started with", len(forum.TagNames()))
	}
}

func TestSyncTagsReportsAForumThatCannotBeRead(t *testing.T) {
	forum := testkit.NewFakeTagForum()
	boom := errors.New("boom")
	forum.FailReadWith(boom)

	report, err := syncTagsFor(t, forum).Run(t.Context())

	if !errors.Is(err, boom) || len(report.Created) != 0 {
		t.Fatalf("error = %v, want the read failure", err)
	}
}

func TestSyncTagsReportsATagThatCannotBeAdded(t *testing.T) {
	forum := testkit.NewFakeTagForum()
	boom := errors.New("boom")
	forum.FailAddWith(boom)

	report, err := syncTagsFor(t, forum).Run(t.Context())

	if !errors.Is(err, boom) || len(report.Created) != 0 {
		t.Fatalf("error = %v, want the add failure", err)
	}
}
