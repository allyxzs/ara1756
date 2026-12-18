// Figure skating notebook core: element selection by level, focus and ice
// quality, base-value estimate and left/right edge balance. Stdlib only.
package main

import (
	"fmt"
	"math"
	"sort"
)

type Input struct {
	Level      int    `json:"level"`
	Minutes    int    `json:"minutes"`
	Focus      string `json:"focus"`
	IceQuality int    `json:"ice_quality"`
}

type KV struct{ K, V string }

type Report struct {
	Metrics    []KV
	Rows       []KV
	HeroValues []int
	HeroLabels []string
	Notes      []string
}

type element struct {
	Key, Cat string
	MinLevel int
	Base     float64
	Mins     int
	Edge     string // L, R or B
}

var catalog = []element{
	{"el_edge_drills", "steps", 1, 0.0, 3, "B"},
	{"el_waltz_jump", "jumps", 1, 0.4, 3, "L"},
	{"el_salchow", "jumps", 2, 1.1, 4, "L"},
	{"el_toe_loop", "jumps", 2, 1.3, 4, "R"},
	{"el_loop_jump", "jumps", 3, 1.7, 4, "R"},
	{"el_flip", "jumps", 3, 1.8, 4, "L"},
	{"el_lutz", "jumps", 4, 2.1, 5, "L"},
	{"el_axel", "jumps", 5, 3.3, 6, "L"},
	{"el_upright_spin", "spins", 1, 0.9, 3, "L"},
	{"el_sit_spin", "spins", 2, 1.5, 4, "L"},
	{"el_camel_spin", "spins", 3, 1.9, 4, "R"},
	{"el_layback_spin", "spins", 4, 2.2, 4, "R"},
	{"el_crossover_seq", "steps", 1, 0.6, 3, "B"},
	{"el_mohawk_turns", "steps", 2, 0.8, 3, "B"},
	{"el_choctaw_turns", "steps", 3, 1.1, 4, "B"},
	{"el_step_sequence", "steps", 4, 2.4, 6, "B"},
	{"el_choreo_sequence", "steps", 3, 1.6, 5, "B"},
	{"el_spiral_seq", "steps", 2, 0.7, 2, "R"},
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func DemoInput() Input { return Input{Level: 3, Minutes: 36, Focus: "program", IceQuality: 8} }
func ExtremeInput() Input {
	return Input{Level: 99, Minutes: 999, Focus: "nope", IceQuality: -5}
}

func Analyze(in Input) Report {
	level := clamp(in.Level, 1, 5)
	minutes := clamp(in.Minutes, 10, 90)
	ice := clamp(in.IceQuality, 1, 10)
	focus := in.Focus
	if focus != "jumps" && focus != "spins" && focus != "steps" && focus != "program" {
		focus = "program"
	}
	byKey := map[string]element{}
	for _, e := range catalog {
		byKey[e.Key] = e
	}
	type scored struct {
		e     element
		score float64
	}
	var cands []scored
	for _, e := range catalog {
		if e.Key == "el_edge_drills" || e.Key == "el_spiral_seq" || e.MinLevel > level {
			continue
		}
		score := e.Base*6 - math.Abs(float64(level-e.MinLevel))*4
		if focus == e.Cat {
			score += 40
		}
		if focus == "program" {
			score += 12
		}
		if ice < 5 && e.Cat == "jumps" {
			score -= 18 // rough ice: favour edges and spins over jump volume
		}
		cands = append(cands, scored{e, score})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].e.Key < cands[j].e.Key
	})
	budget := minutes - 5 // edge-drill warm-up (3) + spiral cool-down (2)
	catCount := map[string]int{}
	var picked []element
	// A program always touches jumps, spins and steps first.
	if focus == "program" {
		for _, cat := range []string{"jumps", "spins", "steps"} {
			for _, c := range cands {
				if c.e.Cat == cat && c.e.Mins <= budget {
					picked = append(picked, c.e)
					budget -= c.e.Mins
					catCount[cat]++
					break
				}
			}
		}
	}
	used := map[string]bool{}
	for _, e := range picked {
		used[e.Key] = true
	}
	for _, c := range cands {
		if used[c.e.Key] || c.e.Mins > budget || catCount[c.e.Cat] >= 4 {
			continue
		}
		picked = append(picked, c.e)
		budget -= c.e.Mins
		catCount[c.e.Cat]++
	}
	seq := append([]element{byKey["el_edge_drills"]}, picked...)
	seq = append(seq, byKey["el_spiral_seq"])
	base, usedMins := 0.0, 0
	left, right := 0.0, 0.0
	rows := []KV{}
	hero := []int{}
	labels := []string{}
	for _, e := range seq {
		base += e.Base
		usedMins += e.Mins
		switch e.Edge {
		case "L":
			left++
		case "R":
			right++
		default:
			left += 0.5
			right += 0.5
		}
		rows = append(rows, KV{e.Key, fmt.Sprintf("%.1f · %d min", e.Base, e.Mins)})
		hero = append(hero, int(e.Base*10)+2)
		labels = append(labels, e.Key)
	}
	balance := 100.0
	if left+right > 0 {
		balance = 100 - math.Abs(left-right)/(left+right)*100
	}
	notes := []string{"note_warmup", "note_fall"}
	if ice < 5 {
		notes = append(notes, "note_ice")
	}
	if focus == "jumps" {
		notes = append(notes, "note_jumps")
	}
	if focus == "program" {
		notes = append(notes, "note_program")
	}
	return Report{
		Metrics: []KV{
			{"elements", fmt.Sprintf("%d", len(seq))},
			{"base_value", fmt.Sprintf("%.1f", base)},
			{"minutes_used", fmt.Sprintf("%d", usedMins)},
			{"edge_balance", fmt.Sprintf("%.0f%%", balance)},
		},
		Rows: rows, HeroValues: hero, HeroLabels: labels, Notes: notes,
	}
}
