package runtime

import "context"

// headless is the Desktop of a computer without a screen.
type headless struct{}

func noDaytonaScreen() error {
	return &CodedError{Message: "The Daytona sandbox has no interactive desktop or managed browser; it runs shell commands and files. Use the cloud computer or a device with a screen for interactive desktop/browser control.", Code: "COMPUTER_NO_SCREEN", Status: 409}
}

func (headless) Status(context.Context) *Object {
	return obj("available", false, "error", noDaytonaScreen().Error())
}
func (headless) Screenshot(context.Context) (*Object, error)    { return nil, noDaytonaScreen() }
func (headless) Observe(context.Context, bool) (*Object, error) { return nil, noDaytonaScreen() }
func (headless) ClickPoint(context.Context, any, any, any) (*Object, error) {
	return nil, noDaytonaScreen()
}
func (headless) MouseMove(context.Context, any, any) (*Object, error) { return nil, noDaytonaScreen() }
func (headless) Drag(context.Context, any, any, any, any, any) (*Object, error) {
	return nil, noDaytonaScreen()
}
func (headless) Scroll(context.Context, any, any) (*Object, error) { return nil, noDaytonaScreen() }
func (headless) TypeText(context.Context, string, bool) (*Object, error) {
	return nil, noDaytonaScreen()
}
func (headless) PressKey(context.Context, string) (*Object, error)  { return nil, noDaytonaScreen() }
func (headless) LaunchApp(context.Context, string) (*Object, error) { return nil, noDaytonaScreen() }
func (headless) AccessibilityTree(context.Context) (*Object, error) { return nil, noDaytonaScreen() }

var _ Desktop = headless{}
