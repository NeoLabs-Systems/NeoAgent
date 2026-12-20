package weather

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
)

type forecastFixture string

func (f forecastFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Hostname() != "api.open-meteo.com" || req.URL.Path != "/v1/forecast" {
		return nil, fmt.Errorf("unexpected fixture request: %s %s", req.Method, req.URL.Path)
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(string(f))),
	}, nil
}

func TestForecastDistinguishesMissingAndClearWeatherCodes(t *testing.T) {
	for _, tc := range []struct {
		name, current, want string
	}{
		{"missing current reading", "null", "Unknown"},
		{"clear current reading", "0", "Clear sky"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"current":{"weather_code":%s},"hourly":{"time":["2026-12-17T21:00","2026-12-17T22:00"],"weather_code":[null,0]}}`, tc.current)
			p := New(&integrations.Services{HTTP: &http.Client{Transport: forecastFixture(body)}})
			out, err := p.forecast(context.Background(), location{label: "Fixture"}, 2)
			if err != nil {
				t.Fatal(err)
			}
			if got := out.current.Get("weather_label"); got != tc.want {
				t.Errorf("current label = %v, want %q", got, tc.want)
			}
			if len(out.hourly) != 2 {
				t.Fatalf("got %d hourly rows, want 2", len(out.hourly))
			}
			if missing, clear := out.hourly[0], out.hourly[1]; missing.Get("weatherCode") != nil || missing.Get("weatherLabel") != "Unknown" ||
				clear.Get("weatherCode") != 0.0 || clear.Get("weatherLabel") != "Clear sky" {
				t.Errorf("unexpected hourly conditions: missing=%v, clear=%v", missing, clear)
			}
		})
	}
}
