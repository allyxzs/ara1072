package main

import (
	"os"
	"strings"
	"testing"
)

func TestAnalyzeDemo(t *testing.T) {
	s, err := Analyze(DemoSegments())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 12 || s.Highways != 4 || s.Regions != 4 || s.States != 7 {
		t.Fatalf("counts %+v", s)
	}
	if s.CoveredKm != 974 || s.SpanKm != 1024 || s.CoveragePct != 95.12 {
		t.Fatalf("coverage %v/%v %v%%", s.CoveredKm, s.SpanKm, s.CoveragePct)
	}
	if len(s.Gaps) != 1 || s.Gaps[0].Highway != "ROD-101" || s.Gaps[0].FromKm != 160 || s.Gaps[0].ToKm != 210 || s.Gaps[0].LengthKm != 50 {
		t.Fatalf("gaps %+v", s.Gaps)
	}
	if s.LongestPlace != "Baía Clara" || s.LongestKm != 108 {
		t.Fatalf("longest %s %v", s.LongestPlace, s.LongestKm)
	}
	if s.ByRegion[0].Name != "Southeast" || s.ByRegion[0].Km != 486 {
		t.Fatalf("by_region %+v", s.ByRegion)
	}
	// sorted by region, state, highway, km
	if s.Segments[0].Region != "Central-West" || s.Segments[11].Region != "Southeast" {
		t.Fatalf("order %s..%s", s.Segments[0].Region, s.Segments[11].Region)
	}
}

func TestOverlapUnionAndGaps(t *testing.T) {
	segs := []Segment{
		{"H1", "South", "PR", 0, 100, "A", "city", "paved"},
		{"H1", "South", "PR", 50, 120, "B", "fuel", "paved"}, // overlaps A
		{"H1", "South", "SC", 200, 260, "C", "rest", "dirt"},
	}
	s, err := Analyze(segs)
	if err != nil {
		t.Fatal(err)
	}
	if s.CoveredKm != 180 || s.SpanKm != 260 {
		t.Fatalf("union %v span %v", s.CoveredKm, s.SpanKm)
	}
	if len(s.Gaps) != 1 || s.Gaps[0].FromKm != 120 || s.Gaps[0].LengthKm != 80 {
		t.Fatalf("gaps %+v", s.Gaps)
	}
}

func TestAnalyzeErrors(t *testing.T) {
	bad := [][]Segment{
		nil,
		{{"", "South", "PR", 0, 10, "A", "city", "paved"}},
		{{"H", "South", "PR", 10, 10, "A", "city", "paved"}},
		{{"H", "South", "PR", -1, 10, "A", "city", "paved"}},
		{{"H", "South", "PR", 0, 10, "A", "airport", "paved"}},
		{{"H", "South", "PR", 0, 10, "A", "city", "marble"}},
	}
	for i, b := range bad {
		if _, err := Analyze(b); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoSegments()), ChartSVG(DemoSegments())
	if a != b || !strings.Contains(a, "Southeast") || !strings.Contains(a, "gap ROD-101") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1072-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "map", "maphint", "covered", "coverage", "segments", "highways", "gaps", "longest", "byregion", "filters", "allregions", "alltypes", "search", "showing", "places", "try", "tryhint", "analyze", "limits", "ok", "err", "region", "state", "km", "type", "pavement", "place", "highway", "type_fuel", "type_toll", "type_city", "type_lookout", "type_rest", "type_junction", "pave_paved", "pave_concrete", "pave_gravel", "pave_dirt", "reg_southeast", "reg_south", "reg_northeast", "reg_centralwest", "reg_north", "gaplabel", "uncovered"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "127.0.0.1:10720"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
