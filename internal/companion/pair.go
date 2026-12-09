package companion

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const remoteDevicePrefix = "remote-"

var httpClient = &http.Client{Timeout: 30 * time.Second}

// NormalizeServer accepts "host", "host:port" or a full URL and returns the
// server's base URL without a trailing slash.
func NormalizeServer(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("Give the server's address, for example https://agent.example.com.")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("%q is not a server address.", raw)
	}
	return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/"), nil
}

// Pair swaps a code from the app for this machine's device token.
func Pair(ctx context.Context, server, code, label, workspace string) (*Config, error) {
	server, err := NormalizeServer(server)
	if err != nil {
		return nil, err
	}
	c := &Config{Server: server, DeviceID: remoteDevicePrefix + randomHex(12), ActivationID: randomHex(16), Label: label, Workspace: workspace}
	var out struct {
		Token string `json:"token"`
		Error string `json:"error"`
	}
	status, err := call(ctx, http.MethodPost, server+"/api/computer/devices/pair", "", map[string]any{
		"code": strings.TrimSpace(code), "deviceId": c.DeviceID, "label": label,
	}, &out)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK || out.Token == "" {
		return nil, fmt.Errorf("The server refused the code: %s", orStatus(out.Error, status))
	}
	c.Token = out.Token
	return c, nil
}

// Remove takes this machine off the account's devices and ends its token.
func Remove(ctx context.Context, c *Config) error {
	var out struct {
		Error string `json:"error"`
	}
	status, err := call(ctx, http.MethodDelete, c.Server+"/api/computer/local/device", c.Token, nil, &out)
	if err != nil {
		return err
	}
	// 401: the app already removed it.
	if status != http.StatusOK && status != http.StatusUnauthorized {
		return fmt.Errorf("The server did not remove this machine: %s", orStatus(out.Error, status))
	}
	return nil
}

func call(ctx context.Context, method, address, token string, body any, out any) (int, error) {
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			return 0, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, address, &payload)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("Could not reach %s (%s).", serverOf(address), cause(err))
	}
	defer res.Body.Close()
	_ = json.NewDecoder(res.Body).Decode(out)
	return res.StatusCode, nil
}

// serverOf trims an API address back to the server the user typed.
func serverOf(address string) string {
	if u, err := url.Parse(address); err == nil {
		return u.Scheme + "://" + u.Host
	}
	return address
}

// cause is the last, most specific part of a network error, such as
// "connection refused" or "no such host".
func cause(err error) string {
	msg := err.Error()
	if i := strings.LastIndex(msg, ": "); i >= 0 {
		return msg[i+2:]
	}
	return msg
}

func orStatus(message string, status int) string {
	if message != "" {
		return message
	}
	return http.StatusText(status)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
