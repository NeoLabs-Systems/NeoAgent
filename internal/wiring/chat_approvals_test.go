package wiring

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/agentscope"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
	"github.com/NeoLabs-Systems/neoagent/internal/security"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
)

type announcedApprovals chan string

func (a announcedApprovals) EmitToUser(_ int64, event string, payload any) {
	if event == "tool:approval_required" {
		a <- payload.(map[string]any)["approvalId"].(string)
	}
}

// With several approvals open in one chat, a typed answer belongs to the one
// it quotes, else to the one asked first.
func TestTypedApprovalAnswersTheRightPrompt(t *testing.T) {
	db, _, _ := setupMultiDeviceTest(t)
	reg, err := tools.NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	announced := make(announcedApprovals, 1)
	gate := security.NewGate(db, announced, &security.Policies{DB: db, Catalog: security.NewCatalog(reg)}, nil)
	c := newChatApprovals(nil, gate, &inboundHandler{}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const open = 8
	var ids [open]string
	var results [open]chan string
	for i := range open {
		results[i] = make(chan string, 1)
		go func() {
			results[i] <- gate.Request(ctx, security.ApprovalRequest{UserID: 1, ToolName: "execute_command", Args: map[string]any{"command": strconv.Itoa(i)}})
		}()
		ids[i] = <-announced
		options := security.Options("en")
		in := messaging.Interaction{}
		for _, op := range options {
			in.Options = append(in.Options, messaging.InteractionOption{ID: op.ID, Words: approvalReplyWords[op.ID]})
		}
		c.add(&chatPrompt{approvalID: ids[i], userID: 1, agentID: "a", platform: "whatsapp", chatID: "chat", options: options, interaction: in,
			ref: messaging.InteractionRef{MessageID: "m" + strconv.Itoa(i)}})
	}
	reply := func(text, quoted string) {
		t.Helper()
		if !c.HandleInbound(1, "a", "whatsapp", &messaging.Inbound{ChatID: "chat", Content: text, ReplyToMessageID: quoted, Metadata: map[string]any{"selfChat": true}}) {
			t.Fatalf("%q was not taken as an answer", text)
		}
	}
	reply("deny", "m5")
	if gate.IsPending(ids[5]) {
		t.Fatal("the quoted approval still waits")
	}
	if got := <-results[5]; got != "denied" {
		t.Fatalf("quoted approval: %s", got)
	}
	c.mu.Lock()
	delete(c.prompts, ids[5])
	c.mu.Unlock()
	for _, i := range []int{0, 1, 2, 3, 4, 6, 7} {
		reply("allow", "")
		if gate.IsPending(ids[i]) {
			t.Fatalf("approval %d was skipped", i)
		}
		if got := <-results[i]; got != "approved" {
			t.Fatalf("approval %d: %s", i, got)
		}
		c.mu.Lock()
		delete(c.prompts, ids[i])
		c.mu.Unlock()
	}
}

// askedChat hands on what is sent to it and where.
type askedChat struct {
	chatStub
	asked chan [2]string
}

func (c *askedChat) SendMessage(_ context.Context, to, content string, _ messaging.SendOptions) (messaging.SendResult, error) {
	c.asked <- [2]string{to, content}
	return messaging.SendResult{Success: true, MessageID: "prompt"}, nil
}

type routineApprovals struct {
	gate    *security.Gate
	chat    *chatApprovals
	manager *messaging.Manager
	store   *messaging.Store
	asked   chan [2]string
}

// newRoutineApprovals is an agent on Discord that answers only owner-1 and
// owner-2 in private, with no app open.
func newRoutineApprovals(t *testing.T) *routineApprovals {
	t.Helper()
	db := schematest.Open(t, filepath.Join(t.TempDir(), "approvals.db"))
	if _, err := db.W.Exec(`INSERT INTO users (id,username,password) VALUES (1,'user','x');
		INSERT INTO agents (id,user_id,slug,display_name,is_default) VALUES ('main',1,'main','Main',1)`); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New("enc:v1:", "0123456789012345678901234567890123456789")
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tools.NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	agents := agentScopeAdapter{r: agentscope.Resolver{DB: db}}
	r := &routineApprovals{asked: make(chan [2]string, 4), store: &messaging.Store{DB: db, Agents: agents}}
	r.manager = messaging.NewManager(messaging.ManagerConfig{DB: db, Box: box, Agents: agents, DataDir: t.TempDir(),
		Factories: map[string]messaging.Factory{"discord": func(messaging.Config, messaging.Events) (messaging.Platform, error) {
			return &askedChat{asked: r.asked}, nil
		}}})
	t.Cleanup(func() { r.manager.Stop() })
	if _, err := r.manager.ConnectPlatform(context.Background(), 1, "main", "discord", map[string]any{}, true); err != nil {
		t.Fatal(err)
	}
	r.allow(t, "allowlist")
	r.gate = security.NewGate(db, make(announcedApprovals, 4), &security.Policies{DB: db, Catalog: security.NewCatalog(reg)}, nil)
	r.gate.SetHasClient(func(int64) bool { return false })
	r.chat = newChatApprovals(r.manager, r.gate, &inboundHandler{db: db, store: r.store}, nil)
	r.gate.SetChatDelivery(r.chat)
	return r
}

func (r *routineApprovals) allow(t *testing.T, direct string) {
	t.Helper()
	policy := messaging.AccessPolicy{DirectPolicy: direct, SharedPolicy: "allowlist",
		DirectRules:      []messaging.Rule{{Scope: "user", Value: "owner-1"}, {Scope: "user", Value: "owner-2"}},
		SharedActorRules: []messaging.Rule{{Scope: "user", Value: "owner-1"}}}
	if _, err := r.manager.SetAccessPolicy(context.Background(), 1, "main", "discord", policy); err != nil {
		t.Fatal(err)
	}
}

func (r *routineApprovals) received(t *testing.T, platform, chat, sender string, group bool) {
	t.Helper()
	if _, err := r.store.EnqueueInbound(context.Background(), 1, "main", messaging.Message{Platform: platform, ChatID: chat, Sender: sender, IsGroup: group,
		Content: "hi", Timestamp: "2027-01-02T08:00:00Z"}, nil); err != nil {
		t.Fatal(err)
	}
}

func (r *routineApprovals) request(ctx context.Context, platform, chat string) string {
	return r.gate.Request(ctx, security.ApprovalRequest{UserID: 1, AgentID: "main", TriggerSource: "schedule", ToolName: "execute_command",
		Args: map[string]any{"command": "df -h"}, Trust: &agent.Trust{Audience: "owner", Routine: &agent.TrustRoutine{Name: "Disk check", Platform: platform, ChatID: chat}}})
}

// A routine asks where the owner reads it: in the private chat it reports to,
// else in the one last written from. It never asks in a group, with a stranger
// or where anyone may write.
func TestRoutineAsksInTheOwnersPrivateChat(t *testing.T) {
	type message struct {
		platform, chat, sender string
		group                  bool
	}
	first, second := message{"discord", "dm-1", "owner-1", false}, message{"discord", "dm-2", "owner-2", false}
	group, stranger := message{"discord", "team", "owner-1", true}, message{"discord", "dm-x", "stranger", false}
	for _, tc := range []struct {
		name     string
		received []message
		reports  [2]string
		direct   string
		want     string
	}{
		{"the chat it reports to", []message{first, second}, [2]string{"discord", "dm-1"}, "allowlist", "dm-1"},
		{"it reports to the app", []message{first, second}, [2]string{}, "allowlist", "dm-2"},
		{"it reports to a group", []message{first, group}, [2]string{"discord", "team"}, "allowlist", "dm-1"},
		{"it answers a stranger", []message{first, stranger}, [2]string{"discord", "dm-x"}, "allowlist", "dm-1"},
		{"only a stranger wrote", []message{stranger}, [2]string{"discord", "dm-x"}, "allowlist", ""},
		{"anyone may write", []message{first}, [2]string{"discord", "dm-1"}, "open", ""},
		{"the chat is not connected", []message{{"telegram", "dm-1", "owner-1", false}}, [2]string{"telegram", "dm-1"}, "allowlist", ""},
		{"no one ever wrote", nil, [2]string{"discord", "dm-1"}, "allowlist", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRoutineApprovals(t)
			r.allow(t, tc.direct)
			for _, m := range tc.received {
				r.received(t, m.platform, m.chat, m.sender, m.group)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			decided := make(chan string, 1)
			go func() { decided <- r.request(ctx, tc.reports[0], tc.reports[1]) }()
			select {
			case got := <-r.asked:
				if got[0] != tc.want {
					t.Fatalf("asked in %q, want %q", got[0], tc.want)
				}
				if !strings.Contains(got[1], "Disk check") || !strings.Contains(got[1], "df -h") {
					t.Fatalf("the request does not say what asks for what: %q", got[1])
				}
			case got := <-decided:
				if tc.want != "" || got != "no_approver" {
					t.Fatalf("decided %q without asking, want to be asked in %q", got, tc.want)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("neither asked nor decided")
			}
		})
	}
}

// The answer counts from the owner only.
func TestRoutineApprovalIsAnsweredByTheOwner(t *testing.T) {
	r := newRoutineApprovals(t)
	r.received(t, "discord", "dm-1", "owner-1", false)
	decided := make(chan string, 1)
	go func() { decided <- r.request(context.Background(), "discord", "dm-1") }()
	select {
	case <-r.asked:
	case <-time.After(5 * time.Second):
		t.Fatal("not asked")
	}
	if r.chat.HandleInbound(1, "main", "discord", &messaging.Inbound{ChatID: "dm-1", Sender: "stranger", Content: "allow"}) {
		t.Fatal("a stranger answered")
	}
	if !r.chat.HandleInbound(1, "main", "discord", &messaging.Inbound{ChatID: "dm-1", Sender: "owner-1", Content: "allow"}) {
		t.Fatal("the owner's answer was not taken")
	}
	if got := <-decided; got != "approved" {
		t.Fatalf("decision = %q", got)
	}
}
