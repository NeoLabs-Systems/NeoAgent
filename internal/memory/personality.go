package memory

import (
	"context"
	"database/sql"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
)

const SpeakingPreferenceSubject = "NeoAgent speaking preferences"

var preferenceTopicSeparators = strings.NewReplacer("-", "", "_", "", " ", "")

// SpeakingPreference is a current instruction in the owner's own words.
type SpeakingPreference struct {
	Topic     string `json:"topic"`
	Text      string `json:"text"`
	MessageID int64  `json:"-"`
}

// SpeakingPreferences reads active, owner-authored notes from the same
// versioned fact store as other memories. Archived or superseded notes stop
// shaping replies without having to reconcile a second copy of the profile.
func (m *Manager) SpeakingPreferences(ctx context.Context, userID int64, agentID string) ([]SpeakingPreference, error) {
	scoped, err := m.agentID(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	preferences, err := m.speakingPreferences(ctx, userID, scoped)
	return preferences[:min(len(preferences), 12)], err
}

// IsLanguage says whether a preference is about the language to speak.
func (p SpeakingPreference) IsLanguage() bool {
	return strings.Contains(preferenceTopicSeparators.Replace(strings.ToLower(p.Topic)), "language")
}

// LanguagePreference is what the owner said about the language to use with
// them, in their words, or "". It is about the person rather than the agent, so
// what they told one agent holds for the others until they tell those otherwise.
func (m *Manager) LanguagePreference(ctx context.Context, userID int64, agentID string) (string, error) {
	scoped, err := m.agentID(ctx, userID, agentID)
	if err != nil {
		return "", err
	}
	for _, scope := range []string{scoped, anyAgent} {
		preferences, err := m.speakingPreferences(ctx, userID, scope)
		if err != nil {
			return "", err
		}
		for _, p := range preferences {
			if p.IsLanguage() {
				return p.Text, nil
			}
		}
	}
	return "", nil
}

// anyAgent stands for all agents of a user.
const anyAgent = ""

// speakingPreferences are the newest first, one for each topic.
func (m *Manager) speakingPreferences(ctx context.Context, userID int64, scoped string) ([]SpeakingPreference, error) {
	rows, err := m.db.R.QueryContext(ctx, `SELECT f.predicate, m.content, m.metadata_json,
		COALESCE(CAST(json_extract(CASE WHEN json_valid(m.metadata_json) THEN m.metadata_json ELSE '{}' END, '$.ownerMessageId') AS INTEGER), 0) AS message_id
		FROM memory_facts f JOIN memories m ON m.id = f.memory_id
		WHERE m.user_id = ? AND (? = '' OR m.agent_id = ?) AND m.archived = 0
		  AND m.category = 'assistant_self' AND m.scope_type = 'agent' AND m.scope_id = m.agent_id
		  AND f.subject = ? AND f.status = 'active'
		  AND (f.valid_from IS NULL OR datetime(f.valid_from) <= datetime(?))
		  AND (f.valid_to IS NULL OR datetime(f.valid_to) > datetime(?))
		ORDER BY message_id DESC, m.rowid DESC`,
		userID, scoped, scoped, SpeakingPreferenceSubject, m.nowISO(), m.nowISO())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SpeakingPreference
	seen := map[string]bool{}
	for rows.Next() {
		var p SpeakingPreference
		var raw sql.NullString
		if err := rows.Scan(&p.Topic, &p.Text, &raw, &p.MessageID); err != nil {
			return nil, err
		}
		meta := jsx.ParseObject(raw.String)
		if Provenance(p.Text, nil, meta) != "verified" {
			continue
		}
		key := preferenceTopicSeparators.Replace(strings.ToLower(p.Topic))
		if !seen[key] {
			out = append(out, p)
			seen[key] = true
		}
	}
	return out, rows.Err()
}

// IsNewerThan checks whether this topic was already corrected in a later turn.
func (p SpeakingPreference) IsNewerThan(topic string, messageID int64) bool {
	return p.MessageID > messageID &&
		preferenceTopicSeparators.Replace(strings.ToLower(p.Topic)) == preferenceTopicSeparators.Replace(strings.ToLower(topic))
}

// OwnerConversationCue turns a model's classification of the current private
// message into a memory of what the owner actually said. Only the verbatim
// excerpt earns verification. The model's topic and grouping are still hints.
func OwnerConversationCue(candidate Candidate, authored string) (Candidate, bool) {
	quote := nfcCollapse(candidate.Evidence)
	if candidate.Relation == "derives" || quote == "" || !strings.Contains(nfcCollapse(authored), quote) ||
		!MemoryStorageDecision(quote).Allow {
		return Candidate{}, false
	}
	candidate.Memory = quote
	candidate.Evidence = quote
	candidate.Object = quote
	if candidate.Category == "assistant_self" {
		candidate.Subject = SpeakingPreferenceSubject
		candidate.Relation = "updates"
		candidate.IsStatic = true
	}
	return candidate, true
}
