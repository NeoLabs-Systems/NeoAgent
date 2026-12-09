package a2a

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"

	"github.com/NeoLabs-Systems/neoagent/internal/schema"
)

// echoRuns answers every job with its text, in two growing steps.
type echoRuns struct {
	mu        sync.Mutex
	jobs      []Job
	cancelled []string
	block     chan struct{}
}

func (e *echoRuns) Run(ctx context.Context, job Job, update func(Update)) Update {
	e.mu.Lock()
	e.jobs = append(e.jobs, job)
	e.mu.Unlock()
	update(Update{State: StateWorking, Answer: "Echo:"})
	if e.block != nil {
		<-e.block
		return Update{State: StateCanceled}
	}
	return Update{State: StateCompleted, Answer: "Echo: " + job.Text}
}

func (e *echoRuns) Task(ctx context.Context, userID int64, taskID string) (Record, bool) {
	return Record{}, false
}

func (e *echoRuns) Cancel(userID int64, taskID string) bool {
	e.mu.Lock()
	e.cancelled = append(e.cancelled, taskID)
	e.mu.Unlock()
	if e.block != nil {
		close(e.block)
	}
	return true
}

func newStore(t *testing.T, client *http.Client) *Store {
	t.Helper()
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "a2a.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'owner', 'x');
		INSERT INTO agents (id, user_id, slug, display_name, is_default) VALUES ('main', 1, 'main', 'Main', 1)`); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New("neoagent", "test secret material for the box")
	if err != nil {
		t.Fatal(err)
	}
	return &Store{DB: db, Box: box, HTTP: client}
}

// serve stands up an A2A server whose account accepts calls, and returns its
// base URL and key.
func serve(t *testing.T, runs Runs) (string, string, *Store) {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	store := newStore(t, srv.Client())
	NewServer(ServerConfig{Runs: runs, Access: store, BaseURL: func(*http.Request) string { return srv.URL }, Version: "test"}).Routes(mux)
	access, err := store.SetAccess(context.Background(), 1, "main", false)
	if err != nil || access.Key == "" {
		t.Fatal(access, err)
	}
	return srv.URL, access.Key, store
}

func TestCardIsServedOnlyWhileAccessIsOn(t *testing.T) {
	base, _, store := serve(t, &echoRuns{})
	resp, err := http.Get(base + CardPath)
	if err != nil {
		t.Fatal(err)
	}
	var card AgentCard
	_ = json.NewDecoder(resp.Body).Decode(&card)
	resp.Body.Close()
	if card.JSONRPCEndpoint() != base+EndpointPath || card.Capabilities["streaming"] != true {
		t.Fatalf("card = %+v", card)
	}
	_ = store.RevokeAccess(context.Background(), 1)
	resp, _ = http.Get(base + CardPath)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("card after revoke: %d", resp.StatusCode)
	}
}

func TestOneAgentCallsAnother(t *testing.T) {
	runs := &echoRuns{}
	base, key, _ := serve(t, runs)
	caller := newStore(t, http.DefaultClient)
	ctx := context.Background()
	if _, err := caller.Connect(ctx, 1, base, "wrong"); err != nil {
		t.Fatal(err)
	}
	if _, err := caller.Call(ctx, 1, "NeoAgent", "hi", ""); err == nil || !strings.Contains(err.Error(), "refused the API key") {
		t.Fatalf("wrong key: %v", err)
	}
	remotes, _ := caller.Remotes(ctx, 1, false)
	_ = caller.Disconnect(ctx, 1, remotes[0].ID)
	remote, err := caller.Connect(ctx, 1, base, key)
	if err != nil || !remote.HasKey || remote.Name != "NeoAgent" {
		t.Fatal(remote, err)
	}
	reply, err := caller.Call(ctx, 1, remote.ID, "Plan the trip", "")
	if err != nil || reply.State != StateCompleted || reply.Text != "Echo: Plan the trip" || reply.ContextID == "" {
		t.Fatal(reply, err)
	}
	again, err := caller.Call(ctx, 1, "neoagent", "And the hotel?", reply.ContextID)
	if err != nil || again.ContextID != reply.ContextID {
		t.Fatal(again, err)
	}
	if runs.jobs[1].ContextID != runs.jobs[0].ContextID || runs.jobs[1].AgentID != "main" || runs.jobs[1].UserID != 1 {
		t.Fatalf("jobs = %+v", runs.jobs)
	}
	if caller.HasRemotes(ctx, 1) != true {
		t.Fatal("HasRemotes")
	}
	_ = caller.SetRemoteEnabled(ctx, 1, remote.ID, false)
	if _, err := caller.Call(ctx, 1, remote.ID, "x", ""); err == nil {
		t.Fatal("a disabled agent was called")
	}
}

func rpc(t *testing.T, base, key, method string, params any) *http.Response {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 7, "method": method, "params": params})
	req, _ := http.NewRequest(http.MethodPost, base+EndpointPath, strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestStreamingSendsTheTaskTheAnswerAndTheEnd(t *testing.T) {
	base, key, _ := serve(t, &echoRuns{})
	resp := rpc(t, base, key, "SendStreamingMessage", map[string]any{"message": Message{MessageID: "m1", Role: RoleUser, Parts: []Part{{Text: "hello"}}}})
	defer resp.Body.Close()
	var events []StreamResponse
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		data, ok := strings.CutPrefix(scanner.Text(), "data: ")
		if !ok {
			continue
		}
		var env struct{ Result StreamResponse }
		if err := json.Unmarshal([]byte(data), &env); err != nil {
			t.Fatal(err)
		}
		events = append(events, env.Result)
	}
	if len(events) < 3 || events[0].Task == nil || events[len(events)-1].StatusUpdate == nil {
		t.Fatalf("events = %+v", events)
	}
	last := events[len(events)-2].ArtifactUpdate
	if last == nil || (Message{Parts: last.Artifact.Parts}).Text() != "Echo: hello" || !last.LastChunk {
		t.Fatalf("answer = %+v", last)
	}
	if events[len(events)-1].StatusUpdate.Status.State != StateCompleted {
		t.Fatal("not completed")
	}
}

func TestCancelAndUnknownTasks(t *testing.T) {
	runs := &echoRuns{block: make(chan struct{})}
	base, key, _ := serve(t, runs)
	resp := rpc(t, base, key, "SendMessage", map[string]any{"message": Message{MessageID: "m1", Role: RoleUser, Parts: []Part{{Text: "long"}}},
		"configuration": map[string]any{"returnImmediately": true}})
	var sent struct{ Result SendMessageResponse }
	_ = json.NewDecoder(resp.Body).Decode(&sent)
	resp.Body.Close()
	if sent.Result.Task == nil || sent.Result.Task.Status.State != StateWorking {
		t.Fatalf("sent = %+v", sent)
	}
	resp = rpc(t, base, key, "CancelTask", TaskRequest{ID: sent.Result.Task.ID})
	var cancelled struct {
		Result Task
		Error  *rpcError
	}
	_ = json.NewDecoder(resp.Body).Decode(&cancelled)
	resp.Body.Close()
	if cancelled.Error != nil || cancelled.Result.Status.State != StateCanceled {
		t.Fatalf("cancel = %+v", cancelled)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		resp = rpc(t, base, key, "GetTask", TaskRequest{ID: sent.Result.Task.ID})
		var got struct{ Error *rpcError }
		_ = json.NewDecoder(resp.Body).Decode(&got)
		resp.Body.Close()
		// Once the run is over the task lives only in the run store, which
		// this fake does not have.
		if got.Error != nil && got.Error.Code == errTaskNotFound.Code {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("task never ended")
		}
		time.Sleep(10 * time.Millisecond)
	}
	resp = rpc(t, base, "neoa2a_nope", "GetTask", TaskRequest{ID: "x"})
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad key: %d", resp.StatusCode)
	}
}
