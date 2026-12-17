package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders covered km by region plus the gap list, deterministic.
func ChartSVG(segs []Segment) string {
	sum, err := Analyze(segs)
	if err != nil {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 120"><rect width="880" height="120" fill="#050b16"/></svg>` + "\n"
	}
	maxKm := 1.0
	for _, g := range sum.ByRegion {
		if g.Km > maxKm {
			maxKm = g.Km
		}
	}
	colors := []string{"#4da3ff", "#38bdf8", "#818cf8", "#2dd4bf", "#facc15"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Covered km by region">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#050b16"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#eaf3ff">ARA 1072 — Covered km by region</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="40" y="76" font-family="monospace" font-size="15" fill="#8fb8dd">%.0f km covered of %.0f km span · %.1f%% coverage · %d gap(s)</text>`+"\n",
		sum.CoveredKm, sum.SpanKm, sum.CoveragePct, len(sum.Gaps)))
	for i, g := range sum.ByRegion {
		y := 104 + i*58
		w := g.Km / maxKm * 500
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#cfe4ff">%s</text>`, y+22, g.Name))
		b.WriteString(fmt.Sprintf(`<rect x="230" y="%d" width="%.1f" height="32" rx="9" fill="%s"/>`, y, w, colors[i%len(colors)]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%.0f km · %d seg</text>`+"\n", 242+w, y+22, g.Km, g.Segments))
	}
	gy := 104 + len(sum.ByRegion)*58 + 18
	for _, gap := range sum.Gaps {
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#fbbf24">gap %s km %.0f–%.0f (%.0f km uncovered)</text>`+"\n",
			gy, gap.Highway, gap.FromKm, gap.ToKm, gap.LengthKm))
		gy += 26
	}
	b.WriteString("</svg>\n")
	return b.String()
}
