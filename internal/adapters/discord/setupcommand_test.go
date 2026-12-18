package discord_test

import (
	"errors"
	"testing"

	"vacant/internal/adapters/discord"
	"vacant/internal/app"
	"vacant/internal/testkit"
)

func syncTagsFor(t *testing.T, forum app.TagForum) *app.SyncTags {
	t.Helper()
	names, err := app.NewTagNames(testkit.TagMessages())
	if err != nil {
		t.Fatalf("NewTagNames: %v", err)
	}
	return app.NewSyncTags(forum, names, testkit.TagEmoji(t))
}

func setupCommandFor(t *testing.T, inspector app.ForumInspector, forum app.TagForum) discord.Command {
	t.Helper()
	return discord.NewSetupCommand(app.NewSetupForum(inspector, syncTagsFor(t, forum)))
}

func TestSetupCommandIsNamedSetup(t *testing.T) {
	command := setupCommandFor(t, testkit.NewFakeForumInspector(), testkit.NewFakeTagForum())

	if command.Name != "setup" || command.Handler == nil {
		t.Fatalf("command = %+v, want setup with a handler", command)
	}
}

func TestSetupCommandSummarizesTheTagsItCreatedInAFreshForum(t *testing.T) {
	forum := testkit.NewFakeTagForum()
	command := setupCommandFor(t, testkit.NewFakeForumInspector(), forum)

	reply, err := command.Handler(t.Context(), discord.Call{})
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	if reply.Key != discord.MessageSetupDone {
		t.Fatalf("reply key = %q, want %q", reply.Key, discord.MessageSetupDone)
	}
	if reply.Values["created"] != "20" || reply.Values["total"] != "20" {
		t.Fatalf("values = %v, want 20 created of 20", reply.Values)
	}
	if len(forum.TagNames()) != 20 {
		t.Fatalf("forum has %d tags, want 20", len(forum.TagNames()))
	}
}

func TestSetupCommandRunTwiceChangesNothingTheSecondTime(t *testing.T) {
	forum := testkit.NewFakeTagForum()
	command := setupCommandFor(t, testkit.NewFakeForumInspector(), forum)
	first, err := command.Handler(t.Context(), discord.Call{})
	if err != nil || first.Values["created"] != "20" {
		t.Fatalf("first Handler = %+v, %v; want 20 created", first, err)
	}

	reply, err := command.Handler(t.Context(), discord.Call{})
	if err != nil {
		t.Fatalf("second Handler: %v", err)
	}

	if reply.Values["created"] != "0" || forum.AddCalls() != 1 || len(forum.TagNames()) != 20 {
		t.Fatalf("second run = %v, %d adds, %d tags; want 0 created, 1 add, 20 tags",
			reply.Values, forum.AddCalls(), len(forum.TagNames()))
	}
}

func TestSetupCommandListsEveryMissingPermission(t *testing.T) {
	forum := testkit.NewFakeTagForum()
	command := setupCommandFor(t, testkit.NewFakeForumInspector("ViewChannel", "ManageChannels"), forum)

	reply, err := command.Handler(t.Context(), discord.Call{})
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	if reply.Key != discord.MessageSetupMissing || reply.Values["permissions"] != "ViewChannel, ManageChannels" {
		t.Fatalf("reply = %+v, want the missing permissions listed", reply)
	}
	if forum.AddCalls() != 0 {
		t.Fatalf("AddTags called %d times, want 0", forum.AddCalls())
	}
}

func TestSetupCommandNamesASingleExtraTagBecauseTheCatalogFillsTheForum(t *testing.T) {
	forum := testkit.NewFakeTagForum("legacy")
	command := setupCommandFor(t, testkit.NewFakeForumInspector(), forum)

	reply, err := command.Handler(t.Context(), discord.Call{})
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	if reply.Key != discord.MessageSetupTooMany || reply.Values["extra"] != "legacy" {
		t.Fatalf("reply = %+v, want the extra tag named", reply)
	}
	if forum.AddCalls() != 0 {
		t.Fatalf("AddTags called %d times, want 0", forum.AddCalls())
	}
}

func TestSetupCommandNamesTheTagsToRemoveWhenTheForumIsFull(t *testing.T) {
	forum := testkit.NewFakeTagForum("legacy-1", "legacy-2", "T-backend")
	command := setupCommandFor(t, testkit.NewFakeForumInspector(), forum)

	reply, err := command.Handler(t.Context(), discord.Call{})
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	if reply.Key != discord.MessageSetupTooMany || reply.Values["extra"] != "legacy-1, legacy-2" {
		t.Fatalf("reply = %+v, want the tags to remove named", reply)
	}
	if forum.AddCalls() != 0 {
		t.Fatalf("AddTags called %d times, want 0", forum.AddCalls())
	}
}

func TestSetupCommandSaysWhenTheChannelIsNotAForum(t *testing.T) {
	inspector := testkit.NewFakeForumInspector()
	inspector.FailWith(discord.ErrNotAForum)
	command := setupCommandFor(t, inspector, testkit.NewFakeTagForum())

	reply, err := command.Handler(t.Context(), discord.Call{})
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	if reply.Key != discord.MessageSetupNotForum {
		t.Fatalf("reply key = %q, want %q", reply.Key, discord.MessageSetupNotForum)
	}
}

func TestSetupCommandReturnsAnyOtherFailure(t *testing.T) {
	boom := errors.New("boom")
	inspector := testkit.NewFakeForumInspector()
	inspector.FailWith(boom)
	command := setupCommandFor(t, inspector, testkit.NewFakeTagForum())

	reply, err := command.Handler(t.Context(), discord.Call{})

	if !errors.Is(err, boom) || reply.Key != "" {
		t.Fatalf("Handler = %+v, %v; want the failure", reply, err)
	}
}
