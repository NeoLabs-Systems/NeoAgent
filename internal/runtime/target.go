package runtime

import (
	"fmt"
	"strings"
)

// Target identifies which computer a run or command addresses.
// Provider is "", "cloud", "daytona", or "local"; DeviceID is optional and only valid with "local".
type Target struct {
	Provider string
	DeviceID string
}

// ParseTarget parses "", "cloud", "daytona", "local", or "local:<deviceId>".
func ParseTarget(s string) (Target, error) {
	raw := strings.TrimSpace(s)
	if raw == "" {
		return Target{}, nil
	}
	lower := strings.ToLower(raw)
	if lower == ProviderCloud {
		return Target{Provider: ProviderCloud}, nil
	}
	if lower == ProviderLocal {
		return Target{Provider: ProviderLocal}, nil
	}
	if lower == ProviderDaytona {
		return Target{Provider: ProviderDaytona}, nil
	}
	if strings.HasPrefix(lower, ProviderLocal+":") {
		deviceID := strings.TrimSpace(raw[len(ProviderLocal)+1:])
		if deviceID == "" {
			return Target{}, &CodedError{Message: "Device target is missing a device ID.", Code: "INVALID_DEVICE_TARGET", Status: 400}
		}
		if strings.ContainsAny(deviceID, " \t\r\n") {
			return Target{}, &CodedError{Message: "Device ID must not contain whitespace.", Code: "INVALID_DEVICE_TARGET", Status: 400}
		}
		return Target{Provider: ProviderLocal, DeviceID: deviceID}, nil
	}
	return Target{}, &CodedError{Message: fmt.Sprintf("Computer provider must be cloud, daytona, local, or local:<deviceId> (got %q).", raw), Code: "INVALID_DEVICE_TARGET", Status: 400}
}

// String returns the canonical form: "", "cloud", "daytona", "local", or "local:<deviceId>".
func (t Target) String() string {
	switch t.Provider {
	case "":
		return ""
	case ProviderCloud:
		return ProviderCloud
	case ProviderLocal:
		if t.DeviceID != "" {
			return ProviderLocal + ":" + t.DeviceID
		}
		return ProviderLocal
	default:
		return t.Provider
	}
}

// IsZero reports an unset target.
func (t Target) IsZero() bool { return t.Provider == "" }

// IsLocal reports a local computer target (with or without an explicit device ID).
func (t Target) IsLocal() bool { return t.Provider == ProviderLocal }

// IsDaytona reports the user's Daytona sandbox.
func (t Target) IsDaytona() bool { return t.Provider == ProviderDaytona }

// IsCloud reports a cloud computer target.
func (t Target) IsCloud() bool { return t.Provider == ProviderCloud }
