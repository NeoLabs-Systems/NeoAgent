package wiring

import (
	"context"
	"fmt"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/handlers"
	"github.com/NeoLabs-Systems/neoagent/internal/desktop"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
)

type toolDeviceResolver struct {
	m *runtime.Manager
}

// sandboxDevice is the sandbox of the user's NeoRouter as a tool's device.
var sandboxDevice = &handlers.DeviceInfo{Label: "Sandbox", Provider: runtime.ProviderSandbox}

func deviceDisplayLabel(d *desktop.Device) string {
	if d == nil {
		return "Local"
	}
	if s := strings.TrimSpace(d.Label); s != "" {
		return s
	}
	if d.DeviceID != "" {
		return d.DeviceID
	}
	return "Local"
}

func (r toolDeviceResolver) ResolveDeviceArg(ctx context.Context, userID int64, rawDevice, currentTarget, originDeviceID string) (string, *handlers.DeviceInfo, error) {
	if r.m == nil {
		return currentTarget, nil, nil
	}
	ctxWithOrigin := desktop.WithOriginDevice(ctx, originDeviceID)
	reg := r.m.LocalRegistry()
	raw := strings.TrimSpace(rawDevice)

	if raw != "" {
		lower := strings.ToLower(raw)
		if lower == runtime.ProviderCloud {
			return runtime.ProviderCloud, &handlers.DeviceInfo{Label: "Cloud", Provider: runtime.ProviderCloud}, nil
		}
		if lower == runtime.ProviderSandbox {
			t, err := r.m.ResolveTarget(userKey(userID), runtime.ProviderSandbox)
			if err != nil {
				return "", nil, err
			}
			return t.String(), sandboxDevice, nil
		}
		if lower == runtime.ProviderLocal {
			if reg == nil {
				return "", nil, &runtime.CodedError{Message: "Local computer control is unavailable on this server.", Code: "LOCAL_COMPUTER_UNAVAILABLE", Status: 503}
			}
			d, err := reg.ResolveDevice(ctxWithOrigin, userID, "")
			if err != nil {
				return "", nil, err
			}
			return runtime.ProviderLocal + ":" + d.DeviceID, &handlers.DeviceInfo{ID: d.DeviceID, Label: deviceDisplayLabel(d), Provider: runtime.ProviderLocal}, nil
		}
		if strings.HasPrefix(lower, runtime.ProviderLocal+":") {
			t, err := runtime.ParseTarget(raw)
			if err != nil {
				return "", nil, err
			}
			if reg == nil {
				return "", nil, &runtime.CodedError{Message: "Local computer control is unavailable on this server.", Code: "LOCAL_COMPUTER_UNAVAILABLE", Status: 503}
			}
			d, err := reg.ResolveDevice(ctxWithOrigin, userID, t.DeviceID)
			if err != nil {
				return "", nil, err
			}
			return runtime.ProviderLocal + ":" + d.DeviceID, &handlers.DeviceInfo{ID: d.DeviceID, Label: deviceDisplayLabel(d), Provider: runtime.ProviderLocal}, nil
		}
		// Match by device ID or label, case-insensitive.
		if reg == nil {
			return "", nil, desktop.DeviceNotFound(raw)
		}
		all := reg.ListDevices(ctx, userID)
		var matches []desktop.Device
		var revokedMatch *desktop.Device
		for i := range all {
			d := all[i]
			if strings.EqualFold(d.DeviceID, raw) || strings.EqualFold(strings.TrimSpace(d.Label), raw) {
				if d.RevokedAt != nil {
					if revokedMatch == nil {
						cp := d
						revokedMatch = &cp
					}
					continue
				}
				matches = append(matches, d)
			}
		}
		if len(matches) == 0 {
			if revokedMatch != nil {
				return "", nil, desktop.DeviceRevoked(revokedMatch)
			}
			return "", nil, desktop.DeviceNotFound(raw)
		}
		chosen := matches[0]
		if len(matches) > 1 {
			exactID := -1
			for i := range matches {
				if strings.EqualFold(matches[i].DeviceID, raw) {
					exactID = i
					break
				}
			}
			if exactID >= 0 {
				chosen = matches[exactID]
			} else {
				var names []string
				var list []map[string]any
				for _, m := range matches {
					names = append(names, fmt.Sprintf("%s (%s)", deviceDisplayLabel(&m), m.DeviceID))
					list = append(list, map[string]any{"deviceId": m.DeviceID, "label": deviceDisplayLabel(&m), "online": m.Online})
				}
				return "", nil, &desktop.Error{
					Message: fmt.Sprintf("Device %q is ambiguous and matches: %s. Specify one by device ID.", raw, strings.Join(names, ", ")),
					Code:    "DEVICE_AMBIGUOUS",
					Status:  409,
					Details: map[string]any{"query": raw, "matches": list},
				}
			}
		}
		d, err := reg.ResolveDevice(ctxWithOrigin, userID, chosen.DeviceID)
		if err != nil {
			return "", nil, err
		}
		return runtime.ProviderLocal + ":" + d.DeviceID, &handlers.DeviceInfo{ID: d.DeviceID, Label: deviceDisplayLabel(d), Provider: runtime.ProviderLocal}, nil
	}

	// Omitted device argument: use currentTarget (sticky or run target) or user default.
	t, err := r.m.ResolveTarget(userKey(userID), currentTarget)
	if err != nil {
		return "", nil, err
	}
	if t.IsCloud() {
		return runtime.ProviderCloud, &handlers.DeviceInfo{Label: "Cloud", Provider: runtime.ProviderCloud}, nil
	}
	if t.IsSandbox() {
		return t.String(), sandboxDevice, nil
	}
	if reg == nil {
		return runtime.ProviderLocal, &handlers.DeviceInfo{Label: "Local", Provider: runtime.ProviderLocal}, nil
	}
	d, err := reg.ResolveDevice(ctxWithOrigin, userID, t.DeviceID)
	if err != nil {
		return "", nil, err
	}
	return runtime.ProviderLocal + ":" + d.DeviceID, &handlers.DeviceInfo{ID: d.DeviceID, Label: deviceDisplayLabel(d), Provider: runtime.ProviderLocal}, nil
}
