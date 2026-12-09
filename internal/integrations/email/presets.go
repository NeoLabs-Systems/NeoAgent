package email

import (
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/mailbox"
)

// preset is a choice in the setup dialog: a mail provider, or a calendar
// link (feed).
type preset struct {
	mailbox.Preset
	feed bool
}

var presets = func() []preset {
	var out []preset
	for _, p := range mailbox.Presets {
		if p.Custom {
			out = append(out, preset{Preset: mailbox.Preset{ID: "ical", Label: "Calendar link (iCal)", Icon: "calendar",
				Help: "Paste a calendar's iCal address to let the agent read it. Google Calendar: Settings › your calendar › Integrate calendar › Secret address in iCal format. Outlook: Settings › Calendar › Shared calendars › Publish a calendar, then the ICS link. iCloud: share the calendar as a Public Calendar. The agent can read it but not change it."},
				feed: true})
		}
		out = append(out, preset{Preset: p})
	}
	return out
}()

func findPreset(id any) *preset {
	key := strings.TrimSpace(dyn.Str(id))
	i := slices.IndexFunc(presets, func(p preset) bool { return p.ID == key })
	if i < 0 {
		return nil
	}
	return &presets[i]
}

func orNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// forClient is a preset as the setup dialog lists it.
func (p preset) forClient() dyn.Ordered {
	return dyn.Ordered{
		{Key: "id", Value: p.ID}, {Key: "label", Value: p.Label}, {Key: "icon", Value: p.Icon}, {Key: "help", Value: p.Help},
		{Key: "passwordUrl", Value: orNull(p.PasswordURL)}, {Key: "custom", Value: p.Custom}, {Key: "feed", Value: p.feed},
		{Key: "unsupported", Value: p.Unsupported}, {Key: "alternativeProvider", Value: orNull(p.AlternativeProvider)},
		{Key: "calendar", Value: p.Custom || p.CalDAVURL != ""}, {Key: "contacts", Value: p.Custom || p.CardDAVURL != ""},
	}
}
