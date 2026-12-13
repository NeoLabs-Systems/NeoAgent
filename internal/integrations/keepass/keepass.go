// Package keepass is the KeePass integration: an uploaded .kdbx database
// (KeePass, KeePassXC, KeeWeb, ...) opened in memory with its master password,
// behind the credential broker.
package keepass

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/vaultkit"
	"github.com/tobischo/gokeepasslib/v3"
)

//go:embed provider.json
var specJSON []byte

// maxDatabaseBytes bounds an uploaded database.
const maxDatabaseBytes = 32 << 20

// New builds the KeePass integration.
func New(svc *integrations.Services) *vaultkit.Provider {
	return vaultkit.New(svc, specJSON, &Backend{})
}

// Backend opens the database from the saved settings and keeps its entries
// for a few minutes.
type Backend struct {
	opened cache
}

func (*Backend) Fields() []vaultkit.Field {
	return []vaultkit.Field{
		{Key: "database", Label: "Database file", Kind: "file", Required: true},
		{Key: "password", Label: "Master password", Kind: "secret"},
		{Key: "keyFile", Label: "Key file", Kind: "file"},
	}
}

var errOpen = errors.New("The KeePass database could not be opened. Check the file, the master password and the key file.")

func open(cfg vaultkit.Config) (*gokeepasslib.Database, error) {
	raw, err := base64.StdEncoding.DecodeString(cfg["database"])
	if err != nil || len(raw) == 0 {
		return nil, errors.New("Upload a KeePass database (.kdbx).")
	}
	if len(raw) > maxDatabaseBytes {
		return nil, errors.New("The KeePass database is larger than 32 MB.")
	}
	if err := checkCost(raw); err != nil {
		return nil, err
	}
	var key []byte
	if cfg["keyFile"] != "" {
		if key, err = base64.StdEncoding.DecodeString(cfg["keyFile"]); err != nil {
			return nil, errors.New("The key file could not be read.")
		}
	}
	password := cfg["password"]
	db := gokeepasslib.NewDatabase()
	switch {
	case key != nil && password != "":
		db.Credentials, err = gokeepasslib.NewPasswordAndKeyDataCredentials(password, key)
	case key != nil:
		db.Credentials, err = gokeepasslib.NewKeyDataCredentials(key)
	case password != "":
		db.Credentials = gokeepasslib.NewPasswordCredentials(password)
	default:
		return nil, errors.New("Enter the master password or upload the key file.")
	}
	if err != nil {
		return nil, errors.New("The key file could not be read.")
	}
	if err := gokeepasslib.NewDecoder(bytes.NewReader(raw)).Decode(db); err != nil {
		return nil, errOpen
	}
	if err := db.UnlockProtectedEntries(); err != nil {
		return nil, errOpen
	}
	return db, nil
}

// load opens the database, or reuses it while it is cached.
func (b *Backend) load(ctx context.Context, cfg vaultkit.Config) (opened, error) {
	key, now := settingsKey(cfg), time.Now()
	if e, ok := b.opened.get(key, now); ok {
		return e, nil
	}
	release, err := wait(ctx)
	if err != nil {
		return opened{}, err
	}
	defer release()
	db, err := open(cfg)
	if err != nil {
		return opened{}, err
	}
	e := opened{account: "KeePass database", items: []credentials.Item{}, expires: now.Add(cacheTTL)}
	if name := strings.TrimSpace(db.Content.Meta.DatabaseName); name != "" {
		e.account = name
	}
	walk(db, func(entry *gokeepasslib.Entry) { e.items = append(e.items, toItem(entry)) })
	b.opened.put(key, e, now)
	return e, nil
}

func (b *Backend) Check(ctx context.Context, cfg vaultkit.Config) (string, error) {
	e, err := b.load(ctx, cfg)
	return e.account, err
}

func (b *Backend) Items(ctx context.Context, cfg vaultkit.Config) ([]credentials.Item, error) {
	e, err := b.load(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return append([]credentials.Item(nil), e.items...), nil
}

func (b *Backend) Item(ctx context.Context, cfg vaultkit.Config, ref string) (credentials.Item, error) {
	e, err := b.load(ctx, cfg)
	if err != nil {
		return credentials.Item{}, err
	}
	for _, it := range e.items {
		if it.ID == ref {
			return it, nil
		}
	}
	return credentials.Item{}, errors.New("The KeePass entry was not found.")
}

// walk visits every entry outside the recycle bin.
func walk(db *gokeepasslib.Database, fn func(*gokeepasslib.Entry)) {
	meta := db.Content.Meta
	var bin *gokeepasslib.UUID
	if meta != nil && meta.RecycleBinEnabled.Bool && !meta.RecycleBinUUID.IsZero() {
		bin = &meta.RecycleBinUUID
	}
	var visit func(groups []gokeepasslib.Group)
	visit = func(groups []gokeepasslib.Group) {
		for i := range groups {
			g := &groups[i]
			if bin != nil && g.UUID.Compare(*bin) {
				continue
			}
			for j := range g.Entries {
				fn(&g.Entries[j])
			}
			visit(g.Groups)
		}
	}
	if db.Content.Root != nil {
		visit(db.Content.Root.Groups)
	}
}

func entryID(e *gokeepasslib.Entry) string { return hex.EncodeToString(e.UUID[:]) }

// standard are the entry strings KeePass shows as the login itself.
var standard = map[string]bool{"Title": true, "UserName": true, "Password": true, "URL": true, "Notes": true}

func toItem(e *gokeepasslib.Entry) credentials.Item {
	it := credentials.Item{
		ID: entryID(e), Name: e.GetTitle(), Username: e.GetContent("UserName"),
		Password: e.GetPassword(), HasPassword: e.Get("Password") != nil, URIs: []string{},
	}
	if u := strings.TrimSpace(e.GetContent("URL")); u != "" {
		it.URIs = append(it.URIs, u)
	}
	for _, v := range e.Values {
		if standard[v.Key] {
			continue
		}
		kind := 0.0
		if v.Value.Protected.Bool {
			kind = 1
		}
		it.Fields = append(it.Fields, credentials.Field{ID: v.Key, Name: v.Key, Value: v.Value.Content, Type: kind})
	}
	return it
}
