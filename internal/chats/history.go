package chats

import (
	"database/sql"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/jsonobj"
	"github.com/NeoLabs-Systems/neolabs-go/apperr"
)

// The history of the main chat is its transcript plus the messages of every
// other platform; a further chat has its transcript only. Stored times are
// "YYYY-MM-DD HH:MM:SS" or ISO 8601, so they are ordered as instants; source
// and id break ties, which makes the three a paging cursor.
const (
	transcriptRows = `SELECT h.id, h.role, h.content, COALESCE(json_extract(h.metadata, '$.platform'), 'web') AS platform,
		NULL AS sender_name, h.created_at, h.agent_run_id AS run_id, h.metadata, NULL AS tool_calls, 'conversation' AS history_source
		FROM conversation_history h WHERE `
	platformRows = ` UNION ALL
		SELECT id, role, content, platform, json_extract(metadata, '$.senderName'), created_at, run_id, metadata, tool_calls, 'message'
		FROM messages WHERE user_id = @userId AND agent_id = @agentId AND platform != 'web'`
	rowInstant    = `julianday(CASE WHEN instr(created_at, 'T') > 0 THEN created_at ELSE replace(created_at, ' ', 'T') || 'Z' END)`
	cursorInstant = `julianday(CASE WHEN instr(@beforeCreatedAt, 'T') > 0 THEN @beforeCreatedAt ELSE replace(@beforeCreatedAt, ' ', 'T') || 'Z' END)`
	beforeCursor  = ` WHERE ` + rowInstant + ` < ` + cursorInstant + `
		OR (` + rowInstant + ` = ` + cursorInstant + ` AND history_source < @beforeSource)
		OR (` + rowInstant + ` = ` + cursorInstant + ` AND history_source = @beforeSource AND id < @beforeId)`
)

// history answers the newest page of a chat, or the page before the cursor,
// oldest message first. Without a conversationId it is the agent's main chat,
// which is all that apps from before there were several know.
func (a *API) history(r *http.Request, userID int64, _ map[string]any) (any, error) {
	query := r.URL.Query()
	limit := 40
	if n, err := strconv.Atoi(query.Get("limit")); err == nil && n > 0 {
		limit = min(n, 100)
	}
	chat := Chat{Main: true}
	var err error
	if id := strings.TrimSpace(query.Get("conversationId")); id != "" {
		if chat, err = a.Chats.Chat(r.Context(), userID, id); err != nil {
			return nil, err
		}
	} else if chat.AgentID, err = a.Agents.Resolve(r.Context(), userID, requestedAgent(r)); err != nil {
		return nil, err
	}
	where, args := transcriptOf(userID, chat)
	statement := `SELECT * FROM (` + transcriptRows + where
	if chat.Main {
		statement += platformRows
	}
	statement += `)`
	args = append(args, sql.Named("limit", limit+1))
	createdAt := strings.TrimSpace(query.Get("beforeCreatedAt"))
	source := strings.TrimSpace(query.Get("beforeSource"))
	id := strings.TrimSpace(query.Get("beforeId"))
	if createdAt != "" && source != "" && id != "" {
		cursorID, err := strconv.ParseInt(id, 10, 64)
		if err != nil || cursorID <= 0 {
			return nil, apperr.New(http.StatusBadRequest, "Invalid message cursor", "")
		}
		statement += beforeCursor
		args = append(args, sql.Named("beforeCreatedAt", createdAt), sql.Named("beforeSource", source), sql.Named("beforeId", cursorID))
	}
	statement += ` ORDER BY ` + rowInstant + ` DESC, history_source DESC, id DESC LIMIT @limit`

	rows, err := a.Chats.DB.R.QueryContext(r.Context(), statement, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages, err := jsonobj.FromRows(rows)
	if err != nil {
		return nil, err
	}

	hasMore := len(messages) > limit
	messages = messages[:min(len(messages), limit)]
	var nextCreatedAt, nextSource, nextID any
	if len(messages) > 0 {
		oldest := messages[len(messages)-1]
		nextCreatedAt, _ = oldest.Get("created_at")
		nextSource, _ = oldest.Get("history_source")
		if v, ok := oldest.Get("id"); ok {
			if n, isInt := v.(int64); isInt {
				nextID = strconv.FormatInt(n, 10)
			}
		}
	}
	slices.Reverse(messages)
	return jsonobj.New("messages", messages, "agentId", chat.AgentID, "hasMore", hasMore,
		"nextBeforeCreatedAt", nextCreatedAt, "nextBeforeSource", nextSource, "nextBeforeId", nextID), nil
}

// requestedAgent is the agent a request names, in its query or its header.
func requestedAgent(r *http.Request) string {
	if id := strings.TrimSpace(r.URL.Query().Get("agentId")); id != "" {
		return id
	}
	return strings.TrimSpace(r.Header.Get("X-Agent-Id"))
}
