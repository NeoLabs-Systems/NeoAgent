package credentials

import (
	"sort"
	"strings"
)

// Item is one vault entry as every source presents it. A source converts its
// own format (Bitwarden JSON, a 1Password item, ...) into this shape; the
// broker never reads a source's native format.
type Item struct {
	ID       string
	Name     string
	Username string
	Password string
	// HasPassword is set when the entry has a password slot, even an empty one.
	HasPassword bool
	// URIs are the addresses saved on the entry, as the source stores them.
	URIs   []string
	Fields []Field
	// Partial is set when a listing gave the entry without its fields; Item
	// reads them.
	Partial bool
}

// Field is a custom field of an item. Type is the source's field kind (for
// Bitwarden 0 text, 1 hidden, 2 boolean); the broker only passes it on.
type Field struct {
	ID, Name, Value string
	Type            float64
}

// Field references a binding stores for the login slots.
const (
	UsernameRef = "login.username"
	PasswordRef = "login.password"
)

// Read is the value of login.username, login.password, or a custom field by
// id or name; "" when there is none.
func (it Item) Read(reference string) string {
	ref := jsTrim(reference)
	switch ref {
	case UsernameRef:
		return it.Username
	case PasswordRef:
		return it.Password
	}
	for _, f := range it.Fields {
		if f.ID == ref || f.Name == ref {
			return f.Value
		}
	}
	return ""
}

// origins are the HTTPS origins saved as URIs on the item, sorted.
func (it Item) origins() []string {
	seen := map[string]bool{}
	origins := []string{}
	for _, uri := range it.URIs {
		o, err := normalizeHTTPSOrigin(uri)
		if err != nil || seen[o] {
			continue
		}
		seen[o] = true
		origins = append(origins, o)
	}
	sort.Strings(origins)
	return origins
}

// ItemField is a custom field of a vault item, without its value.
type ItemField struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Type float64 `json:"type"`
}

// SafeItem is what the user sees of a vault item: no secrets.
type SafeItem struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	UsernameMasked string      `json:"usernameMasked"`
	Origins        []string    `json:"origins"`
	HasPassword    bool        `json:"hasPassword"`
	Fields         []ItemField `json:"fields"`
	// Partial: the listing left out the fields; the single-item read has them.
	Partial bool `json:"partial,omitempty"`
}

func maskUsername(username string) string {
	if username == "" {
		return ""
	}
	n := utf16Len(username)
	stars := min(8, max(3, n-2))
	out := utf16Slice(username, 0, 1) + strings.Repeat("*", stars)
	if n > 1 {
		out += utf16Slice(username, n-1, n)
	}
	return out
}

func sanitizeItem(it Item) SafeItem {
	fields := []ItemField{}
	for _, f := range it.Fields {
		if f.ID != "" || f.Name != "" {
			fields = append(fields, ItemField{ID: f.ID, Name: f.Name, Type: f.Type})
		}
	}
	name := it.Name
	if name == "" {
		name = "Untitled"
	}
	return SafeItem{
		ID: it.ID, Name: name, UsernameMasked: maskUsername(it.Username),
		Origins: it.origins(), HasPassword: it.HasPassword, Fields: fields, Partial: it.Partial,
	}
}
