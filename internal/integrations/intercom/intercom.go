// Package intercom reads conversations and contacts of an Intercom workspace.
package intercom

import (
	"context"
	_ "embed"
	"errors"
	"net/url"
	"regexp"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{
		BaseURL: "https://api.intercom.io",
		Headers: func(creds map[string]string) map[string]string {
			return map[string]string{
				"Authorization":    "Bearer " + creds["token"],
				"Intercom-Version": "2.11",
				"Accept":           "application/json",
			}
		},
		Identify: identify,
		Execute:  execute,
	})
}

var recordID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var me struct {
		Type  string `json:"type"`
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	if err := get(ctx, "/me", nil, &me); err != nil {
		return "", err
	}
	if me.Email != "" {
		return me.Email, nil
	}
	if me.ID == "" {
		return "", errors.New("Intercom did not return an admin.")
	}
	return me.ID, nil
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "intercom_list_conversations":
		var body struct {
			Data []struct {
				Type      string `json:"type"`
				ID        string `json:"id"`
				State     string `json:"state"`
				Open      bool   `json:"open"`
				CreatedAt int64  `json:"created_at"`
				UpdatedAt int64  `json:"updated_at"`
				Source    struct {
					Type    string `json:"type"`
					Subject string `json:"subject"`
				} `json:"source"`
			} `json:"data"`
			TotalCount int `json:"total_count"`
		}
		if err := get(ctx, "/conversations", url.Values{"per_page": []string{"20"}}, &body); err != nil {
			return nil, err
		}
		return map[string]any{"conversations": body.Data, "total_count": body.TotalCount}, nil
	case "intercom_get_conversation":
		id, _ := args["conversation_id"].(string)
		if !recordID.MatchString(id) {
			return nil, errors.New("conversation_id must be a conversation ID from intercom_list_conversations.")
		}
		var conversation map[string]any
		if err := get(ctx, "/conversations/"+id, nil, &conversation); err != nil {
			return nil, err
		}
		return conversation, nil
	case "intercom_get_contact":
		id, _ := args["contact_id"].(string)
		if !recordID.MatchString(id) {
			return nil, errors.New("contact_id must be a contact ID from an Intercom conversation.")
		}
		var contact map[string]any
		if err := get(ctx, "/contacts/"+id, nil, &contact); err != nil {
			return nil, err
		}
		return contact, nil
	default:
		return nil, errors.New("Unknown Intercom tool.")
	}
}
