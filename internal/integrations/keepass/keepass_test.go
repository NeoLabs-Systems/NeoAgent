package keepass

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations/vaultkit"
	"github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

func value(k, v string, protected bool) gokeepasslib.ValueData {
	return gokeepasslib.ValueData{Key: k, Value: gokeepasslib.V{Content: v, Protected: w.NewBoolWrapper(protected)}}
}

// database is a .kdbx with one login, one API token entry and a deleted entry.
func database(t *testing.T, password string) string {
	t.Helper()
	login := gokeepasslib.NewEntry()
	login.Values = []gokeepasslib.ValueData{value("Title", "GitHub", false), value("UserName", "octo", false),
		value("Password", "hunter22", true), value("URL", "https://github.com/login", false), value("otp", "123456", true)}
	api := gokeepasslib.NewEntry()
	api.Values = []gokeepasslib.ValueData{value("Title", "Stripe", false), value("token", "sk_live_abc", true)}
	trashed := gokeepasslib.NewEntry()
	trashed.Values = []gokeepasslib.ValueData{value("Title", "Old", false)}
	bin := gokeepasslib.NewGroup()
	bin.Name = "Recycle Bin"
	bin.Entries = []gokeepasslib.Entry{trashed}
	sub := gokeepasslib.NewGroup()
	sub.Entries = []gokeepasslib.Entry{api}
	root := gokeepasslib.NewGroup()
	root.Entries = []gokeepasslib.Entry{login}
	root.Groups = []gokeepasslib.Group{sub, bin}
	meta := gokeepasslib.NewMetaData()
	meta.DatabaseName = "Personal"
	meta.RecycleBinEnabled = w.NewBoolWrapper(true)
	meta.RecycleBinUUID = bin.UUID
	db := &gokeepasslib.Database{
		Header: gokeepasslib.NewHeader(), Credentials: gokeepasslib.NewPasswordCredentials(password),
		Content: &gokeepasslib.DBContent{Meta: meta, Root: &gokeepasslib.RootData{Groups: []gokeepasslib.Group{root}}},
	}
	if err := db.LockProtectedEntries(); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := gokeepasslib.NewEncoder(&buf).Encode(db); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestOpensTheDatabase(t *testing.T) {
	ctx := context.Background()
	cfg := vaultkit.Config{"database": database(t, "correct horse"), "password": "correct horse"}
	b := &Backend{}
	if name, err := b.Check(ctx, cfg); err != nil || name != "Personal" {
		t.Fatalf("check = %q, %v", name, err)
	}
	items, err := b.Items(ctx, cfg)
	if err != nil || len(items) != 2 {
		t.Fatalf("items = %+v, %v (the recycle bin is skipped)", items, err)
	}
	gh := items[0]
	if gh.Name != "GitHub" || gh.Username != "octo" || gh.Password != "hunter22" || len(gh.URIs) != 1 ||
		len(gh.Fields) != 1 || gh.Fields[0].Name != "otp" || gh.Fields[0].Type != 1 {
		t.Fatalf("login = %+v", gh)
	}
	stripe, err := b.Item(ctx, cfg, items[1].ID)
	if err != nil || stripe.Read("token") != "sk_live_abc" || stripe.HasPassword {
		t.Fatalf("item = %+v, %v", stripe, err)
	}

	cfg = vaultkit.Config{"database": cfg["database"], "password": "wrong"}
	if _, err := b.Check(ctx, cfg); err == nil || strings.Contains(err.Error(), "wrong") {
		t.Fatalf("wrong password: %v", err)
	}
}

func TestRefusesCostlyKeyDerivation(t *testing.T) {
	raw, _ := base64.StdEncoding.DecodeString(database(t, "pw"))
	if err := checkCost(raw); err != nil {
		t.Fatalf("a default database was refused: %v", err)
	}
	// A KDBX 4 header whose Argon2 settings ask for 4 GiB.
	dict := []byte{0, 1}
	add := func(kind byte, key string, value []byte) {
		dict = append(dict, kind)
		dict = binary.LittleEndian.AppendUint32(dict, uint32(len(key)))
		dict = append(dict, key...)
		dict = binary.LittleEndian.AppendUint32(dict, uint32(len(value)))
		dict = append(dict, value...)
	}
	add(0x05, "M", binary.LittleEndian.AppendUint64(nil, 4<<30))
	add(0x05, "I", binary.LittleEndian.AppendUint64(nil, 2))
	dict = append(dict, 0)
	file := binary.LittleEndian.AppendUint32(nil, sig1)
	file = binary.LittleEndian.AppendUint32(file, sig2)
	file = binary.LittleEndian.AppendUint16(file, 1)
	file = binary.LittleEndian.AppendUint16(file, 4)
	file = append(file, headerKDF4Params)
	file = binary.LittleEndian.AppendUint32(file, uint32(len(dict)))
	file = append(file, dict...)
	file = append(file, 0, 0, 0, 0, 0)
	if err := checkCost(file); err != errTooCostly {
		t.Fatalf("4 GiB of Argon2 was allowed: %v", err)
	}
	_, err := (&Backend{}).Check(context.Background(), vaultkit.Config{"database": base64.StdEncoding.EncodeToString(file), "password": "x"})
	if err != errTooCostly {
		t.Fatalf("check = %v", err)
	}
}
