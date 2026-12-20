package wiring

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

func TestImportMainDoesNotReplaceChosenDefault(t *testing.T) {
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "import.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	if _, err = db.W.Exec(`INSERT INTO users (id,username,password) VALUES(1,'owner','x');
		INSERT INTO agents(id,user_id,slug,display_name,is_default) VALUES('work',1,'work','Work',1)`); err != nil {
		t.Fatal(err)
	}
	host := importHost{db: db}
	var first string
	for i := 0; i < 2; i++ {
		main, err := host.EnsureMainAgent(ctx, 1)
		if err != nil || main.Slug != "main" || main.ID == "" || (i > 0 && main.ID != first) {
			t.Fatalf("pass %d: %+v %v", i, main, err)
		}
		first = main.ID
		var count int
		var chosen string
		if err := db.R.QueryRow(`SELECT COUNT(*),COALESCE(MAX(id),'') FROM agents WHERE user_id=1 AND is_default=1`).Scan(&count, &chosen); err != nil || count != 1 || chosen != "work" {
			t.Fatalf("pass %d default count=%d id=%q err=%v", i, count, chosen, err)
		}
	}
}
