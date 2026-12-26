package runtime

import "context"

// headless is the Desktop of a computer without a screen.
type headless struct{}

func noSandboxScreen() error {
	return &CodedError{Message: "A sandbox has no interactive desktop or managed browser; it runs shell commands and files. Use the cloud computer or a device with a screen for interactive desktop/browser control.", Code: "COMPUTER_NO_SCREEN", Status: 409}
}

func (headless) Status(context.Context) *Object {
	return obj("available", false, "error", noSandboxScreen().Error())
}
func (headless) Screenshot(context.Context) (*Object, error)    { return nil, noSandboxScreen() }
func (headless) Observe(context.Context, bool) (*Object, error) { return nil, noSandboxScreen() }
func (headless) ClickPoint(context.Context, any, any, any) (*Object, error) {
	return nil, noSandboxScreen()
}
func (headless) MouseMove(context.Context, any, any) (*Object, error) { return nil, noSandboxScreen() }
func (headless) Drag(context.Context, any, any, any, any, any) (*Object, error) {
	return nil, noSandboxScreen()
}
func (headless) Scroll(context.Context, any, any) (*Object, error) { return nil, noSandboxScreen() }
func (headless) TypeText(context.Context, string, bool) (*Object, error) {
	return nil, noSandboxScreen()
}
func (headless) PressKey(context.Context, string) (*Object, error)  { return nil, noSandboxScreen() }
func (headless) LaunchApp(context.Context, string) (*Object, error) { return nil, noSandboxScreen() }
func (headless) AccessibilityTree(context.Context) (*Object, error) { return nil, noSandboxScreen() }

var _ Desktop = headless{}
