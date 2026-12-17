package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Segment is one user-supplied road stretch with a named place on it.
// PlaceType: fuel|toll|city|lookout|rest|junction.
// Pavement: paved|concrete|gravel|dirt.
type Segment struct {
	Highway   string  `json:"highway"`
	Region    string  `json:"region"`
	State     string  `json:"state"`
	KmStart   float64 `json:"km_start"`
	KmEnd     float64 `json:"km_end"`
	Place     string  `json:"place"`
	PlaceType string  `json:"place_type"`
	Pavement  string  `json:"pavement"`
}

func (s Segment) LengthKm() float64 { return round2(s.KmEnd - s.KmStart) }

type SegmentReport struct {
	Segment
	LengthKm float64 `json:"length_km"`
}

type GroupStat struct {
	Name     string  `json:"name"`
	Segments int     `json:"segments"`
	Km       float64 `json:"km"`
}

type Gap struct {
	Highway  string  `json:"highway"`
	FromKm   float64 `json:"from_km"`
	ToKm     float64 `json:"to_km"`
	LengthKm float64 `json:"length_km"`
}

type Summary struct {
	Agent        string          `json:"agent"`
	Date         string          `json:"date"`
	Count        int             `json:"count"`
	Highways     int             `json:"highways"`
	Regions      int             `json:"regions"`
	States       int             `json:"states"`
	CoveredKm    float64         `json:"covered_km"`
	SpanKm       float64         `json:"span_km"`
	CoveragePct  float64         `json:"coverage_pct"`
	LongestPlace string          `json:"longest_place"`
	LongestKm    float64         `json:"longest_km"`
	ByRegion     []GroupStat     `json:"by_region"`
	ByState      []GroupStat     `json:"by_state"`
	ByType       []GroupStat     `json:"by_type"`
	ByPavement   []GroupStat     `json:"by_pavement"`
	Gaps         []Gap           `json:"gaps"`
	Segments     []SegmentReport `json:"segments"`
}

var placeTypes = map[string]bool{"fuel": true, "toll": true, "city": true, "lookout": true, "rest": true, "junction": true}
var pavements = map[string]bool{"paved": true, "concrete": true, "gravel": true, "dirt": true}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// unionKm returns covered km of intervals (overlaps counted once) and the span.
func unionKm(segs []Segment) (covered, span float64) {
	if len(segs) == 0 {
		return 0, 0
	}
	iv := append([]Segment(nil), segs...)
	sort.Slice(iv, func(i, j int) bool { return iv[i].KmStart < iv[j].KmStart })
	curS, curE := iv[0].KmStart, iv[0].KmEnd
	minS, maxE := curS, curE
	for _, s := range iv[1:] {
		if s.KmStart <= curE {
			if s.KmEnd > curE {
				curE = s.KmEnd
			}
		} else {
			covered += curE - curS
			curS, curE = s.KmStart, s.KmEnd
		}
		if s.KmEnd > maxE {
			maxE = s.KmEnd
		}
	}
	covered += curE - curS
	return round2(covered), round2(maxE - minS)
}

// gapsOf lists uncovered stretches between merged intervals of one highway.
func gapsOf(highway string, segs []Segment) []Gap {
	iv := append([]Segment(nil), segs...)
	sort.Slice(iv, func(i, j int) bool { return iv[i].KmStart < iv[j].KmStart })
	var gaps []Gap
	curE := iv[0].KmEnd
	for _, s := range iv[1:] {
		if s.KmStart > curE {
			gaps = append(gaps, Gap{highway, round2(curE), round2(s.KmStart), round2(s.KmStart - curE)})
		}
		if s.KmEnd > curE {
			curE = s.KmEnd
		}
	}
	return gaps
}

func groupStats(segs []Segment, key func(Segment) string, union bool) []GroupStat {
	groups := map[string][]Segment{}
	for _, s := range segs {
		k := key(s)
		groups[k] = append(groups[k], s)
	}
	out := []GroupStat{}
	for name, gs := range groups {
		var km float64
		if union {
			// union per highway inside the group, then sum
			byHw := map[string][]Segment{}
			for _, s := range gs {
				byHw[s.Highway] = append(byHw[s.Highway], s)
			}
			for _, hs := range byHw {
				c, _ := unionKm(hs)
				km += c
			}
		} else {
			for _, s := range gs {
				km += s.LengthKm()
			}
		}
		out = append(out, GroupStat{name, len(gs), round2(km)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Km != out[j].Km {
			return out[i].Km > out[j].Km
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func Analyze(segs []Segment) (Summary, error) {
	if len(segs) == 0 {
		return Summary{}, fmt.Errorf("no segments")
	}
	for _, s := range segs {
		if strings.TrimSpace(s.Highway) == "" || strings.TrimSpace(s.Region) == "" ||
			strings.TrimSpace(s.State) == "" || strings.TrimSpace(s.Place) == "" {
			return Summary{}, fmt.Errorf("segment missing highway/region/state/place")
		}
		if s.KmStart < 0 || s.KmEnd <= s.KmStart {
			return Summary{}, fmt.Errorf("invalid km range %.1f-%.1f in %s", s.KmStart, s.KmEnd, s.Place)
		}
		if !placeTypes[s.PlaceType] {
			return Summary{}, fmt.Errorf("unknown place_type %q in %s", s.PlaceType, s.Place)
		}
		if !pavements[s.Pavement] {
			return Summary{}, fmt.Errorf("unknown pavement %q in %s", s.Pavement, s.Place)
		}
	}
	sorted := append([]Segment(nil), segs...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.Region != b.Region {
			return a.Region < b.Region
		}
		if a.State != b.State {
			return a.State < b.State
		}
		if a.Highway != b.Highway {
			return a.Highway < b.Highway
		}
		return a.KmStart < b.KmStart
	})
	sum := Summary{Agent: "ara1072", Date: "2026-12-17", Count: len(segs), Gaps: []Gap{}}
	hw, rg, st := map[string]bool{}, map[string]bool{}, map[string]bool{}
	byHw := map[string][]Segment{}
	for _, s := range sorted {
		hw[s.Highway], rg[s.Region], st[s.State] = true, true, true
		byHw[s.Highway] = append(byHw[s.Highway], s)
		sum.Segments = append(sum.Segments, SegmentReport{s, s.LengthKm()})
		if s.LengthKm() > sum.LongestKm {
			sum.LongestKm, sum.LongestPlace = s.LengthKm(), s.Place
		}
	}
	sum.Highways, sum.Regions, sum.States = len(hw), len(rg), len(st)
	hwNames := make([]string, 0, len(byHw))
	for h := range byHw {
		hwNames = append(hwNames, h)
	}
	sort.Strings(hwNames)
	for _, h := range hwNames {
		c, sp := unionKm(byHw[h])
		sum.CoveredKm += c
		sum.SpanKm += sp
		sum.Gaps = append(sum.Gaps, gapsOf(h, byHw[h])...)
	}
	sum.CoveredKm, sum.SpanKm = round2(sum.CoveredKm), round2(sum.SpanKm)
	if sum.SpanKm > 0 {
		sum.CoveragePct = round2(sum.CoveredKm / sum.SpanKm * 100)
	}
	sum.ByRegion = groupStats(segs, func(s Segment) string { return s.Region }, true)
	sum.ByState = groupStats(segs, func(s Segment) string { return s.State }, true)
	sum.ByType = groupStats(segs, func(s Segment) string { return s.PlaceType }, false)
	sum.ByPavement = groupStats(segs, func(s Segment) string { return s.Pavement }, false)
	return sum, nil
}

// DemoSegments: fictional, fixed data (reference date 2026-12-17).
func DemoSegments() []Segment {
	return []Segment{
		{"ROD-101", "Southeast", "SP", 0, 84, "Porto Azul", "city", "paved"},
		{"ROD-101", "Southeast", "SP", 84, 160, "Serra Alta", "lookout", "paved"},
		{"ROD-101", "Southeast", "RJ", 210, 318, "Baía Clara", "fuel", "concrete"},
		{"ROD-101", "Southeast", "RJ", 318, 402, "Vale do Farol", "toll", "concrete"},
		{"ROD-116", "South", "PR", 0, 96, "Campo Verde", "city", "paved"},
		{"ROD-116", "South", "PR", 96, 188, "Mirante do Pinheiro", "lookout", "gravel"},
		{"ROD-116", "South", "SC", 188, 260, "Rio Manso", "rest", "paved"},
		{"ROD-040", "Central-West", "GO", 12, 110, "Planalto Novo", "fuel", "paved"},
		{"ROD-040", "Southeast", "MG", 110, 196, "Ouro Velho", "city", "concrete"},
		{"ROD-040", "Southeast", "MG", 196, 244, "Pedra Lisa", "junction", "gravel"},
		{"ROD-230", "Northeast", "BA", 0, 72, "Costa Serena", "city", "paved"},
		{"ROD-230", "Northeast", "BA", 72, 130, "Duna Branca", "lookout", "dirt"},
	}
}
