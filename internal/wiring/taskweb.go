package wiring

import (
	"context"
	"errors"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/handlers"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks"
)

// taskWebMaxBytes bounds a watched JSON answer or feed: larger than a tool
// call's answer, since a feed is read whole.
const taskWebMaxBytes = 2 * 1024 * 1024

// taskWebAdapter lets routines read the public web through the requester the
// http_request and web_extract tools use, with the same safeguards.
type taskWebAdapter struct{ h *handlers.HTTPRequester }

func newTaskWeb(version string, getenv func(string) string) taskWebAdapter {
	h := handlers.NewHTTPRequester(version, getenv)
	h.MaxResponseBytes = taskWebMaxBytes
	return taskWebAdapter{h: h}
}

func (a taskWebAdapter) Fetch(ctx context.Context, url string) (tasks.WebResponse, error) {
	resp, err := a.h.Do(ctx, dyn.Map{"url": url, "headers": dyn.Map{
		"accept": "application/json, application/rss+xml, application/atom+xml, application/xml, text/*;q=0.9, */*;q=0.5",
	}})
	if err != nil {
		return tasks.WebResponse{}, err
	}
	status, _ := dyn.Float(resp["status"])
	return tasks.WebResponse{
		Status: int(status), URL: dyn.Str(resp["finalUrl"]),
		ContentType: dyn.Str(dyn.Get(resp, "headers", "content-type")), Body: dyn.Str(resp["body"]),
	}, nil
}

func (a taskWebAdapter) Read(ctx context.Context, url string) (tasks.WebPage, error) {
	page := a.h.Extract(ctx, url)
	if msg := dyn.Str(page["error"]); msg != "" {
		return tasks.WebPage{}, errors.New(msg)
	}
	final := dyn.Str(page["finalUrl"])
	if final == "" {
		final = url
	}
	return tasks.WebPage{URL: final, Title: dyn.Str(page["title"]), Content: dyn.Str(page["content"])}, nil
}
