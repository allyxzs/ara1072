package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1072 — Road Atlas (demo, 2026-12-17)",
		"pt": "ARA 1072 — Atlas de Estradas (demo, 2026-12-17)",
		"es": "ARA 1072 — Atlas de Carreteras (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Segments {
		fmt.Printf("- %-8s %-12s %s km %5.0f-%-5.0f %-22s %-8s %-8s %5.0f km\n",
			r.Highway, r.Region, r.State, r.KmStart, r.KmEnd, r.Place, r.PlaceType, r.Pavement, r.LengthKm)
	}
	for _, g := range s.Gaps {
		fmt.Printf("  gap %s km %.0f-%.0f (%.0f km uncovered)\n", g.Highway, g.FromKm, g.ToKm, g.LengthKm)
	}
	fmt.Printf("%.0f km covered of %.0f km span (%.1f%%) · %d segments · %d highways · %d regions · %d states · longest %s %.0f km\n",
		s.CoveredKm, s.SpanKm, s.CoveragePct, s.Count, s.Highways, s.Regions, s.States, s.LongestPlace, s.LongestKm)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1072 1.0.0")
	case "demo":
		s, err := Analyze(DemoSegments())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "atlas", "mapa":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1072 atlas exemplo/trechos.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req atlasRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Segments)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoSegments())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | atlas <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
