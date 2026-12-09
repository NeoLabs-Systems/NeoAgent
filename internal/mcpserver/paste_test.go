package mcpserver

import (
	"reflect"
	"testing"
)

func TestParsePaste(t *testing.T) {
	cases := []struct {
		name    string
		text    string
		servers []Pasted
		skipped []string // reason codes, in order
	}{
		{
			name:    "bare url",
			text:    "https://mcp.linear.app/mcp",
			servers: []Pasted{{Name: "linear", URL: "https://mcp.linear.app/mcp", Transport: "streamable-http", Auth: "none", Headers: map[string]string{}}},
		},
		{
			name:    "sse url",
			text:    "https://mcp.asana.com/sse",
			servers: []Pasted{{Name: "asana", URL: "https://mcp.asana.com/sse", Transport: "sse", Auth: "none", Headers: map[string]string{}}},
		},
		{
			name: "claude desktop config with a local and a remote server",
			text: `{"mcpServers": {
				"fs": {"command": "npx", "args": ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]},
				"posthog": {"type": "http", "url": "https://mcp.posthog.com/mcp", "headers": {"Authorization": "Bearer phx_123"}}
			}}`,
			servers: []Pasted{{Name: "posthog", URL: "https://mcp.posthog.com/mcp", Transport: "streamable-http", Auth: "bearer", Token: "phx_123", Headers: map[string]string{}}},
			skipped: []string{"local_process"},
		},
		{
			name:    "vs code fragment without braces and a placeholder token",
			text:    `"github": {"type": "http", "url": "https://api.githubcopilot.com/mcp/", "headers": {"Authorization": "Bearer ${input:github_token}"}},`,
			servers: []Pasted{{Name: "github", URL: "https://api.githubcopilot.com/mcp/", Transport: "streamable-http", Auth: "bearer", NeedsToken: true, Headers: map[string]string{}}},
		},
		{
			name:    "mcp-remote bridge with env token",
			text:    `{"mcpServers": {"stripe": {"command": "npx", "args": ["-y", "mcp-remote", "https://mcp.stripe.com", "--header", "Authorization: Bearer ${KEY}"], "env": {"KEY": "rk_live_1"}}}}`,
			servers: []Pasted{{Name: "stripe", URL: "https://mcp.stripe.com/", Transport: "streamable-http", Auth: "bearer", Token: "rk_live_1", Headers: map[string]string{}}},
		},
		{
			name: "claude mcp add lines and a uvx command",
			text: "claude mcp add --transport http sentry https://mcp.sentry.dev/mcp\nclaude mcp add --transport sse atlassian https://mcp.atlassian.com/v1/sse\nuvx mcp-server-git",
			servers: []Pasted{
				{Name: "sentry", URL: "https://mcp.sentry.dev/mcp", Transport: "streamable-http", Auth: "none", Headers: map[string]string{}},
				{Name: "atlassian", URL: "https://mcp.atlassian.com/v1/sse", Transport: "sse", Auth: "none", Headers: map[string]string{}},
			},
			skipped: []string{"local_process"},
		},
		{
			name:    "plain http is refused by the endpoint rules only for other schemes",
			text:    `{"url": "ftp://example.com/mcp"}`,
			skipped: []string{"invalid_url"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ParsePaste(c.text)
			want := c.servers
			if want == nil {
				want = []Pasted{}
			}
			if !reflect.DeepEqual(got.Servers, want) {
				t.Fatalf("servers\n got %+v\nwant %+v", got.Servers, want)
			}
			var reasons []string
			for _, s := range got.Skipped {
				reasons = append(reasons, s.Reason)
			}
			if !reflect.DeepEqual(reasons, c.skipped) {
				t.Fatalf("skipped = %v, want %v (%+v)", reasons, c.skipped, got.Skipped)
			}
		})
	}
}

func TestParsePasteSkipsTheLocalProgramByName(t *testing.T) {
	got := ParsePaste("npx -y @modelcontextprotocol/server-github")
	if len(got.Skipped) != 1 || got.Skipped[0].Name != "modelcontextprotocol/server-github" {
		t.Fatalf("skipped = %+v", got.Skipped)
	}
}
