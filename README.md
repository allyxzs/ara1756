# ARA 1756 — Figure Skating Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1756 logo">

> Elements, edges and program balance on one sheet of ice.

## What it does

Plans a figure-skating session by level (1–5), minutes, focus (jumps, spins, steps or full program) and ice quality. A built-in catalog of 18 elements carries approximate base values, minimum levels and left/right edge load; the planner always opens with edge drills, closes with a spiral, caps each category, cuts jump volume on rough ice, and reports element count, estimated base value, minutes used and edge balance. The hero draws the session as tracings on a rink.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, deterministic)

```console
$ ./bin/ara1756 demo
ARA 1756 Figure Skating Notebook | elements=9 | base_value=11.6 | minutes_used=34 | edge_balance=78%
 1. el_edge_drills               0.0 · 3 min
 2. el_flip                      1.8 · 4 min
 3. el_camel_spin                1.9 · 4 min
 4. el_choreo_sequence           1.6 · 5 min
 5. el_loop_jump                 1.7 · 4 min
 6. el_choctaw_turns             1.1 · 4 min
 7. el_sit_spin                  1.5 · 4 min
 8. el_toe_loop                  1.3 · 4 min
 9. el_spiral_seq                0.7 · 2 min
note: note_warmup
note: note_fall
note: note_program
```

## Run it

```console
./bin/ara1756 serve        # http://127.0.0.1:17560
./bin/ara1756 plan exemplo/skating.json
./bin/ara1756 grafico assets/grafico.svg
make check
```

Local only: the server binds to `127.0.0.1:17560`. No network calls, no telemetry, no dependencies — Go standard library only. The web UI is fully trilingual (EN/PT/ES selector, preference saved in your browser, English by default).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1756","porta":17560}` · `GET /api/demo` · `POST /api/plan` with the example JSON.

## Tests

`make check` runs the test suite (including trilingual UI/README coverage), regenerates the chart and diffs it byte-for-byte, and runs the demo plus the main command on the bundled example.

## Privacy

Everything runs on your machine. Your data never leaves `127.0.0.1`; the only stored preference is the UI language in localStorage.

## Honest limits

Base values are rounded teaching estimates, not official ISU scale-of-values figures, and no jump is learned from a notebook: work with a qualified coach, check your equipment, and treat falls, ice conditions and other skaters as real risks. This is a planning aid, not medical or coaching advice.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
