package runtime

// Settings are the runtime settings. The shape is fixed; `runtime_backend` is
// the isolation technology TERMINAL_ENV selected.
type Settings struct {
	RuntimeProfile  string `json:"runtime_profile"`
	ComputerBackend string `json:"computer_backend"`
	AndroidBackend  string `json:"android_backend"`
	McpBackend      string `json:"mcp_backend"`
	RuntimeBackend  string `json:"runtime_backend"`
}

// RuntimeSettingKeys are the keys a runtime settings object has, in order.
var RuntimeSettingKeys = []string{"runtime_profile", "computer_backend", "android_backend", "mcp_backend", "runtime_backend"}

// RuntimeSettings returns the fixed settings for a TERMINAL_ENV value.
func RuntimeSettings(terminalEnv string) Settings {
	return Settings{
		RuntimeProfile:  "cloud-computer",
		ComputerBackend: "cloud",
		AndroidBackend:  "host",
		McpBackend:      "host-remote",
		RuntimeBackend:  string(ParseTerminalEnv(terminalEnv)),
	}
}
