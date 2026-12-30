package handlers

import (
	"testing"
	"time"
)

func TestOneRunDrivesAScreenAtATime(t *testing.T) {
	var s screens
	now := time.Now()
	first, second := &Run{UserID: 1, RunID: "first"}, &Run{UserID: 1, RunID: "second"}
	helper := &Run{UserID: 1, RunID: "helper", ScreenRun: "first"}
	free := func(run *Run, tool string, at time.Time) bool { return s.take(run, tool, at) == "" }

	if !free(first, "browser_navigate", now) || !free(helper, "browser_click", now) {
		t.Fatal("the first run and its sub-agent must get the browser")
	}
	if free(second, "browser_screenshot", now.Add(time.Minute)) {
		t.Error("two runs share one page")
	}
	if !free(second, "desktop_click", now) || !free(second, "execute_command", now) {
		t.Error("the browser blocks other tools")
	}
	if !free(&Run{UserID: 1, RunID: "second", DeviceTarget: "laptop"}, "browser_click", now) || !free(&Run{UserID: 2, RunID: "other"}, "browser_click", now) {
		t.Error("another device or account has a browser of its own")
	}
	if !free(second, "browser_click", now.Add(screenIdle)) || free(first, "browser_click", now.Add(screenIdle)) {
		t.Error("a browser left alone goes to whoever asks next")
	}
	s.release("second")
	if !free(first, "browser_click", now.Add(screenIdle)) {
		t.Error("the browser of a finished run stays taken")
	}
}
