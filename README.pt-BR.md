# ARA 1756 — Caderno de Patinação Artística

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1756 logo">

> Elementos, fios e equilíbrio do programa numa folha de gelo.

## O que faz

Planeja uma sessão de patinação artística por nível (1–5), minutos, foco (saltos, giros, passos ou programa completo) e qualidade do gelo. Um catálogo interno de 18 elementos traz valores base aproximados, níveis mínimos e carga de fio esquerdo/direito; o plano sempre abre com exercícios de fio, fecha com espiral, limita cada categoria, corta volume de saltos em gelo áspero e reporta elementos, valor base estimado, minutos usados e equilíbrio de fios. O herói desenha a sessão como traços numa pista.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, determinística)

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

## Como rodar

```console
./bin/ara1756 serve        # http://127.0.0.1:17560
./bin/ara1756 plan exemplo/skating.json
./bin/ara1756 grafico assets/grafico.svg
make check
```

Só local: o servidor escuta em `127.0.0.1:17560`. Sem rede, sem telemetria, sem dependências — só a biblioteca padrão de Go. A interface web é trilíngue completa (seletor EN/PT/ES, preferência salva no navegador, inglês padrão).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1756","porta":17560}` · `GET /api/demo` · `POST /api/plan` com o JSON de exemplo.

## Testes

`make check` roda a suíte de testes (incluindo cobertura trilíngue de UI/READMEs), regenera o gráfico e confere byte a byte, e roda a demo e o comando principal no exemplo incluído.

## Privacidade

Tudo roda na sua máquina. Seus dados nunca saem de `127.0.0.1`; a única preferência guardada é o idioma da interface no localStorage.

## Limites honestos

Os valores base são estimativas didáticas arredondadas, não a escala oficial da ISU, e nenhum salto se aprende num caderno: trabalhe com treinador qualificado, confira o equipamento e trate quedas, gelo e outros patinadores como riscos reais. É ajuda de planejamento, não orientação médica nem de treinador.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
