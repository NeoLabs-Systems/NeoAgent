package tasks

import (
	"slices"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

func TestCalendarStartingPollHonorsCatchUpWindow(t *testing.T) {
	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	for _, provider := range []struct {
		name, tool, minArg, maxArg string
		poll                       *Poll
		wrap                       func([]any) any
	}{
		{
			name: "Google Calendar", tool: "google_workspace_calendar_list_events", minArg: "time_min", maxArg: "time_max",
			poll: googleCalendarStartingAdapter.Poll, wrap: func(events []any) any { return args("upcomingTimedEvents", events) },
		},
		{
			name: "Outlook Calendar", tool: "microsoft_365_calendar_list_events", minArg: "start", maxArg: "end",
			poll: outlookCalendarStartingAdapter.Poll, wrap: func(events []any) any { return args("upcomingTimedEvents", events) },
		},
		{
			name: "Nextcloud Calendar", tool: "nextcloud_list_events", minArg: "start", maxArg: "end",
			poll: nextcloudCalendarStartingAdapter.Poll, wrap: func(events []any) any { return events },
		},
	} {
		t.Run(provider.name, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				lead float64
			}{
				{"ten-minute lead", 10},
				{"zero lead", 0},
				{"long lead", 60},
			} {
				t.Run(tc.name, func(t *testing.T) {
					lead := time.Duration(tc.lead) * time.Minute
					target := now.Add(lead)
					lower := target.Add(-10 * time.Minute)
					upper := target.Add(time.Minute)
					eventAt := func(id string, at time.Time) *jsv.Object {
						return args("id", id, "uid", id, "start", jsv.ISO(at), "end", jsv.ISO(at.Add(2*time.Hour)))
					}
					items := []any{
						eventAt("future", target.Add(time.Second)),
						eventAt("due", target),
						eventAt("overlaps-from-earlier", lower.Add(-time.Hour)),
						eventAt("missed-by-one-second", lower.Add(-time.Second)),
						eventAt("lower-boundary", lower).Set("start", lower.In(time.FixedZone("test", 7200)).Format(time.RFC3339)),
						eventAt("all-day", lower).Set("allDay", true),
						eventAt("date-only", lower).Set("start", "2026-06-01"),
						eventAt("bad-date", lower).Set("start", "invalidTdate"),
					}
					rows, err := provider.poll.FetchRows(func(name string, req *jsv.Object) (any, error) {
						if name != provider.tool || req.Val(provider.minArg) != jsv.ISO(lower) || req.Val(provider.maxArg) != jsv.ISO(upper) {
							t.Fatalf("unexpected calendar request %q: %s", name, jsv.Stringify(req))
						}
						return provider.wrap(items), nil
					}, args("minutesBefore", tc.lead, "calendar", "personal"), "", now)
					if err != nil {
						t.Fatal(err)
					}
					var got []string
					for _, row := range rows {
						got = append(got, jsv.Text(dig(row.Context, "triggerEvent", "eventId")))
					}
					if want := []string{"lower-boundary", "due"}; !slices.Equal(got, want) {
						t.Fatalf("calendar trigger rows = %v, want %v", got, want)
					}
				})
			}
		})
	}
}
