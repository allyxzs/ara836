# ARA 836 — Ícones & Pictogramas

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> *Um conjunto só, um traço só: ícones que combinam entre si.*

Conjuntos consistentes de ícones SVG gerados na sua máquina: 16
pictogramas desenhados à mão em grade 24×24 (casa, sol, lua, estrela,
coração, folha, chave, sino, câmera, livro, avião, relógio, tesoura,
pin, música e cadeado), todos com o mesmo traço, o mesmo respiro
(padding) e a mesma moldura — círculo, quadrado ou cantos. Exporta
sprite com `<symbol>` para usar com `<use>`, folha de prova em
compartimentos e relatório de consistência. Local e privado, sem
nuvem. Go, só biblioteca padrão.

## O que ele faz

- **Consistência de verdade**: traço uniforme compensado na escala do
  padding (o traço final é idêntico em qualquer respiro), grade única
  24×24, cantos arredondados em tudo.
- **Sprite SVG** pronto para colar: `<use href="#icone-casa">`.
- **Folha de prova** (grade) com todos os ícones em compartimentos,
  como uma bandeja de tipos móveis de gráfica antiga.
- **Relatório de consistência** com avisos práticos (padding apertado,
  traço grosso demais para 16px).
- **Validação**: ícone desconhecido/repetido, traço e padding fora da
  faixa e forma inválida geram erro claro.

## Demonstração

`./bin/ara836 demo` (saída real, determinística e offline):

```text
Conjunto: Kit da Padaria (8 ícones)
Traço 1.8 · forma circulo · padding 2 · cor #7c3f16
Ícones: casa, sol, coracao, folha, sino, camera, livro, relogio
Consistência:
  - grade única 24×24 em 8 ícones
  - traço uniforme 1.8 (compensado na escala do padding 2)
  - moldura "circulo" igual em todos
  - cantos arredondados (linecap/linejoin round) em todos os traços
Sprite da demo: 3011 bytes · grade: 5021 bytes
```

![print da interface](assets/print.png)

![gráfico de primitivas](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências para baixar.

```sh
./bin/ara836 demo                                       # demonstração
./bin/ara836 sprite exemplo/conjunto-demo.json sprite.svg
./bin/ara836 grade  exemplo/conjunto-demo.json grade.svg
./bin/ara836 grafico assets/grafico.svg
./bin/ara836 serve                                      # http://127.0.0.1:8360
make check                                              # testes + conferências
```

Na página, o conjunto mora numa bandeja de tipos móveis de madeira:
mude forma, traço e padding e a bandeja é recomposta na hora, com o
sprite pronto para copiar embaixo.

Formato do JSON: veja `exemplo/conjunto-demo.json` — `nome`, `traco`
(1–3), `forma` (circulo/quadrado/canto/nenhuma), `padding` (0–6),
`cor` e `icones`.

## API local

Servidor só em `127.0.0.1:8360`:

| Rota | O que devolve |
|---|---|
| `GET /` | página da bandeja de tipos |
| `GET /api/health` | `{"ok":true,"agente":"ara836","porta":8360}` |
| `GET /api/demo` | resumo JSON do Kit da Padaria |
| `POST /api/sprite` | corpo = JSON do conjunto; devolve o sprite SVG |
| `POST /api/grade` | corpo = JSON do conjunto; devolve a folha de prova |

## Testes

```sh
go test ./... -count=1   # 4 testes
```

Cobrem validação do conjunto, sprite/grade/consistência, determinismo
e as rotas do servidor (health, demo, POST, página, 404).

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1`, não há
rede externa, CDN nem telemetria.

## Licença

MIT © 2026 allyxzs. Veja `LICENSE`.
