package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func entradaTeste() Entrada {
	return Entrada{
		Pessoa: "Teste", MetaMinutos: 120,
		Dias: []Dia{
			{"seg", []Uso{{"Social", "social", 200, 120, 90}}},
			{"ter", []Uso{{"Social", "social", 100, 40, 30},
				{"Leitura", "leitura", 20, 0, 2}}},
		},
	}
}

func TestAnalisarBasico(t *testing.T) {
	entrada, err := validarEntrada(entradaTeste())
	if err != nil {
		t.Fatal(err)
	}
	r := analisar(entrada)
	if r.TotalMinutos != 320 || r.MediaMinutos != 160 {
		t.Fatalf("totais inesperados: %+v", r)
	}
	if r.DiasAcimaMeta != 1 {
		t.Fatalf("dias acima da meta: %d", r.DiasAcimaMeta)
	}
	if r.Nivel != "Moderado" {
		t.Fatalf("nível: %s", r.Nivel)
	}
	if len(r.Categorias) == 0 || r.Categorias[0].Categoria != "social" {
		t.Fatalf("categoria maior: %+v", r.Categorias)
	}
	if len(r.Pausas) != 4 {
		t.Fatalf("pausas: %d", len(r.Pausas))
	}
	if !strings.Contains(r.Ressalva, "bem-estar") {
		t.Fatal("ressalva de bem-estar ausente")
	}
}

func TestEquilibrioPenalizaExcesso(t *testing.T) {
	leve, _ := validarEntrada(Entrada{Pessoa: "L", MetaMinutos: 180,
		Dias: []Dia{{"seg", []Uso{{"Leitura", "leitura", 60, 2, 3}}}}})
	pesado, _ := validarEntrada(entradaTeste())
	if analisar(leve).Equilibrio <= analisar(pesado).Equilibrio {
		t.Fatalf("leve=%d pesado=%d", analisar(leve).Equilibrio, analisar(pesado).Equilibrio)
	}
}

func TestValidacao(t *testing.T) {
	casos := []Entrada{
		{Pessoa: "", MetaMinutos: 60, Dias: entradaTeste().Dias},
		{Pessoa: "X", MetaMinutos: 0, Dias: entradaTeste().Dias},
		{Pessoa: "X", MetaMinutos: 60},
		{Pessoa: "X", MetaMinutos: 60, Dias: []Dia{{"seg", []Uso{{"A", "social", -1, 0, 0}}}}},
	}
	for i, caso := range casos {
		if _, err := validarEntrada(caso); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}

func TestSegredosMascarados(t *testing.T) {
	if got := mascararSegredos("token=abc123 fim"); got != "token=•••• fim" {
		t.Fatalf("mascaramento: %q", got)
	}
	demo := executarDemo()
	serializado, _ := json.Marshal(demo)
	if strings.Contains(string(serializado), "exemplo-secreto-291") {
		t.Fatal("segredo da demo vazou")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	a, b := executarDemo(), executarDemo()
	if a.MediaMinutos != b.MediaMinutos || a.Equilibrio != b.Equilibrio {
		t.Fatal("demo não determinística")
	}
	if a.TotalDias != 7 {
		t.Fatalf("demo deveria ter 7 dias, tem %d", a.TotalDias)
	}
	svg := gerarGrafico()
	if svg != gerarGrafico() || !strings.HasPrefix(svg, "<svg") {
		t.Fatal("grafico não determinístico")
	}
	if !strings.Contains(svg, "meta") {
		t.Fatal("grafico sem linha da meta")
	}
}

func TestPaginaVerdeCalma(t *testing.T) {
	html := paginaHTML(executarDemo())
	for _, trecho := range []string{"Desintoxicação Digital", "#4ade80", "pausas", "bem-estar"} {
		if !strings.Contains(html, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}
