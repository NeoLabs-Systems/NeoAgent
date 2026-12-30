package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"

	"github.com/NeoLabs-Systems/neoagent/internal/memory"
)

// ownerLanguage is what is known of the language to use with an owner, for
// every prompt whose text reaches them or their memory: what they said about
// it, to this agent or another one, or else the language of their app. The rule
// that goes with it is prompts/base/language.md.
func ownerLanguage(ctx context.Context, db *dbx.DB, mm *memory.Manager, userID int64, agentID string) string {
	if mm != nil {
		if wish, err := mm.LanguagePreference(ctx, userID, agentID); err == nil && wish != "" {
			return fmt.Sprintf("The owner said which language to use with them: %q", wish)
		}
	}
	var raw sql.NullString
	_ = db.R.QueryRowContext(ctx, `SELECT COALESCE(
		(SELECT value FROM agent_settings WHERE user_id = ?1 AND agent_id = ?2 AND key = 'ui_language'),
		(SELECT value FROM user_settings WHERE user_id = ?1 AND key = 'ui_language'))`, userID, agentID).Scan(&raw)
	var code string
	if json.Unmarshal([]byte(raw.String), &code) != nil || code == "" {
		return ""
	}
	return fmt.Sprintf("The owner has not said which language to use with them. The language of their app is %q.", code)
}

// memoryLanguage has everything a thread leaves in memory written in one
// language, so it does not pull later replies into another one.
func memoryLanguage(known string) string {
	return "Write the summary, the lists and every memory in the owner's language, whatever language the thread, the tool results or the known facts are in: the one they asked for, else the one they write in. " + known +
		" Evidence and last_verified_facts keep the words of the thread. Reuse the subject and predicate of a known fact unchanged, also when they are in another language."
}
