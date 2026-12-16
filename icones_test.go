package main

import (
	"strings"
	"testing"
)

func TestAnalisarEValidar(t *testing.T) {
	c, err := AnalisarConjunto([]byte(`{"nome":"Kit","traco":2,"forma":"quadrado","padding":2,"icones":["casa","sol"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Icones) != 2 || c.Cor == "" {
		t.Fatalf("conjunto inesperado: %+v", c)
	}
	for _, ruim := range []string{
		`{"nome":"Kit","traco":9,"forma":"circulo","padding":2,"icones":["casa"]}`,
		`{"nome":"Kit","traco":2,"forma":"triangulo","padding":2,"icones":["casa"]}`,
		`{"nome":"Kit","traco":2,"forma":"circulo","padding":2,"icones":["foguete"]}`,
		`{"nome":"Kit","traco":2,"forma":"circulo","padding":2,"icones":["casa","casa"]}`,
		`{"nome":"","traco":2,"forma":"circulo","padding":2,"icones":["casa"]}`,
	} {
		if _, err := AnalisarConjunto([]byte(ruim)); err == nil {
			t.Fatalf("deveria rejeitar: %s", ruim)
		}
	}
}

func TestSpriteGradeEConsistencia(t *testing.T) {
	c := ConjuntoDemo()
	sprite := c.SpriteSVG()
	for _, nome := range c.Icones {
		if !strings.Contains(sprite, `id="icone-`+nome+`"`) {
			t.Fatalf("sprite sem %s", nome)
		}
	}
	if !strings.Contains(c.GradeSVG(), "Kit da Padaria") {
		t.Fatal("grade sem título")
	}
	if len(c.Consistencia()) < 4 {
		t.Fatal("relatório de consistência curto demais")
	}
	if !strings.Contains(c.IconeSVG("casa"), `aria-label="casa"`) {
		t.Fatal("ícone solto sem aria-label")
	}
}

func TestDeterminismo(t *testing.T) {
	if ConjuntoDemo().SpriteSVG() != ConjuntoDemo().SpriteSVG() {
		t.Fatal("sprite não determinístico")
	}
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "primitivas por ícone") {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(Resumo(ConjuntoDemo()), "Kit da Padaria") {
		t.Fatal("resumo sem nome")
	}
}

func TestServidor(t *testing.T) {
	st, _, corpo := tratar("GET", "/api/health", nil)
	if st != 200 || !strings.Contains(corpo, `"agente":"ara836"`) || !strings.Contains(corpo, `"porta":8360`) {
		t.Fatalf("health: %d %s", st, corpo)
	}
	st, _, corpo = tratar("GET", "/api/demo", nil)
	if st != 200 || !strings.Contains(corpo, "Kit da Padaria") {
		t.Fatalf("demo: %d %s", st, corpo)
	}
	st, tipo, corpo := tratar("POST", "/api/sprite", []byte(`{"nome":"K","traco":2,"forma":"canto","padding":1,"icones":["lua"]}`))
	if st != 200 || tipo != "image/svg+xml" || !strings.Contains(corpo, "icone-lua") {
		t.Fatalf("sprite POST: %d %s", st, corpo)
	}
	if st, _, _ := tratar("POST", "/api/sprite", []byte(`{}`)); st != 400 {
		t.Fatalf("POST inválido deveria dar 400, deu %d", st)
	}
	st, _, corpo = tratar("GET", "/", nil)
	if st != 200 || !strings.Contains(corpo, "PICTOGRAMAS") || !strings.Contains(corpo, "bandeja") {
		t.Fatalf("página: %d", st)
	}
	if st, _, _ := tratar("GET", "/nada", nil); st != 404 {
		t.Fatalf("404 esperado, deu %d", st)
	}
}
