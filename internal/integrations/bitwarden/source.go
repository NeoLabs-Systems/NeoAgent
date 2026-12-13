package bitwarden

import (
	"context"
	"fmt"
	"strconv"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
)

// Source is the Bitwarden vault as a credential broker source: the CLI's
// items, refreshed with `bw sync` before every read and converted to the
// broker's item shape.
type Source struct{ CLI *CLI }

// Key is the integration provider key of Bitwarden connections.
func (Source) Key() string { return key }

// Items syncs the vault and lists its items.
func (s Source) Items(ctx context.Context, userID int64, agentID string) ([]credentials.Item, error) {
	if err := s.CLI.Sync(ctx, userID, agentID); err != nil {
		return nil, err
	}
	raw, err := s.CLI.ListItems(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	out := make([]credentials.Item, 0, len(raw))
	for _, it := range raw {
		out = append(out, toItem(it))
	}
	return out, nil
}

// Item syncs the vault and reads one item.
func (s Source) Item(ctx context.Context, userID int64, agentID, ref string) (credentials.Item, error) {
	if err := s.CLI.Sync(ctx, userID, agentID); err != nil {
		return credentials.Item{}, err
	}
	raw, err := s.CLI.GetItem(ctx, userID, agentID, ref)
	if err != nil {
		return credentials.Item{}, err
	}
	return toItem(raw), nil
}

// toItem reads a `bw get item` object: login.username, login.password,
// login.uris[].uri and fields[]. A login with a password key counts as having
// a password even when it is null, as Bitwarden shows such items.
func toItem(raw map[string]any) credentials.Item {
	login, _ := raw["login"].(map[string]any)
	item := credentials.Item{ID: str(raw["id"]), Name: str(raw["name"])}
	if login != nil {
		item.Username = str(login["username"])
		item.Password = str(login["password"])
		_, item.HasPassword = login["password"]
		uris, _ := login["uris"].([]any)
		for _, e := range uris {
			entry, _ := e.(map[string]any)
			if uri, ok := entry["uri"].(string); ok {
				item.URIs = append(item.URIs, uri)
			}
		}
	}
	fields, _ := raw["fields"].([]any)
	for _, f := range fields {
		field, _ := f.(map[string]any)
		if field == nil {
			continue
		}
		t, _ := field["type"].(float64)
		item.Fields = append(item.Fields, credentials.Field{ID: str(field["id"]), Name: str(field["name"]), Value: str(field["value"]), Type: t})
	}
	return item
}

// str is a CLI JSON value as text; null, false and 0 are empty.
func str(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t == 0 {
			return ""
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if !t {
			return ""
		}
		return "true"
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}
