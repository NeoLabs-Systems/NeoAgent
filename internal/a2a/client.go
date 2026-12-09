package a2a

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	maxResponseBytes = 4 << 20
	pollEvery        = 2 * time.Second
)

var errNoEndpoint = errors.New("The agent card names no JSON-RPC endpoint.")

// FetchCard reads an agent card from its URL, or from the well-known path
// of a base URL.
func FetchCard(ctx context.Context, client *http.Client, raw string) (AgentCard, string, error) {
	raw = strings.TrimSpace(raw)
	candidates := []string{raw}
	if !strings.HasSuffix(raw, ".json") {
		candidates = []string{strings.TrimRight(raw, "/") + CardPath, raw}
	}
	var lastErr error
	for _, u := range candidates {
		var card AgentCard
		if err := getJSON(ctx, client, u, &card); err != nil {
			lastErr = err
			continue
		}
		if card.Name == "" {
			lastErr = errors.New("This address does not serve an A2A agent card.")
			continue
		}
		if card.JSONRPCEndpoint() == "" {
			return AgentCard{}, "", errNoEndpoint
		}
		return card, u, nil
	}
	return AgentCard{}, "", lastErr
}

// Remote is a connected agent as the client calls it.
type Remote struct {
	Card   AgentCard
	APIKey string
}

// Reply is what a remote agent answered.
type Reply struct {
	TaskID    string `json:"taskId,omitempty"`
	ContextID string `json:"contextId,omitempty"`
	State     string `json:"state"`
	Text      string `json:"text"`
}

// Send gives a remote agent a message and waits for its answer.
func Send(ctx context.Context, client *http.Client, remote Remote, text, contextID string) (Reply, error) {
	msg := Message{MessageID: uuid.NewString(), ContextID: contextID, Role: RoleUser, Parts: []Part{{Text: text, MediaType: "text/plain"}}}
	var res SendMessageResponse
	if err := call(ctx, client, remote, "SendMessage", map[string]any{"message": msg}, &res); err != nil {
		return Reply{}, err
	}
	if res.Message != nil {
		return Reply{ContextID: res.Message.ContextID, State: StateCompleted, Text: res.Message.Text()}, nil
	}
	if res.Task == nil {
		return Reply{}, errors.New("The remote agent sent neither a task nor a message.")
	}
	task := *res.Task
	// Agents may answer before the task is done; follow it to its end.
	for !Terminal(task.Status.State) && task.Status.State != StateInputRequired && task.Status.State != StateAuthRequired {
		select {
		case <-ctx.Done():
			return replyFrom(task), ctx.Err()
		case <-time.After(pollEvery):
		}
		var next Task
		if err := call(ctx, client, remote, "GetTask", TaskRequest{ID: task.ID}, &next); err != nil {
			return replyFrom(task), err
		}
		task = next
	}
	return replyFrom(task), nil
}

func replyFrom(t Task) Reply {
	return Reply{TaskID: t.ID, ContextID: t.ContextID, State: t.Status.State, Text: t.Text()}
}

func call(ctx context.Context, client *http.Client, remote Remote, method string, params, out any) error {
	endpoint := remote.Card.JSONRPCEndpoint()
	if endpoint == "" {
		return errNoEndpoint
	}
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": uuid.NewString(), "method": method, "params": params})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("A2A-Version", ProtocolVersion)
	if remote.APIKey != "" {
		if header := remote.Card.APIKeyHeader(); header != "" {
			req.Header.Set(header, remote.APIKey)
		} else {
			req.Header.Set("Authorization", "Bearer "+remote.APIKey)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return errors.New("The remote agent refused the API key.")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("The remote agent answered HTTP %d.", resp.StatusCode)
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *rpcError       `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return errors.New("The remote agent sent an answer that is not JSON-RPC.")
	}
	if envelope.Error != nil {
		return fmt.Errorf("The remote agent refused: %s", envelope.Error.Message)
	}
	return json.Unmarshal(envelope.Result, out)
}

func getJSON(ctx context.Context, client *http.Client, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered HTTP %d.", u, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(out)
}
