package main

import "testing"

func TestDemoDeterministic(t *testing.T) {
	a, b := Analyze(DemoInput()), Analyze(DemoInput())
	if len(a.Rows) == 0 || len(a.Rows) != len(b.Rows) || a.Metrics[0].V != b.Metrics[0].V {
		t.Fatalf("demo not deterministic: %+v vs %+v", a.Metrics, b.Metrics)
	}
	if len(a.Metrics) != 4 || len(a.Notes) == 0 || len(a.HeroValues) != len(a.Rows) {
		t.Fatalf("shape metrics=%d notes=%d hero=%d rows=%d", len(a.Metrics), len(a.Notes), len(a.HeroValues), len(a.Rows))
	}
}

func TestClamps(t *testing.T) {
	r := Analyze(ExtremeInput())
	if len(r.Rows) == 0 {
		t.Fatal("extreme input produced no rows")
	}
	for _, v := range r.HeroValues {
		if v < 0 {
			t.Fatalf("negative hero value %d", v)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}

func TestProgramCoversCategories(t *testing.T) {
	r := Analyze(DemoInput())
	if r.Rows[0].K != "el_edge_drills" || r.Rows[len(r.Rows)-1].K != "el_spiral_seq" {
		t.Fatalf("warmup/cooldown missing: %s ... %s", r.Rows[0].K, r.Rows[len(r.Rows)-1].K)
	}
	rough := Analyze(Input{Level: 5, Minutes: 60, Focus: "jumps", IceQuality: 2})
	found := false
	for _, n := range rough.Notes {
		if n == "note_ice" {
			found = true
		}
	}
	if !found {
		t.Fatal("rough ice note missing")
	}
}
