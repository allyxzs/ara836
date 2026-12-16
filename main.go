package main

import (
	"fmt"
	"os"
)

func ajuda() {
	fmt.Println("ARA 836 — Ícones & Pictogramas (local e privado)")
	fmt.Println("uso: ara836 <comando>")
	fmt.Println("  demo                          conjunto de demonstração (Kit da Padaria)")
	fmt.Println("  sprite <conjunto.json> [saida]  sprite SVG com <symbol> (padrão: sprite.svg)")
	fmt.Println("  grade  <conjunto.json> [saida]  folha de prova em compartimentos (padrão: grade.svg)")
	fmt.Println("  grafico [saida]               gráfico de primitivas (padrão: assets/grafico.svg)")
	fmt.Println("  serve                         página em http://127.0.0.1:8360")
	fmt.Println("  --version                     versão")
}

func lerConjunto(caminho string) (*Conjunto, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	return AnalisarConjunto(dados)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		ajuda()
		return
	}
	saidaPadrao := map[string]string{"sprite": "sprite.svg", "grade": "grade.svg"}
	switch args[0] {
	case "demo":
		c := ConjuntoDemo()
		fmt.Print(Resumo(c))
		fmt.Printf("Sprite da demo: %d bytes · grade: %d bytes\n", len(c.SpriteSVG()), len(c.GradeSVG()))
	case "sprite", "grade":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "uso: ara836 %s <conjunto.json> [saida.svg]\n", args[0])
			os.Exit(1)
		}
		c, err := lerConjunto(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		saida := saidaPadrao[args[0]]
		if len(args) > 2 {
			saida = args[2]
		}
		conteudo := c.SpriteSVG()
		if args[0] == "grade" {
			conteudo = c.GradeSVG()
		}
		fmt.Print(Resumo(c))
		if err := os.WriteFile(saida, []byte(conteudo), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
			os.Exit(1)
		}
		fmt.Println("salvo em", saida)
	case "grafico":
		saida := "assets/grafico.svg"
		if len(args) > 1 {
			saida = args[1]
		}
		if err := os.WriteFile(saida, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico salvo em", saida)
	case "serve":
		if err := servir(); err != nil {
			fmt.Fprintln(os.Stderr, "erro no servidor:", err)
			os.Exit(1)
		}
	case "--version", "-V":
		fmt.Println("ara836 1.0.0")
	default:
		ajuda()
	}
}
