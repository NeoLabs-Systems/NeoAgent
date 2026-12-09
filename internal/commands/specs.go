package commands

import "strings"

// Spec is one slash command: what the help, the app's suggestions and
// Discord's native commands list.
type Spec struct {
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases,omitempty"`
	Description string   `json:"description"`
	Args        []Arg    `json:"args,omitempty"`
}

// Arg is an optional word after the command.
type Arg struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Choices     []string `json:"choices,omitempty"`
}

// Specs are the commands, in help order.
var Specs = []Spec{
	{Name: "new", Aliases: []string{"clear"}, Description: "clear conversation context"},
	{Name: "stop", Description: "abort active runs and clear pending queue"},
	{Name: "status", Description: "show current run/queue status"},
	{Name: "tools", Description: "list available built-in tools"},
	{Name: "memory", Description: "quick memory summary"},
	{Name: "tasks", Description: "list latest task runs and configured tasks",
		Args: []Arg{{Name: "view", Description: "which tasks to show", Choices: []string{"recent", "scheduled"}}}},
	{Name: "models", Description: "list currently available models"},
	{Name: "skills", Description: "list enabled skills"},
	{Name: "help", Description: "show this message"},
}

// aliases maps every name a command answers to onto its Spec name.
var aliases = func() map[string]string {
	out := map[string]string{}
	for _, s := range Specs {
		out[s.Name] = s.Name
		for _, a := range s.Aliases {
			out[a] = s.Name
		}
	}
	return out
}()

var helpCommands = func() string {
	lines := []string{"**Available commands**"}
	for _, s := range Specs {
		names := []string{"`/" + s.Name + "`"}
		for _, a := range s.Aliases {
			names = append(names, "`/"+a+"`")
		}
		lines = append(lines, "- "+strings.Join(names, " or ")+" - "+s.Description)
	}
	return strings.Join(lines, "\n")
}()

var helpText = helpCommands + "\n\nMessaging also accepts `!command` aliases (for example `!stop`)."
