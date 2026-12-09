package a2a

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
)

// Job is one message a remote agent sent, for one of the account's agents.
type Job struct {
	UserID    int64
	AgentID   string
	ContextID string
	TaskID    string
	Text      string
}

// Update is how a job's run is going: Answer is the reply so far.
type Update struct {
	State  string
	Answer string
	Error  string
}

// Record is a task as stored.
type Record struct {
	ContextID string
	State     string
	Answer    string
	Error     string
}

// Runs runs jobs as agent runs.
type Runs interface {
	// Run runs a job with TaskID as its run id until it ends, telling update
	// as the answer grows, and returns the final update.
	Run(ctx context.Context, job Job, update func(Update)) Update
	// Task reads a task of the account's that came in over A2A.
	Task(ctx context.Context, userID int64, taskID string) (Record, bool)
	// Cancel stops a running task.
	Cancel(userID int64, taskID string) bool
}

// Access checks the keys remote agents present.
type Access interface {
	// Resolve gives the account and agent a key opens.
	Resolve(ctx context.Context, key string) (userID int64, agentID string, ok bool)
	// Enabled says whether any account accepts A2A calls, so the card is
	// only served where there is something to reach.
	Enabled(ctx context.Context) bool
}

// ServerConfig configures the inbound endpoint.
type ServerConfig struct {
	Runs   Runs
	Access Access
	// BaseURL is how callers reach this server.
	BaseURL func(r *http.Request) string
	Version string
}

// Server serves the agent card and the JSON-RPC endpoint.
type Server struct {
	cfg ServerConfig

	mu   sync.Mutex
	live map[string]*liveTask
}

// liveTask is a task whose run is still going, readable before its run row
// exists and while its answer streams.
type liveTask struct {
	userID    int64
	contextID string
	update    Update
	changed   chan struct{}
}

// EndpointPath is the JSON-RPC endpoint.
const EndpointPath = "/a2a"

// CardPath is the well-known agent card.
const CardPath = "/.well-known/agent-card.json"

const maxRequestBytes = 1 << 20

// NewServer creates the inbound endpoint.
func NewServer(cfg ServerConfig) *Server {
	return &Server{cfg: cfg, live: map[string]*liveTask{}}
}

// Routes registers the card and the endpoint.
func (s *Server) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+CardPath, s.card)
	mux.HandleFunc("POST "+EndpointPath, s.rpc)
}

// Card is the card this server presents.
func (s *Server) Card(base string) AgentCard {
	return AgentCard{
		Name:                 "NeoAgent",
		Description:          "A personal NeoAgent agent. The API key decides which account and agent receive the task.",
		Version:              s.cfg.Version,
		SupportedInterfaces:  []AgentInterface{{URL: strings.TrimRight(base, "/") + EndpointPath, ProtocolBinding: "JSONRPC", ProtocolVersion: ProtocolVersion}},
		Capabilities:         map[string]any{"streaming": true},
		SecuritySchemes:      map[string]map[string]any{"bearer": {"httpAuthSecurityScheme": map[string]any{"scheme": "Bearer"}}},
		SecurityRequirements: []map[string]any{{"schemes": map[string]any{"bearer": map[string]any{"list": []string{}}}}},
		DefaultInputModes:    []string{"text/plain"},
		DefaultOutputModes:   []string{"text/plain"},
		Skills: []AgentSkill{{ID: "assistant", Name: "Assistant",
			Description: "Research, writing, coding and whatever else the agent's tools and integrations allow.",
			Tags:        []string{"assistant", "research", "coding"}}},
	}
}

func (s *Server) card(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.Access.Enabled(r.Context()) {
		http.NotFound(w, r)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, s.Card(s.cfg.BaseURL(r)))
}

func bearer(r *http.Request) string {
	if v, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		return strings.TrimSpace(v)
	}
	return strings.TrimSpace(r.Header.Get("X-API-Key"))
}

func (s *Server) rpc(w http.ResponseWriter, r *http.Request) {
	userID, agentID, ok := s.cfg.Access.Resolve(r.Context(), bearer(r))
	if !ok {
		w.Header().Set("WWW-Authenticate", "Bearer")
		httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{"error": "A valid A2A key is required."})
		return
	}
	w.Header().Set("A2A-Version", ProtocolVersion)
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	var req rpcRequest
	if err != nil || json.Unmarshal(body, &req) != nil {
		httpx.WriteJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", Error: errParse})
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		httpx.WriteJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: errInvalidRequest})
		return
	}
	reply := func(result any, err *rpcError) {
		httpx.WriteJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: result, Error: err})
	}
	switch req.Method {
	case "SendMessage":
		params, perr := sendParams(req.Params)
		if perr != nil {
			reply(nil, perr)
			return
		}
		task := s.send(r.Context(), userID, agentID, params)
		reply(SendMessageResponse{Task: &task}, nil)
	case "SendStreamingMessage":
		params, perr := sendParams(req.Params)
		if perr != nil {
			reply(nil, perr)
			return
		}
		s.stream(w, r, req.ID, userID, agentID, params)
	case "GetTask":
		var p TaskRequest
		if json.Unmarshal(req.Params, &p) != nil || p.ID == "" {
			reply(nil, invalidParams("id is required"))
			return
		}
		task, ok := s.task(r.Context(), userID, p.ID)
		if !ok {
			reply(nil, errTaskNotFound)
			return
		}
		reply(task, nil)
	case "CancelTask":
		var p TaskRequest
		if json.Unmarshal(req.Params, &p) != nil || p.ID == "" {
			reply(nil, invalidParams("id is required"))
			return
		}
		task, err := s.cancel(r.Context(), userID, p.ID)
		reply(task, err)
	default:
		reply(nil, errNoMethod)
	}
}

func sendParams(raw json.RawMessage) (SendMessageRequest, *rpcError) {
	var p SendMessageRequest
	if json.Unmarshal(raw, &p) != nil {
		return p, invalidParams("params must be a SendMessageRequest")
	}
	if p.Message.Text() == "" {
		return p, invalidParams("message has no text")
	}
	if p.Message.TaskID != "" {
		// Every message starts a new task; a finished one cannot be reopened.
		return p, invalidParams("continue a conversation with contextId; tasks are not reopened")
	}
	return p, nil
}

// start begins a job's run in the background and returns its live task.
func (s *Server) start(userID int64, agentID string, p SendMessageRequest) (string, *liveTask) {
	contextID := strings.TrimSpace(p.Message.ContextID)
	if contextID == "" {
		contextID = uuid.NewString()
	}
	taskID := uuid.NewString()
	lt := &liveTask{userID: userID, contextID: contextID, update: Update{State: StateWorking}, changed: make(chan struct{})}
	s.mu.Lock()
	s.live[taskID] = lt
	s.mu.Unlock()
	job := Job{UserID: userID, AgentID: agentID, ContextID: contextID, TaskID: taskID, Text: p.Message.Text()}
	go func() {
		final := s.cfg.Runs.Run(context.Background(), job, func(u Update) { s.note(taskID, u) })
		s.note(taskID, final)
		s.mu.Lock()
		delete(s.live, taskID)
		s.mu.Unlock()
	}()
	return taskID, lt
}

// note records an update of a live task and wakes its waiters.
func (s *Server) note(taskID string, u Update) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lt := s.live[taskID]
	if lt == nil {
		return
	}
	if u.State == "" {
		u.State = StateWorking
	}
	lt.update = u
	close(lt.changed)
	lt.changed = make(chan struct{})
}

// snapshot is a live task's state and a channel closed on its next change.
func (s *Server) snapshot(lt *liveTask) (Update, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return lt.update, lt.changed
}

func (s *Server) send(ctx context.Context, userID int64, agentID string, p SendMessageRequest) Task {
	taskID, lt := s.start(userID, agentID, p)
	for {
		u, changed := s.snapshot(lt)
		if p.Configuration.ReturnImmediately || Terminal(u.State) {
			return taskFrom(taskID, lt.contextID, u)
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return taskFrom(taskID, lt.contextID, u)
		}
	}
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request, id any, userID int64, agentID string, p SendMessageRequest) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httpx.WriteJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{-32603, "Streaming is not available"}})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	emit := func(ev StreamResponse) bool {
		encoded, _ := json.Marshal(rpcResponse{JSONRPC: "2.0", ID: id, Result: ev})
		if _, err := fmt.Fprintf(w, "data: %s\n\n", encoded); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	taskID, lt := s.start(userID, agentID, p)
	first, _ := s.snapshot(lt)
	task := taskFrom(taskID, lt.contextID, Update{State: first.State})
	if !emit(StreamResponse{Task: &task}) {
		return
	}
	sent := ""
	for {
		u, changed := s.snapshot(lt)
		if u.Answer != sent {
			sent = u.Answer
			if !emit(StreamResponse{ArtifactUpdate: &ArtifactUpdate{TaskID: taskID, ContextID: lt.contextID,
				Artifact: answerArtifact(taskID, u.Answer), LastChunk: Terminal(u.State)}}) {
				return
			}
		}
		if Terminal(u.State) {
			emit(StreamResponse{StatusUpdate: &StatusUpdate{TaskID: taskID, ContextID: lt.contextID, Status: statusFrom(u)}})
			return
		}
		select {
		case <-changed:
		case <-r.Context().Done():
			return
		}
	}
}

func (s *Server) task(ctx context.Context, userID int64, taskID string) (Task, bool) {
	s.mu.Lock()
	lt := s.live[taskID]
	s.mu.Unlock()
	if lt != nil && lt.userID == userID {
		u, _ := s.snapshot(lt)
		return taskFrom(taskID, lt.contextID, u), true
	}
	rec, ok := s.cfg.Runs.Task(ctx, userID, taskID)
	if !ok {
		return Task{}, false
	}
	return taskFrom(taskID, rec.ContextID, Update{State: rec.State, Answer: rec.Answer, Error: rec.Error}), true
}

func (s *Server) cancel(ctx context.Context, userID int64, taskID string) (Task, *rpcError) {
	task, ok := s.task(ctx, userID, taskID)
	if !ok {
		return Task{}, errTaskNotFound
	}
	if Terminal(task.Status.State) || !s.cfg.Runs.Cancel(userID, taskID) {
		return Task{}, errNotCancelable
	}
	task.Status = TaskStatus{State: StateCanceled, Timestamp: timestamp(time.Now())}
	return task, nil
}

func answerArtifact(taskID, answer string) Artifact {
	return Artifact{ArtifactID: taskID + "-answer", Name: "answer", Parts: []Part{{Text: answer, MediaType: "text/plain"}}}
}

func statusFrom(u Update) TaskStatus {
	st := TaskStatus{State: u.State, Timestamp: timestamp(time.Now())}
	if u.Error != "" {
		st.Message = &Message{MessageID: uuid.NewString(), Role: RoleAgent, Parts: []Part{{Text: u.Error}}}
	}
	return st
}

func taskFrom(taskID, contextID string, u Update) Task {
	t := Task{ID: taskID, ContextID: contextID, Status: statusFrom(u)}
	if u.Answer != "" {
		t.Artifacts = []Artifact{answerArtifact(taskID, u.Answer)}
	}
	return t
}

// StateForRun maps a run's status to a task state.
func StateForRun(status string) string {
	switch status {
	case "completed":
		return StateCompleted
	case "failed":
		return StateFailed
	case "stopped", "interrupted":
		return StateCanceled
	}
	return StateWorking
}
