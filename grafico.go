package main

import (
	"fmt"
	"math"
	"strings"
)

// Deterministic chart of the demo plan (ice rink tracings).
func GraficoSVG() string {
	r := Analyze(DemoInput())
	accent, bg, txt, muted := "#fb923c", "#160d07", "#fff7ed", "#dcb894"
	vals := r.HeroValues
	mx := 1
	for _, v := range vals {
		if v > mx {
			mx = v
		}
	}
	parts := []string{}
	for _, m := range r.Metrics {
		parts = append(parts, m.K+" "+m.V)
	}
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420"><rect width="760" height="420" rx="24" fill="%s"/><text x="36" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="%s">ARA 1756 — Figure Skating Notebook</text>`, bg, txt)
	s += fmt.Sprintf(`<text x="36" y="90" font-family="sans-serif" font-size="16" fill="%s">%s</text>`, muted, strings.Join(parts, " · "))
	_ = math.Sin

	s += fmt.Sprintf(`<rect x="60" y="130" width="640" height="210" rx="105" fill="none" stroke="%s" stroke-width="3" opacity="0.7"/>`, accent)
	s += fmt.Sprintf(`<ellipse cx="380" cy="235" rx="150" ry="62" fill="none" stroke="%s" stroke-width="2" stroke-dasharray="6 8" opacity="0.6"/>`, accent)
	for i, v := range vals {
		x := 90 + float64(i)*580/float64(max(1, len(vals)-1))
		y := 235 - 78*math.Sin(float64(i)*1.15)*(0.4+0.6*float64(v)/float64(mx))
		s += fmt.Sprintf(`<circle cx="%.0f" cy="%.0f" r="%.0f" fill="%s" stroke="%s" stroke-width="2"/>`, x, y, 5+10*float64(v)/float64(mx), txt, accent)
	}

	s += fmt.Sprintf(`<text x="36" y="392" font-family="sans-serif" font-size="15" fill="%s">dot size = base value · warm-up edges first, spiral last</text></svg>`, muted) + "\n"
	return s
}
