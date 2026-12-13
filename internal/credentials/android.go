package credentials

import (
	"context"
	"errors"
	"fmt"
)

// Android finds the agent's Android device.
type Android interface {
	DeviceForUser(ctx context.Context, userID int64) (AndroidDevice, error)
}

// AndroidSelector names the field to focus before typing, as android_type
// does; all empty types into the field that has focus.
type AndroidSelector struct {
	Text, ResourceID, Description, ClassName string
}

// AndroidDevice is the part of an Android device the broker uses.
type AndroidDevice interface {
	// ForegroundPackage is the package of the app on screen.
	ForegroundPackage(ctx context.Context) (string, error)
	// TypeSecret focuses the field, optionally clears it, types text and
	// optionally presses Enter. It must never return or log the text.
	TypeSecret(ctx context.Context, field AndroidSelector, text string, clear, pressEnter bool) error
}

// AndroidFillResult is what the model learns of an Android fill.
type AndroidFillResult struct {
	Success bool   `json:"success"`
	Binding string `json:"binding"`
	Package string `json:"package"`
	Stage   string `json:"stage"`
	Message string `json:"message"`
}

func (b *Broker) androidDevice(ctx context.Context, userID int64) (AndroidDevice, error) {
	b.mu.Lock()
	android := b.android
	b.mu.Unlock()
	if android == nil {
		return nil, errors.New("Android device is unavailable.")
	}
	device, err := android.DeviceForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if device == nil {
		return nil, errors.New("Android device is unavailable.")
	}
	return device, nil
}

// FillAndroid types one login field of an android binding into the app on
// screen, which must be one of the binding's packages. input carries
// binding_id, stage (username or password), the field selector
// (textSelector, resourceId, description, className), clear and pressEnter.
// The value is remembered for the run, so a later UI dump or screenshot text
// that shows it is scrubbed.
func (b *Broker) FillAndroid(ctx context.Context, userID int64, agentID string, input map[string]any, rc RunContext) (*AndroidFillResult, error) {
	sc, err := b.scope(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	r, err := b.bindingRow(ctx, sc, jsString(input["binding_id"]))
	if err != nil {
		return nil, err
	}
	bd, err := b.decode(r)
	if err != nil {
		return nil, err
	}
	if bd == nil || bd.usageType != "android" {
		return nil, errors.New("Android credential binding not found.")
	}
	stage := trimText(input["stage"])
	if stage != "username" && stage != "password" {
		return nil, errors.New("Credential stage must be username or password.")
	}
	device, err := b.androidDevice(ctx, sc.userID)
	if err != nil {
		return nil, err
	}
	pkg, err := device.ForegroundPackage(ctx)
	if err != nil {
		return nil, err
	}
	if !contains(bd.targetConfig.Packages, pkg) {
		return nil, fmt.Errorf("Credential binding %s is not allowed in the app on screen (%s).", bd.alias, pkg)
	}
	ref := bd.fields.PasswordField
	if stage == "username" {
		ref = derefString(bd.fields.UsernameField)
	}
	value, err := useItem(b, ctx, sc, bd, func(item Item) (string, error) {
		value := item.Read(ref)
		if value == "" {
			return "", fmt.Errorf("The saved %s is empty.", stage)
		}
		field := AndroidSelector{
			Text: trimText(input["textSelector"]), ResourceID: trimText(input["resourceId"]),
			Description: trimText(input["description"]), ClassName: trimText(input["className"]),
		}
		if err := device.TypeSecret(ctx, field, value, input["clear"] == true, input["pressEnter"] == true); err != nil {
			// A failing input command may echo what it was typing.
			return "", errors.New(redactResolvedValues(err.Error(), []string{value}))
		}
		return value, nil
	})
	if err != nil {
		_ = b.audit(ctx, sc, credentialRef{binding: bd.id}, "android_fill", pkg, "failed", err, rc.RunID)
		return nil, err
	}
	b.released.add(rc.RunID, b.now(), value)
	if err := b.audit(ctx, sc, credentialRef{binding: bd.id}, "android_fill", pkg, "success", nil, rc.RunID); err != nil {
		return nil, err
	}
	return &AndroidFillResult{Success: true, Binding: bd.alias, Package: pkg, Stage: stage,
		Message: "The " + stage + " was typed without being shown."}, nil
}
