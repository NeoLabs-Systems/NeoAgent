package fab_test

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"io"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/fab"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/ink"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
)

func TestFiles(t *testing.T) {
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Small)
	l := pcbtest.Laid(d)
	files := fab.Files(d, l, ink.Draw(d, l))
	wanted := []string{
		"climate-breakout-B_Cu.gbr", "climate-breakout-B_Mask.gbr", "climate-breakout-B_Silkscreen.gbr", "climate-breakout-Edge_Cuts.gbr",
		"climate-breakout-F_Cu.gbr", "climate-breakout-F_Mask.gbr", "climate-breakout-F_Paste.gbr", "climate-breakout-F_Silkscreen.gbr",
		"climate-breakout-NPTH.drl", "climate-breakout-PTH.drl",
	}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, wanted) {
		t.Errorf("the files are %v", got)
	}
	for name, part := range map[string]string{
		"climate-breakout-F_Cu.gbr":   "%TO.N,LED_A*%",
		"climate-breakout-F_Mask.gbr": "%TF.FilePolarity,Negative*%",
		"climate-breakout-NPTH.drl":   "G85",
		"climate-breakout-PTH.drl":    "C1.000",
	} {
		if !strings.Contains(string(files[name]), part) {
			t.Errorf("%s has no %q", name, part)
		}
	}

	first, err := fab.Zip(files)
	if err != nil {
		t.Fatal(err)
	}
	again, err := fab.Zip(fab.Files(d, l, ink.Draw(d, l)))
	if err != nil || !bytes.Equal(first, again) {
		t.Errorf("the same board gives another archive, error %v", err)
	}
	archive, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range archive.File {
		in, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := io.ReadAll(in); err != nil || !bytes.Equal(got, files[f.Name]) {
			t.Errorf("%s comes out different, error %v", f.Name, err)
		}
	}
	if len(archive.File) != len(wanted) {
		t.Errorf("the archive has %d files", len(archive.File))
	}
}

func read(t *testing.T, table []byte) [][]string {
	t.Helper()
	rows, err := csv.NewReader(bytes.NewReader(table)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestBOM(t *testing.T) {
	t.Parallel()
	rows := read(t, fab.BOM(pcbtest.Example(t, pcbtest.Large, `res("R8", "10k"`, `res("R8", "0.01M"`)))
	find := func(ref string) []string {
		for _, row := range rows {
			if slices.Contains(strings.Split(row[1], ","), ref) {
				return row
			}
		}
		t.Fatalf("%s is not in the list", ref)
		return nil
	}
	if got := find("R8"); got[0] != "10kOhm 1%" || got[1] != "R3,R4,R5,R8" || got[2] != "0603" || got[3] != "4" {
		t.Errorf("the 10k resistors are %q", got)
	}
	if got := find("C1"); got[0] != "4.7uF 25V X7R or X5R" || got[2] != "0805" {
		t.Errorf("C1 is %q", got)
	}
	if got := find("U3"); got[4] == "" || got[5] != got[0] {
		t.Errorf("U3 is %q", got)
	}
	if got := find("J2"); got[0] != "pin header 1x6, 2.54 mm" {
		t.Errorf("J2 is %q", got)
	}
}

func TestPlacement(t *testing.T) {
	t.Parallel()
	d := pcbtest.Example(t, pcbtest.Small)
	var refs []string
	for _, row := range read(t, fab.Placement(d, pcbtest.Laid(d)))[1:] {
		refs = append(refs, row[0])
		if !strings.HasSuffix(row[1], "mm") || row[3] != "Top" {
			t.Errorf("a row is %q", row)
		}
	}
	// Headers are soldered by hand and a slot is no part.
	if got := strings.Join(refs, " "); got != "U1 C1 C2 U2 C3 R1 R2 R3 D1" {
		t.Errorf("placed are %s", got)
	}
}
