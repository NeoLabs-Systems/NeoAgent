package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

// fakeAgent echoes the prompt; "ask" asks for a tool call first and "wait"
// blocks until cancelled.
type fakeAgent struct{}

func (fakeAgent) Prompt(ctx context.Context, s Session, text string, turn *Turn) (StopReason, error) {
	switch text {
	case "ask":
		call := ToolCall{ID: "call-1", Title: "rm -rf build", Kind: KindExecute, Status: ToolPending}
		if turn.Ask(ctx, call) != AllowedOnce {
			turn.Say("m", "rejected")
			return StopEndTurn, nil
		}
		turn.ToolStarted(ToolCall{ID: "call-1", Title: "rm -rf build", Kind: KindExecute})
		turn.ToolFinished("call-1", ToolCompleted, "done")
		turn.Say("m", "allowed")
	case "wait":
		<-ctx.Done()
		return StopCancelled, nil
	default:
		turn.Say("m", s.Cwd+": "+text)
	}
	return StopEndTurn, nil
}

type client struct {
	t     *testing.T
	in    *io.PipeWriter
	lines *bufio.Scanner
}

func startServer(t *testing.T) *client {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = Serve(ctx, inR, outW, fakeAgent{}, Info{Name: "neoagent", Title: "NeoAgent", Version: "test"})
		outW.Close()
	}()
	t.Cleanup(func() {
		inW.Close()
		cancel()
		go io.Copy(io.Discard, outR)
		<-done
	})
	return &client{t: t, in: inW, lines: bufio.NewScanner(outR)}
}

func (c *client) send(msg string) {
	c.t.Helper()
	if _, err := io.WriteString(c.in, msg+"\n"); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) next() map[string]any {
	c.t.Helper()
	got := make(chan map[string]any, 1)
	go func() {
		var m map[string]any
		if c.lines.Scan() {
			_ = json.Unmarshal(c.lines.Bytes(), &m)
		}
		got <- m
	}()
	select {
	case m := <-got:
		if m == nil {
			c.t.Fatal("server closed")
		}
		return m
	case <-time.After(5 * time.Second):
		c.t.Fatal("no message from the server")
	}
	return nil
}

func (c *client) open() string {
	c.t.Helper()
	c.send(`{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":1,"clientCapabilities":{}}}`)
	init := c.next()
	result := init["result"].(map[string]any)
	if result["protocolVersion"] != float64(1) || result["agentInfo"].(map[string]any)["name"] != "neoagent" {
		c.t.Fatalf("initialize = %v", init)
	}
	c.send(`{"jsonrpc":"2.0","id":1,"method":"session/new","params":{"cwd":"/work/app","mcpServers":[]}}`)
	id, _ := c.next()["result"].(map[string]any)["sessionId"].(string)
	if id == "" {
		c.t.Fatal("no session id")
	}
	return id
}

func update(m map[string]any) map[string]any {
	return m["params"].(map[string]any)["update"].(map[string]any)
}

func TestRequestsBeforeInitializeAreRefused(t *testing.T) {
	c := startServer(t)
	c.send(`{"jsonrpc":"2.0","id":1,"method":"session/new","params":{"cwd":"/x"}}`)
	if code := c.next()["error"].(map[string]any)["code"]; code != float64(-32600) {
		t.Fatalf("code = %v", code)
	}
	c.send(`not json`)
	if code := c.next()["error"].(map[string]any)["code"]; code != float64(-32700) {
		t.Fatalf("code = %v", code)
	}
}

func TestPromptStreamsTheReply(t *testing.T) {
	c := startServer(t)
	session := c.open()
	c.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"session/prompt","params":{"sessionId":%q,"prompt":[{"type":"text","text":"Explain"},{"type":"resource","resource":{"uri":"file:///work/app/main.go","text":"package main"}}]}}`, session))
	chunk := update(c.next())
	content := chunk["content"].(map[string]any)["text"].(string)
	if chunk["sessionUpdate"] != "agent_message_chunk" || !strings.HasPrefix(content, "/work/app: Explain") || !strings.Contains(content, "package main") {
		t.Fatalf("chunk = %v", chunk)
	}
	if reply := c.next(); reply["result"].(map[string]any)["stopReason"] != "end_turn" {
		t.Fatalf("reply = %v", reply)
	}
}

func TestPermissionIsAskedAndHonoured(t *testing.T) {
	c := startServer(t)
	session := c.open()
	for _, tc := range []struct{ option, want string }{{"allow_once", "allowed"}, {"reject_once", "rejected"}} {
		c.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"session/prompt","params":{"sessionId":%q,"prompt":[{"type":"text","text":"ask"}]}}`, session))
		ask := c.next()
		params := ask["params"].(map[string]any)
		if ask["method"] != "session/request_permission" || params["toolCall"].(map[string]any)["kind"] != "execute" || len(params["options"].([]any)) != 3 {
			t.Fatalf("ask = %v", ask)
		}
		c.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%v,"result":{"outcome":{"outcome":"selected","optionId":%q}}}`, ask["id"], tc.option))
		var said string
		for {
			m := c.next()
			if m["method"] == "session/update" {
				if u := update(m); u["sessionUpdate"] == "agent_message_chunk" {
					said = u["content"].(map[string]any)["text"].(string)
				}
				continue
			}
			if m["result"].(map[string]any)["stopReason"] != "end_turn" {
				t.Fatalf("reply = %v", m)
			}
			break
		}
		if said != tc.want {
			t.Fatalf("%s: agent said %q", tc.option, said)
		}
	}
}

func TestCancelEndsTheTurn(t *testing.T) {
	c := startServer(t)
	session := c.open()
	c.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"session/prompt","params":{"sessionId":%q,"prompt":[{"type":"text","text":"wait"}]}}`, session))
	c.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"session/prompt","params":{"sessionId":%q,"prompt":[{"type":"text","text":"again"}]}}`, session))
	if busy := c.next(); busy["id"] != float64(5) || busy["error"] == nil {
		t.Fatalf("second prompt = %v", busy)
	}
	c.send(fmt.Sprintf(`{"jsonrpc":"2.0","method":"session/cancel","params":{"sessionId":%q}}`, session))
	if reply := c.next(); reply["id"] != float64(4) || reply["result"].(map[string]any)["stopReason"] != "cancelled" {
		t.Fatalf("reply = %v", reply)
	}
	c.send(`{"jsonrpc":"2.0","id":6,"method":"session/prompt","params":{"sessionId":"nope","prompt":[{"type":"text","text":"x"}]}}`)
	if code := c.next()["error"].(map[string]any)["code"]; code != float64(-32002) {
		t.Fatalf("unknown session code = %v", code)
	}
}
