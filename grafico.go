package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: primitivas por ícone do conjunto demo (determinístico).
func GraficoSVG() string {
	c := ConjuntoDemo()
	maximo := 1
	for _, n := range c.Icones {
		if e := Elementos(n); e > maximo {
			maximo = e
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="500" viewBox="0 0 760 500">` + "\n")
	b.WriteString(`<rect width="760" height="500" fill="#f6ecd4"/>` + "\n")
	b.WriteString(`<text x="380" y="44" font-family="Georgia,serif" font-size="22" fill="#4a3421" text-anchor="middle">Kit da Padaria — primitivas por ícone</text>` + "\n")
	for i, nome := range c.Icones {
		y := 74 + i*50
		largura := float64(Elementos(nome)) / float64(maximo) * 440
		fmt.Fprintf(&b, `<text x="150" y="%d" font-family="Georgia,serif" font-size="15" fill="#4a3421" text-anchor="end">%s</text>`+"\n", y+17, nome)
		fmt.Fprintf(&b, `<rect x="164" y="%d" width="%.1f" height="24" fill="#b06a2c"/>`+"\n", y, largura)
		fmt.Fprintf(&b, `<text x="%.0f" y="%d" font-family="Georgia,serif" font-size="14" font-weight="bold" fill="#4a3421">%d</text>`+"\n", 176+largura, y+17, Elementos(nome))
	}
	b.WriteString(`<text x="380" y="482" font-family="Georgia,serif" font-size="12" font-style="italic" fill="#8a6a35" text-anchor="middle">menos primitivas = leitura melhor em tamanho pequeno · ARA 836</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
