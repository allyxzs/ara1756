# ARA 1756 — Cuaderno de Patinaje Artístico

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1756 logo">

> Elementos, filos y equilibrio del programa en una pista de hielo.

## Qué hace

Planifica una sesión de patinaje artístico por nivel (1–5), minutos, enfoque (saltos, giros, pasos o programa completo) y calidad del hielo. Un catálogo interno de 18 elementos trae valores base aproximados, niveles mínimos y carga de filo izquierdo/derecho; el plan siempre abre con ejercicios de filo, cierra con espiral, limita cada categoría, reduce saltos con hielo áspero e informa elementos, valor base estimado, minutos usados y equilibrio de filos. El héroe dibuja la sesión como trazos en la pista.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (sin conexión, determinista)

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

## Cómo ejecutarlo

```console
./bin/ara1756 serve        # http://127.0.0.1:17560
./bin/ara1756 plan exemplo/skating.json
./bin/ara1756 grafico assets/grafico.svg
make check
```

Solo local: el servidor escucha en `127.0.0.1:17560`. Sin red, sin telemetría, sin dependencias — solo la biblioteca estándar de Go. La interfaz web es trilingüe completa (selector EN/PT/ES, preferencia guardada en el navegador, inglés por defecto).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1756","porta":17560}` · `GET /api/demo` · `POST /api/plan` con el JSON de ejemplo.

## Pruebas

`make check` ejecuta la suite de pruebas (incluida la cobertura trilingüe de UI/README), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el comando principal con el ejemplo incluido.

## Privacidad

Todo corre en tu máquina. Tus datos nunca salen de `127.0.0.1`; la única preferencia guardada es el idioma de la interfaz en localStorage.

## Límites honestos

Los valores base son estimaciones didácticas redondeadas, no la escala oficial de la ISU, y ningún salto se aprende en un cuaderno: trabaja con un entrenador cualificado, revisa tu equipo y trata caídas, hielo y otros patinadores como riesgos reales. Es ayuda de planificación, no consejo médico ni de entrenador.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
