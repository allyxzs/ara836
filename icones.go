package main

// Núcleo do ARA 836 — Ícones & Pictogramas.
// Gera conjuntos consistentes de ícones SVG (mesmo traço, mesmo
// padding, mesma grade 24×24) e exporta sprite + folha de grade.
// Só biblioteca padrão, tudo local.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Conjunto struct {
	Nome    string   `json:"nome"`
	Traco   float64  `json:"traco"`   // espessura do traço (1..3)
	Forma   string   `json:"forma"`   // circulo | quadrado | canto
	Padding float64  `json:"padding"` // respiro interno (0..6)
	Cor     string   `json:"cor"`
	Icones  []string `json:"icones"`
}

// Desenhos em grade 24×24, só primitivas de traço (path/circle/rect/line).
var desenhos = map[string]string{
	"casa":     `<path d="M4 11 L12 4 L20 11"/><path d="M6 10 V20 H18 V10"/><path d="M10 20 V14 H14 V20"/>`,
	"sol":      `<circle cx="12" cy="12" r="4"/><path d="M12 3 V5 M12 19 V21 M3 12 H5 M19 12 H21 M5.6 5.6 L7 7 M17 17 L18.4 18.4 M18.4 5.6 L17 7 M7 17 L5.6 18.4"/>`,
	"lua":      `<path d="M20 14.5 A8.5 8.5 0 1 1 9.5 4 A7 7 0 0 0 20 14.5 Z"/>`,
	"estrela":  `<path d="M12 3.5 L14.6 9.2 L20.8 10 L16.2 14.3 L17.6 20.5 L12 17.3 L6.4 20.5 L7.8 14.3 L3.2 10 L9.4 9.2 Z"/>`,
	"coracao":  `<path d="M12 20.5 C5 15.5 3.5 11.5 3.5 8.8 A4.6 4.6 0 0 1 12 6.2 A4.6 4.6 0 0 1 20.5 8.8 C20.5 11.5 19 15.5 12 20.5 Z"/>`,
	"folha":    `<path d="M5 19 C5 10 11 4.5 20 4.5 C20 13.5 14 19 5 19 Z"/><path d="M5 19 C8 14 12 10 17 7"/>`,
	"chave":    `<circle cx="8" cy="15" r="4.5"/><path d="M11.5 11.5 L20 3 M16.5 6.5 L19.5 9.5 M13.5 9.5 L16 12"/>`,
	"sino":     `<path d="M6 16 V11 A6 6 0 0 1 18 11 V16 L20 19 H4 Z"/><path d="M10 21 A2.2 2.2 0 0 0 14 21"/>`,
	"camera":   `<rect x="3" y="7" width="18" height="13" rx="2"/><circle cx="12" cy="13.5" r="3.6"/><path d="M8.5 7 L10 4.5 H14 L15.5 7"/>`,
	"livro":    `<path d="M5 4 H19 V20 H5 Z"/><path d="M5 4 C8 6 11 6 12 4.5 C13 6 16 6 19 4"/><path d="M12 4.5 V20"/>`,
	"aviao":    `<path d="M3 12 L21 4 L14 20 L11 14 Z"/><path d="M11 14 L21 4"/>`,
	"relogio":  `<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5 V12 L15.5 14"/>`,
	"tesoura":  `<circle cx="6" cy="6.5" r="2.8"/><circle cx="6" cy="17.5" r="2.8"/><path d="M8.3 8.3 L20 19 M8.3 15.7 L20 5"/>`,
	"pin":      `<path d="M12 21 C12 21 5 14.5 5 9.5 A7 7 0 0 1 19 9.5 C19 14.5 12 21 12 21 Z"/><circle cx="12" cy="9.5" r="2.6"/>`,
	"musica":   `<path d="M9 18 V5 L20 3 V16"/><circle cx="6.5" cy="18" r="2.8"/><circle cx="17.5" cy="16" r="2.8"/>`,
	"cadeado":  `<rect x="5" y="10.5" width="14" height="9.5" rx="1.5"/><path d="M8.5 10.5 V7.5 A3.5 3.5 0 0 1 15.5 7.5 V10.5"/><circle cx="12" cy="15.2" r="1.4"/>`,
}

func NomesDisponiveis() []string {
	nomes := make([]string, 0, len(desenhos))
	for n := range desenhos {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	return nomes
}

func (c *Conjunto) validar() error {
	if strings.TrimSpace(c.Nome) == "" {
		return fmt.Errorf("campo \"nome\" ausente ou vazio")
	}
	if c.Traco < 1 || c.Traco > 3 {
		return fmt.Errorf("traco deve ficar entre 1 e 3 (veio %v)", c.Traco)
	}
	if c.Padding < 0 || c.Padding > 6 {
		return fmt.Errorf("padding deve ficar entre 0 e 6 (veio %v)", c.Padding)
	}
	switch c.Forma {
	case "circulo", "quadrado", "canto", "nenhuma":
	default:
		return fmt.Errorf("forma desconhecida: %q (circulo, quadrado, canto, nenhuma)", c.Forma)
	}
	if c.Cor == "" {
		c.Cor = "#2b2118"
	}
	if len(c.Icones) == 0 {
		return fmt.Errorf("o conjunto precisa de pelo menos 1 ícone")
	}
	vistos := map[string]bool{}
	for _, nome := range c.Icones {
		if _, ok := desenhos[nome]; !ok {
			return fmt.Errorf("ícone desconhecido: %q (disponíveis: %s)", nome, strings.Join(NomesDisponiveis(), ", "))
		}
		if vistos[nome] {
			return fmt.Errorf("ícone repetido no conjunto: %q", nome)
		}
		vistos[nome] = true
	}
	return nil
}

func AnalisarConjunto(dados []byte) (*Conjunto, error) {
	var c Conjunto
	if err := json.Unmarshal(dados, &c); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if err := c.validar(); err != nil {
		return nil, err
	}
	return &c, nil
}

// moldura desenha a forma de fundo (círculo/quadrado/cantos) da grade.
func (c *Conjunto) moldura() string {
	switch c.Forma {
	case "circulo":
		return `<circle cx="12" cy="12" r="11"/>`
	case "quadrado":
		return `<rect x="1.5" y="1.5" width="21" height="21" rx="4"/>`
	case "canto":
		return `<path d="M3 8 V3 H8 M16 3 H21 V8 M21 16 V21 H16 M8 21 H3 V16"/>`
	default:
		return ""
	}
}

// corpo devolve o desenho escalado pelo padding, com traço uniforme.
func (c *Conjunto) corpo(nome string) string {
	escala := (24 - 2*c.Padding) / 24
	desloc := c.Padding
	traco := c.Traco / escala // compensa a escala: traço final idêntico
	return fmt.Sprintf(`<g fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round">%s<g transform="translate(%.2f %.2f) scale(%.4f)" stroke-width="%.2f">%s</g></g>`,
		c.Cor, c.Traco, c.moldura(), desloc, desloc, escala, traco, desenhos[nome])
}

// IconeSVG gera um ícone solto, pronto para colar em qualquer página.
func (c *Conjunto) IconeSVG(nome string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="48" height="48" role="img" aria-label="%s">%s</svg>`+"\n",
		nome, c.corpo(nome))
}

// SpriteSVG gera o sprite com <symbol id="icone-NOME"> para <use>.
func (c *Conjunto) SpriteSVG() string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" style="display:none">` + "\n")
	for _, nome := range c.Icones {
		fmt.Fprintf(&b, `<symbol id="icone-%s" viewBox="0 0 24 24">%s</symbol>`+"\n", nome, c.corpo(nome))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// GradeSVG desenha a folha de prova: todos os ícones em compartimentos.
func (c *Conjunto) GradeSVG() string {
	colunas := 4
	if len(c.Icones) < colunas {
		colunas = len(c.Icones)
	}
	linhas := (len(c.Icones) + colunas - 1) / colunas
	celula, margem := 130, 30
	larg := margem*2 + colunas*celula
	alt := 92 + linhas*(celula+26) + 20
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", larg, alt, larg, alt)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#4a3421"/>`+"\n", larg, alt)
	fmt.Fprintf(&b, `<text x="%d" y="48" font-family="Georgia,serif" font-size="26" fill="#f0dfba" text-anchor="middle">%s</text>`+"\n", larg/2, escapar(c.Nome))
	fmt.Fprintf(&b, `<text x="%d" y="72" font-family="Georgia,serif" font-size="13" font-style="italic" fill="#cbb27e" text-anchor="middle">traço %.1f · forma %s · padding %.0f · grade 24×24</text>`+"\n", larg/2, c.Traco, c.Forma, c.Padding)
	for i, nome := range c.Icones {
		cx := margem + (i%colunas)*celula
		cy := 92 + (i/colunas)*(celula+26)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="#f6ecd4" stroke="#2e2013" stroke-width="3"/>`+"\n", cx+4, cy, celula-8, celula-8)
		fmt.Fprintf(&b, `<g transform="translate(%d %d) scale(4)">%s</g>`+"\n", cx+celula/2-48, cy+14, c.corpo(nome))
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="14" fill="#f0dfba" text-anchor="middle">%s</text>`+"\n", cx+celula/2, cy+celula+14, nome)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// Consistencia confere as regras do conjunto e devolve o relatório.
func (c *Conjunto) Consistencia() []string {
	rel := []string{
		fmt.Sprintf("grade única 24×24 em %d ícones", len(c.Icones)),
		fmt.Sprintf("traço uniforme %.1f (compensado na escala do padding %.0f)", c.Traco, c.Padding),
		fmt.Sprintf("moldura \"%s\" igual em todos", c.Forma),
		"cantos arredondados (linecap/linejoin round) em todos os traços",
	}
	if c.Padding < 1 {
		rel = append(rel, "aviso: padding menor que 1 pode encostar o desenho na moldura")
	}
	if c.Traco > 2.5 {
		rel = append(rel, "aviso: traço acima de 2.5 perde leitura em 16px")
	}
	return rel
}

// Elementos conta primitivas do desenho (para o gráfico).
func Elementos(nome string) int {
	d := desenhos[nome]
	return strings.Count(d, "<path") + strings.Count(d, "<circle") + strings.Count(d, "<rect")
}

func ConjuntoDemo() *Conjunto {
	return &Conjunto{
		Nome: "Kit da Padaria", Traco: 1.8, Forma: "circulo", Padding: 2, Cor: "#7c3f16",
		Icones: []string{"casa", "sol", "coracao", "folha", "sino", "camera", "livro", "relogio"},
	}
}

func Resumo(c *Conjunto) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Conjunto: %s (%d ícones)\n", c.Nome, len(c.Icones))
	fmt.Fprintf(&b, "Traço %.1f · forma %s · padding %.0f · cor %s\n", c.Traco, c.Forma, c.Padding, c.Cor)
	fmt.Fprintf(&b, "Ícones: %s\n", strings.Join(c.Icones, ", "))
	b.WriteString("Consistência:\n")
	for _, linha := range c.Consistencia() {
		fmt.Fprintf(&b, "  - %s\n", linha)
	}
	return b.String()
}

func escapar(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
