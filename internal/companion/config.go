// Package companion is `neoagent connect`: this machine as a command-line
// device of a NeoAgent server elsewhere. It runs no server of its own; it
// holds a device token and answers the server's shell and file commands over
// the companion socket, with the same handler the server uses for itself.
package companion

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Config is what pairing leaves on this machine.
type Config struct {
	Server       string `json:"server"`
	DeviceID     string `json:"deviceId"`
	ActivationID string `json:"activationId"`
	Token        string `json:"token"`
	Label        string `json:"label"`
	// Workspace is the root the server's file commands see.
	Workspace string `json:"workspace"`
}

// ConfigPath is where the config lives under the NeoAgent data directory.
func ConfigPath(dataDir string) string { return filepath.Join(dataDir, "companion.json") }

// ErrNotPaired means this machine has no saved connection.
var ErrNotPaired = errors.New("This machine is not connected to a NeoAgent server. Run `neoagent connect <server> <code>` with a code from Devices › Add device in the app.")

// LoadConfig reads the saved connection.
func LoadConfig(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotPaired
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if c.Server == "" || c.DeviceID == "" || c.Token == "" {
		return nil, ErrNotPaired
	}
	return &c, nil
}

// Save writes the config readable by this user only: it holds the token.
func (c *Config) Save(path string) error {
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
