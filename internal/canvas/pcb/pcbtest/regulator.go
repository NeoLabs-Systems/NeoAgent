package pcbtest

import (
	"strings"
	"sync"
	"testing"
)

// Datasheet is the PDF of a voltage regulator that does not exist, the NL755, in two
// packages, laid out as real ones are.
var Datasheet = sync.OnceValue(func() []byte {
	s := &PDF{}
	s.Page().Sized(60, 60, 16, "NL755 500-mA low-dropout regulator")
	s.Put(60, 90, "NL75533PDBVR is a fixed 3.3-V version in a SOT-23 package")
	s.Put(60, 110, "1 Absolute Maximum Ratings . . . . . . . . 3")

	s.Page().Sized(60, 60, 12, "5 Pin Functions")
	pins := []float64{60, 160, 210, 260, 320}
	s.Row(80, pins, "NAME", "DBV", "DYD", "TYPE", "DESCRIPTION")
	s.Row(100, pins, "IN", "1", "4", "Power", "Input supply")
	s.Row(115, pins, "GND", "2", "2, 5", "Ground", "Ground")
	s.Row(130, pins, "EN", "3", "1", "Input", "Enable, active high")
	s.Row(145, pins, "NC", "4", "–", "–", "Not connected")
	s.Row(160, pins, "OUT", "5", "3", "Power", "Regulated output")

	s.Page().Sized(60, 60, 12, "6.1 Absolute Maximum Ratings")
	limits := []float64{60, 110, 330, 380, 430, 480}
	s.Row(80, limits, "", "", "MIN", "", "MAX", "UNIT")
	s.Row(95, limits, "", "Supply voltage", "–0.3", "", "6.5", "V")
	s.Put(60, 95, "V").Sized(66, 97, 6, "IN") // a subscript
	s.Row(110, limits, "TSTG", "Storage temperature", "–65", "", "150", "°C")
	s.Put(60, 130, "Stresses beyond those listed under Absolute Maximum Ratings may cause permanent damage.")
	s.Sized(60, 170, 12, "6.3 Recommended Operating Conditions")
	s.Row(190, limits, "", "", "MIN", "NOM", "MAX", "UNIT")
	s.Row(205, limits, "VIN", "Input voltage", "1.45", "", "5.5", "V")
	s.Row(220, limits, "IOUT", "Output current", "0", "", "500", "mA")
	s.Row(235, limits, "TJ", "Junction temperature", "–40", "", "125", "°C")

	s.Page().Sized(60, 60, 12, "6.4 Thermal Information")
	thermal := []float64{60, 330, 400, 480}
	s.Row(80, thermal, "THERMAL METRIC", "DBV", "DYD", "UNIT")
	s.Row(95, thermal, "Junction-to-ambient thermal resistance", "231.1", "92.5", "°C/W")
	s.Sized(60, 140, 12, "6.5 Electrical Characteristics")
	s.Row(160, limits, "", "PARAMETER", "MIN", "TYP", "MAX", "UNIT")
	s.Row(175, limits, "VDO", "Dropout voltage, 3.3V ≤ VOUT < 5.0V", "", "150", "215", "mV")
	s.Row(190, limits, "VDO", "Dropout voltage, 1.8V ≤ VOUT < 3.3V", "", "190", "310", "mV")
	s.Row(205, limits, "VHI", "EN pin logic high", "1.0", "", "", "V")
	s.Row(220, limits, "VLO", "EN pin logic low", "", "", "0.3", "V")

	s.Page().Sized(60, 60, 12, "8 Application")
	s.Put(60, 80, "A 1-µF or larger capacitor from IN to GND is recommended.")
	s.Put(60, 95, "Connect a 2.2-µF ceramic capacitor from OUT to GND for stability.")
	s.Sized(60, 130, 12, "9 Device Nomenclature")
	s.Put(60, 150, "xx is the nominal output voltage: 33 = 3.3V; 18 = 1.8V.")

	s.Page().Sized(60, 60, 12, "PACKAGE OUTLINE DBV0005A")
	s.Put(200, 100, "3.0").Put(200, 112, "2.6") // over the leads
	s.Put(300, 140, "3.05").Put(300, 152, "2.75")
	s.Put(120, 180, "1.75").Put(120, 192, "1.45")
	s.Put(420, 220, "0.5").Put(420, 232, "0.3")
	s.Put(420, 260, "0.6").Put(420, 272, "0.35")
	s.Put(120, 300, "2X 0.95").Up(80, 300, "1.9")
	s.Put(120, 400, "5X (1.1)").Put(120, 420, "5X (0.6)").Put(120, 440, "(2.6)")
	s.Put(60, 600, "NOTES: 1. All linear dimensions are in millimeters.")
	return s.Bytes()
})

const nl755 = `{
  "mpn": "NL75533PDBVR", "manufacturer": "NoSuch", "kind": "ldo", "description": "3.3 V regulator", "datasheet": "nl755.pdf",
  "package": {
    "name": "DBV0005A", "standard": "SOT-23-5",
    "units": {"page": 6, "quote": "All linear dimensions are in millimeters"},
    "dims": {
      "H": {"min": 2.6, "max": 3.0, "cite": {"page": 6, "quote": "3.0 2.6"}},
      "D": {"min": 2.75, "max": 3.05, "cite": {"page": 6, "quote": "3.05 2.75"}},
      "E": {"min": 1.45, "max": 1.75, "cite": {"page": 6, "quote": "1.75 1.45"}},
      "b": {"min": 0.3, "max": 0.5, "cite": {"page": 6, "quote": "0.5 0.3"}},
      "L": {"min": 0.35, "max": 0.6, "cite": {"page": 6, "quote": "0.6 0.35"}},
      "e": {"nom": 0.95, "cite": {"page": 6, "quote": "2X 0.95"}},
      "span": {"nom": 1.9, "cite": {"page": 6, "quote": "1.9"}},
      "PL": {"nom": 1.1, "cite": {"page": 6, "quote": "5X (1.1)"}},
      "PW": {"nom": 0.6, "cite": {"page": 6, "quote": "5X (0.6)"}},
      "C": {"nom": 2.6, "cite": {"page": 6, "quote": "(2.6)"}}
    },
    "checks": ["span = 2*e"],
    "rows": {"left": ["1", "2", "3"], "right": ["4", null, "5"], "pitch": "e"},
    "ipc": {"lead": "gullwing", "span_x": "H", "foot": "L", "width": "b"},
    "land": {"cx": "C", "len": "PL", "wid": "PW"},
    "body": ["E", "D"]
  },
  "pin_source": {"pages": [2], "mode": "table", "column": "DBV"},
  "pins": [
    {"n": "1", "name": "IN", "type": "power_in"}, {"n": "2", "name": "GND", "type": "ground"},
    {"n": "3", "name": "EN", "type": "input"}, {"n": "4", "name": "NC", "type": "nc"}, {"n": "5", "name": "OUT", "type": "power_out"}
  ],
  "facts": {
    "IN.v_min": {"value": 1.45, "unit": "V", "cite": {"page": 3, "quote": "VIN Input voltage 1.45 5.5 V"}},
    "IN.v_max": {"value": 5.5, "unit": "V", "cite": {"page": 3, "quote": "VIN Input voltage 1.45 5.5 V"}},
    "IN.v_abs_max": {"value": 6.5, "unit": "V", "cite": {"page": 3, "quote": "VIN Supply voltage –0.3 6.5 V"}},
    "OUT.v_out_nom": {"value": 3.3, "unit": "V", "cite": {"page": 5, "quote": "33 = 3.3V", "code": "33"}},
    "OUT.i_out_max": {"value": 500, "unit": "mA", "cite": {"page": 3, "quote": "IOUT Output current 0 500 mA"}},
    "EN.vih_min": {"value": 1.0, "unit": "V", "cite": {"page": 4, "quote": "EN pin logic high 1.0 V"}},
    "EN.vil_max": {"value": 0.3, "unit": "V", "cite": {"page": 4, "quote": "EN pin logic low 0.3 V"}},
    "part.v_dropout_max": {"value": 215, "unit": "mV", "cite": {"page": 4, "quote": "3.3V ≤ VOUT < 5.0V 150 215 mV"}},
    "part.theta_ja": {"value": 231.1, "unit": "°C/W", "cite": {"page": 4, "quote": "Junction-to-ambient thermal resistance 231.1 92.5 °C/W", "column": "DBV"}},
    "part.t_j_max": {"value": 125, "unit": "°C", "cite": {"page": 3, "quote": "TJ Junction temperature -40 125 °C"}}
  },
  "requires": [
    {"what": "capacitor", "pin": "IN", "to": "GND", "min": "1uF", "cite": {"page": 5, "quote": "A 1-uF or larger capacitor from IN to GND"}},
    {"what": "capacitor", "pin": "OUT", "to": "GND", "min": "2.2uF", "cite": {"page": 5, "quote": "2.2-µF ceramic capacitor from OUT to GND"}}
  ]
}`

// Record is the true record of the regulator, proven by Datasheet. swaps are pairs of
// texts as for Example.
func Record(tb testing.TB, swaps ...string) string {
	tb.Helper()
	text := nl755
	for i := 0; i < len(swaps); i += 2 {
		if !strings.Contains(text, swaps[i]) {
			tb.Fatalf("the record has no %q to replace", swaps[i])
		}
		text = strings.Replace(text, swaps[i], swaps[i+1], 1)
	}
	return text
}
