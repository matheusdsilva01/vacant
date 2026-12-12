package discord_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/rest"

	"vacant/internal/adapters/config"
	"vacant/internal/adapters/discord"
	"vacant/internal/adapters/locale"
	"vacant/internal/app"
	"vacant/internal/testkit"
)

type orderLog struct {
	mu     sync.Mutex
	events []string
}

func (o *orderLog) add(event string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.events = append(o.events, event)
}

func (o *orderLog) all() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.events...)
}

type orderedGateway struct {
	gateway.Gateway
	order   *orderLog
	openErr error
	closed  atomic.Int32
}

func (g *orderedGateway) Open(context.Context) error {
	g.order.add("open")
	return g.openErr
}

func (g *orderedGateway) Close(context.Context) { g.closed.Add(1) }

func (g *orderedGateway) Status() gateway.Status { return gateway.StatusReady }

type botHarness struct {
	bot      *discord.Bot
	recorder *discordRecorder
	order    *orderLog
	gateway  *orderedGateway
	handler  gateway.EventHandlerFunc
	logs     *strings.Builder
}

type orderedRecorder struct {
	*discordRecorder
	order *orderLog
}

func (o orderedRecorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPut {
		o.order.add("register")
	}
	o.discordRecorder.ServeHTTP(w, r)
}

func botConfig() config.Config {
	return config.Config{
		DiscordToken:     config.NewSecret(canary),
		ForumChannelID:   1000,
		MaintainerRoleID: uint64(maintainerRole),
		ApplicationID:    uint64(applicationID),
		MessageLocale:    "en",
	}
}

func newBotHarness(t *testing.T, openErr error) *botHarness {
	t.Helper()
	order := &orderLog{}
	h := &botHarness{
		recorder: &discordRecorder{t: t},
		order:    order,
		gateway:  &orderedGateway{order: order, openErr: openErr},
		logs:     &strings.Builder{},
	}
	srv := testkit.NewServer(t, orderedRecorder{discordRecorder: h.recorder, order: order})
	messages, err := locale.Load("en")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	create := func(_ string, handler gateway.EventHandlerFunc, _ ...gateway.ConfigOpt) gateway.Gateway {
		h.handler = handler
		return h.gateway
	}
	bot, err := discord.NewBot(botConfig(), messages, slog.New(slog.NewTextHandler(h.logs, nil)),
		discord.WithRESTURL(srv.URL), discord.WithGateway(create))
	if err != nil {
		t.Fatalf("NewBot: %v", err)
	}
	h.bot = bot
	return h
}

func interactionEvent(t *testing.T, subcommand string) gateway.EventInteractionCreate {
	t.Helper()
	payload := strings.Replace(interactionPayload, `"name": "setup"`, `"name": "`+subcommand+`"`, 1)
	var event gateway.EventInteractionCreate
	if err := json.Unmarshal([]byte(payload), &event); err != nil {
		t.Fatalf("decode the event: %v", err)
	}
	return event
}

func TestStartRegistersTheCommandsAfterTheSessionConnects(t *testing.T) {
	h := newBotHarness(t, nil)

	if err := h.bot.Start(t.Context()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	if got := h.order.all(); len(got) != 2 || got[0] != "open" || got[1] != "register" {
		t.Fatalf("order = %v, want the session open and then the registration", got)
	}
	registered := h.recorder.registered()
	if len(registered) != 1 || registered[0]["name"] != discord.CommandRoot {
		t.Fatalf("registered = %v, want the vacant command", registered)
	}
	if options, _ := registered[0]["options"].([]any); len(options) != 2 {
		t.Fatalf("subcommands = %v, want setup and preview", registered[0]["options"])
	}
}

func TestAConnectFailureStopsTheStartBeforeAnyRegistration(t *testing.T) {
	h := newBotHarness(t, errBoom)

	err := h.bot.Start(t.Context())

	if !errors.Is(err, errBoom) {
		t.Fatalf("Start error = %v, want the connect failure", err)
	}
	if registered := h.recorder.registered(); len(registered) != 0 {
		t.Fatalf("registered = %v, want none", registered)
	}
}

func TestARegistrationFailureIsReturnedByStart(t *testing.T) {
	h := newBotHarness(t, nil)
	h.recorder.failPuts()

	if err := h.bot.Start(t.Context()); err == nil {
		t.Fatal("Start succeeded, want the registration failure")
	}
}

func TestAnInteractionForVacantReachesTheCommandsThroughCallFromEvent(t *testing.T) {
	h := newBotHarness(t, nil)
	if err := h.bot.Start(t.Context()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	h.handler(h.gateway, gateway.EventTypeInteractionCreate, 5, interactionEvent(t, "preview"))
	h.bot.Close(t.Context())

	text := h.recorder.replyText(t)
	if !strings.Contains(text, "Preview of a sample job") || !strings.Contains(text, "Backend") {
		t.Fatalf("reply = %q, want the preview from the bundle", text)
	}
	if h.gateway.closed.Load() != 1 {
		t.Fatalf("gateway closed %d times, want 1", h.gateway.closed.Load())
	}
}

func TestAnyOtherEventDoesNothing(t *testing.T) {
	h := newBotHarness(t, nil)
	if err := h.bot.Start(t.Context()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	other := strings.Replace(interactionPayload, `"name": "vacant"`, `"name": "other"`, 1)
	var otherEvent gateway.EventInteractionCreate
	if err := json.Unmarshal([]byte(other), &otherEvent); err != nil {
		t.Fatalf("decode the event: %v", err)
	}

	h.handler(h.gateway, gateway.EventTypeReady, 1, gateway.EventReady{})
	h.handler(h.gateway, gateway.EventTypeGuildCreate, 2, nil)
	h.handler(h.gateway, gateway.EventTypeInteractionCreate, 3, otherEvent)
	h.handler(h.gateway, gateway.EventTypeInteractionCreate, 4, gateway.EventReady{})
	h.bot.Close(t.Context())

	if replies, edits := h.recorder.replies(), h.recorder.edited(); len(replies) != 0 || len(edits) != 0 {
		t.Fatalf("replies %v and edits %v, want nothing", replies, edits)
	}
}

func TestAFailingCommandIsLoggedAndTheBotKeepsRunning(t *testing.T) {
	h := newBotHarness(t, nil)
	if err := h.bot.Start(t.Context()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	h.recorder.failCallbacks()

	h.handler(h.gateway, gateway.EventTypeInteractionCreate, 5, interactionEvent(t, "preview"))
	h.bot.Close(t.Context())

	if !strings.Contains(h.logs.String(), "command failed") {
		t.Fatalf("logs lack the command failure:\n%s", h.logs.String())
	}
}

func TestTheRESTClientDoesNotRetryA429OnItsOwn(t *testing.T) {
	var requests atomic.Int32
	srv := testkit.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
		if err := json.NewEncoder(w).Encode(map[string]any{"message": "rate limited", "retry_after": 0.001, "global": false}); err != nil {
			t.Errorf("encode: %v", err)
		}
	}))

	client := discord.NewREST(canary, rest.WithURL(srv.URL))
	channel, err := client.GetChannel(1000)

	if err == nil {
		t.Fatalf("GetChannel = %v, want the 429 error", channel)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("the server saw %d requests, want 1: the publisher owns the retry", got)
	}
}

func TestNewBotNamesAMissingMessage(t *testing.T) {
	messages, err := locale.Load("en")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	delete(messages, "post.tag.area.qa")

	bot, err := discord.NewBot(botConfig(), messages, slog.New(slog.DiscardHandler))

	if !errors.Is(err, app.ErrMissingMessage) {
		t.Fatalf("NewBot = %v, %v; want ErrMissingMessage", bot, err)
	}
}

func TestTheBotHoldsTheForumPublisher(t *testing.T) {
	h := newBotHarness(t, nil)

	if h.bot.Publisher() == nil {
		t.Fatal("the bot has no publisher")
	}
}

func TestTheRealGatewayAndTheRealRESTClientNeedNoNetworkUntilStart(t *testing.T) {
	messages, err := locale.Load("pt-BR")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cfg := botConfig()
	cfg.MessageLocale = "pt-BR"

	bot, err := discord.NewBot(cfg, messages, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("NewBot: %v", err)
	}

	bot.Close(t.Context())
}
