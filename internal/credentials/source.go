package credentials

import (
	"context"
	"fmt"
)

// Source is a password manager the broker reads items from. Its Key is the
// integration provider key of its connections, so the connection a binding
// names also names its source. Adding a password manager means implementing
// Source next to its integration and registering it with the broker; every
// usage (browser, HTTP, command environment, Android) then works with it.
type Source interface {
	Key() string
	// Items lists the vault's items, refreshed from the server where the
	// source keeps a local copy.
	Items(ctx context.Context, userID int64, agentID string) ([]Item, error)
	// Item reads one item fresh, by the ID Items gave.
	Item(ctx context.Context, userID int64, agentID, ref string) (Item, error)
}

func (b *Broker) source(key string) (Source, error) {
	if s, ok := b.sources[key]; ok {
		return s, nil
	}
	return nil, fmt.Errorf("Unsupported credential provider: %s", key)
}

// SourceKeys are the registered password managers.
func (b *Broker) SourceKeys() []string {
	out := make([]string, 0, len(b.sources))
	for k := range b.sources {
		out = append(out, k)
	}
	sortStrings(out)
	return out
}
