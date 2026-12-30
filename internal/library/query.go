package library

import "strings"

// conditions collects the WHERE of a source.
type conditions struct {
	text []string
	args []any
}

func (c *conditions) add(condition string, args ...any) {
	c.text = append(c.text, condition)
	c.args = append(c.args, args...)
}

// is narrows to one value of a column unless value is empty.
func (c *conditions) is(column, value string) {
	if value != "" {
		c.add(column+" = ?", value)
	}
}

// contains narrows to rows with text in one of the columns.
func (c *conditions) contains(text string, columns ...string) {
	if text == "" {
		return
	}
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
	parts := make([]string, len(columns))
	args := make([]any, len(columns))
	for i, column := range columns {
		parts[i], args[i] = column+` LIKE ? ESCAPE '\'`, pattern
	}
	c.add("("+strings.Join(parts, " OR ")+")", args...)
}

func (c *conditions) where() string { return " WHERE " + strings.Join(c.text, " AND ") + " " }

// chatOfRun joins the chat c in which the run named by a column was going on; a
// sub-agent works in that of the run it helps.
func chatOfRun(column string) string {
	return ` LEFT JOIN agent_runs r ON r.id = ` + column + ` LEFT JOIN agent_runs p ON p.id = r.parent_run_id
		LEFT JOIN conversations c ON c.id = COALESCE(NULLIF(r.conversation_id, ''), p.conversation_id)`
}

// chatTitle is what the user knows a joined conversation by. On a messenger the
// stored one starts with the messenger's name.
func chatTitle(alias string) string {
	return `COALESCE(replace(` + alias + `.title, ` + alias + `.platform || ' — ', ''), '')`
}

func chat(id, title string) *Chat {
	if id == "" {
		return nil
	}
	return &Chat{ID: id, Title: title}
}

func matches(text string, in ...string) bool {
	text = strings.ToLower(text)
	for _, s := range in {
		if strings.Contains(strings.ToLower(s), text) {
			return true
		}
	}
	return text == ""
}

// small is the address of a small picture of what is at an address.
func small(address string) string {
	if strings.Contains(address, "?") {
		return address + "&width=480"
	}
	return address + "?width=480"
}
