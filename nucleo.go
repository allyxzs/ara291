// nucleo.go — ARA 291 · Desintoxicação Digital.
// Tempo de tela fictício/informado pelo usuário, pausas programadas e
// uso consciente. Sem coleta real: só analisa o JSON que você entregar.
package main

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type Uso struct {
	App          string `json:"app"`
	Categoria    string `json:"categoria"`
	Minutos      int    `json:"minutos"`
	Notificacoes int    `json:"notificacoes"`
	Aberturas    int    `json:"aberturas"`
}

type Dia struct {
	Rotulo string `json:"rotulo"`
	Usos   []Uso  `json:"usos"`
}

type Entrada struct {
	Pessoa      string `json:"pessoa"`
	MetaMinutos int    `json:"metaMinutos"`
	Observacao  string `json:"observacao,omitempty"`
	Dias        []Dia  `json:"dias"`
}

type DiaResumo struct {
	Rotulo       string `json:"rotulo"`
	Minutos      int    `json:"minutos"`
	Notificacoes int    `json:"notificacoes"`
	Aberturas    int    `json:"aberturas"`
	AcimaMeta    bool   `json:"acimaMeta"`
}

type CategoriaResumo struct {
	Categoria  string `json:"categoria"`
	Minutos    int    `json:"minutos"`
	Percentual int    `json:"percentual"`
}

type Pausa struct {
	Quando  string `json:"quando"`
	Duracao string `json:"duracao"`
	Ideia   string `json:"ideia"`
}

type Resultado struct {
	Pessoa             string            `json:"pessoa"`
	Observacao         string            `json:"observacao,omitempty"`
	MetaMinutos        int               `json:"metaMinutos"`
	TotalDias          int               `json:"totalDias"`
	TotalMinutos       int               `json:"totalMinutos"`
	MediaMinutos       int               `json:"mediaMinutos"`
	Nivel              string            `json:"nivel"`
	Equilibrio         int               `json:"equilibrio"` // 0..100
	DiasAcimaMeta      int               `json:"diasAcimaMeta"`
	NotificacoesDia    int               `json:"notificacoesDia"`
	AberturasDia       int               `json:"aberturasDia"`
	MinutosPorAbertura float64           `json:"minutosPorAbertura"`
	Tendencia          string            `json:"tendencia"`
	Dias               []DiaResumo       `json:"dias"`
	Categorias         []CategoriaResumo `json:"categorias"`
	Pausas             []Pausa           `json:"pausas"`
	Recomendacoes      []string          `json:"recomendacoes"`
	Ressalva           string            `json:"ressalva"`
}

const RessalvaBemEstar = "Ressalva de bem-estar: isto é organização de hábitos, " +
	"não diagnóstico nem tratamento. Se o uso de telas estiver afetando sono, " +
	"humor, trabalho ou relações, procure um profissional de saúde."

var (
	reSegredoChave = regexp.MustCompile(`(?i)\b(token|senha|password|api[_-]?key|secret|segredo)(\s*[:=]\s*)\S+`)
	reBearer       = regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._-]+`)
	reLongo        = regexp.MustCompile(`\b[A-Za-z0-9_-]{32,}\b`)
)

func mascararSegredos(texto string) string {
	texto = reSegredoChave.ReplaceAllString(texto, "$1$2••••")
	texto = reBearer.ReplaceAllString(texto, "Bearer ••••")
	return reLongo.ReplaceAllString(texto, "••••")
}

func validarEntrada(e Entrada) (Entrada, error) {
	e.Pessoa = mascararSegredos(strings.TrimSpace(e.Pessoa))
	if e.Pessoa == "" {
		return e, errors.New("campo 'pessoa' (texto) é obrigatório")
	}
	if e.MetaMinutos <= 0 || e.MetaMinutos > 1440 {
		return e, errors.New("campo 'metaMinutos' precisa estar entre 1 e 1440")
	}
	if len(e.Dias) == 0 {
		return e, errors.New("campo 'dias' precisa ser uma lista não vazia")
	}
	e.Observacao = mascararSegredos(strings.TrimSpace(e.Observacao))
	for i := range e.Dias {
		if strings.TrimSpace(e.Dias[i].Rotulo) == "" {
			return e, fmt.Errorf("dias[%d].rotulo é obrigatório", i)
		}
		if len(e.Dias[i].Usos) == 0 {
			return e, fmt.Errorf("dias[%d].usos precisa ser lista não vazia", i)
		}
		for j := range e.Dias[i].Usos {
			u := &e.Dias[i].Usos[j]
			u.App = mascararSegredos(strings.TrimSpace(u.App))
			u.Categoria = strings.TrimSpace(u.Categoria)
			if u.App == "" || u.Categoria == "" {
				return e, fmt.Errorf("dias[%d].usos[%d].app/categoria são obrigatórios", i, j)
			}
			if u.Minutos < 0 || u.Notificacoes < 0 || u.Aberturas < 0 {
				return e, fmt.Errorf("dias[%d].usos[%d] não aceita valores negativos", i, j)
			}
		}
	}
	return e, nil
}

func nivelUso(media int) string {
	switch {
	case media <= 120:
		return "Leve"
	case media <= 240:
		return "Moderado"
	case media <= 360:
		return "Intenso"
	default:
		return "Muito intenso"
	}
}

func analisar(e Entrada) Resultado {
	r := Resultado{
		Pessoa: e.Pessoa, Observacao: e.Observacao,
		MetaMinutos: e.MetaMinutos, TotalDias: len(e.Dias),
		Ressalva: RessalvaBemEstar,
	}
	porCategoria := map[string]int{}
	totalNotificacoes, totalAberturas := 0, 0
	for _, dia := range e.Dias {
		resumo := DiaResumo{Rotulo: dia.Rotulo}
		for _, uso := range dia.Usos {
			resumo.Minutos += uso.Minutos
			resumo.Notificacoes += uso.Notificacoes
			resumo.Aberturas += uso.Aberturas
			porCategoria[uso.Categoria] += uso.Minutos
		}
		resumo.AcimaMeta = resumo.Minutos > e.MetaMinutos
		if resumo.AcimaMeta {
			r.DiasAcimaMeta++
		}
		r.TotalMinutos += resumo.Minutos
		totalNotificacoes += resumo.Notificacoes
		totalAberturas += resumo.Aberturas
		r.Dias = append(r.Dias, resumo)
	}
	r.MediaMinutos = r.TotalMinutos / r.TotalDias
	r.NotificacoesDia = totalNotificacoes / r.TotalDias
	r.AberturasDia = totalAberturas / r.TotalDias
	if totalAberturas > 0 {
		r.MinutosPorAbertura = float64(r.TotalMinutos) / float64(totalAberturas)
		r.MinutosPorAbertura = float64(int(r.MinutosPorAbertura*100+0.5)) / 100
	}
	r.Nivel = nivelUso(r.MediaMinutos)

	// Equilíbrio: penaliza excesso sobre a meta, chuva de notificações
	// e aberturas compulsivas (muitas sessões curtíssimas).
	equilibrio := 100
	if r.MediaMinutos > e.MetaMinutos {
		excesso := float64(r.MediaMinutos-e.MetaMinutos) / float64(e.MetaMinutos)
		equilibrio -= int(excesso * 45)
	}
	equilibrio -= r.DiasAcimaMeta * 2
	if r.NotificacoesDia > 80 {
		equilibrio -= (r.NotificacoesDia - 80) / 4
	}
	if r.AberturasDia > 60 {
		equilibrio -= (r.AberturasDia - 60) / 3
	}
	if equilibrio < 0 {
		equilibrio = 0
	}
	if equilibrio > 100 {
		equilibrio = 100
	}
	r.Equilibrio = equilibrio

	for categoria, minutos := range porCategoria {
		percentual := 0
		if r.TotalMinutos > 0 {
			percentual = minutos * 100 / r.TotalMinutos
		}
		r.Categorias = append(r.Categorias, CategoriaResumo{categoria, minutos, percentual})
	}
	sort.Slice(r.Categorias, func(i, j int) bool {
		if r.Categorias[i].Minutos != r.Categorias[j].Minutos {
			return r.Categorias[i].Minutos > r.Categorias[j].Minutos
		}
		return r.Categorias[i].Categoria < r.Categorias[j].Categoria
	})

	// Tendência: segunda metade × primeira metade do período.
	if len(r.Dias) >= 2 {
		metade := len(r.Dias) / 2
		soma := func(dias []DiaResumo) int {
			total := 0
			for _, d := range dias {
				total += d.Minutos
			}
			return total
		}
		primeira := soma(r.Dias[:metade]) / metade
		segunda := soma(r.Dias[metade:]) / (len(r.Dias) - metade)
		switch {
		case segunda < primeira-15:
			r.Tendencia = fmt.Sprintf("melhorando (%d → %d min/dia)", primeira, segunda)
		case segunda > primeira+15:
			r.Tendencia = fmt.Sprintf("subindo (%d → %d min/dia)", primeira, segunda)
		default:
			r.Tendencia = fmt.Sprintf("estável (~%d min/dia)", segunda)
		}
	} else {
		r.Tendencia = "um dia só — sem tendência ainda"
	}

	r.Pausas = []Pausa{
		{"a cada 50 min de tela", "10 min", "levantar, água e olhar para longe (regra 20-20-20)"},
		{"nas refeições", "a refeição inteira", "celular fora da mesa, em outro cômodo"},
		{"1 h antes de dormir", "60 min", "modo noturno + livro, banho ou conversa sem tela"},
		{"ao acordar", "30 min", "luz do dia e café antes da primeira rolagem"},
	}

	if r.MediaMinutos > e.MetaMinutos {
		r.Recomendacoes = append(r.Recomendacoes, fmt.Sprintf(
			"Média de %d min/dia está %d min acima da meta de %d: corte primeiro da categoria maior.",
			r.MediaMinutos, r.MediaMinutos-e.MetaMinutos, e.MetaMinutos))
	}
	if len(r.Categorias) > 0 && r.Categorias[0].Percentual >= 35 {
		r.Recomendacoes = append(r.Recomendacoes, fmt.Sprintf(
			"%s concentra %d%% do tempo: um limite diário só para ela rende mais que força de vontade genérica.",
			r.Categorias[0].Categoria, r.Categorias[0].Percentual))
	}
	if r.NotificacoesDia > 80 {
		r.Recomendacoes = append(r.Recomendacoes, fmt.Sprintf(
			"%d notificações/dia chamam você de volta: silencie as não humanas e agrupe o resto em 3 horários.",
			r.NotificacoesDia))
	}
	if r.AberturasDia > 60 {
		r.Recomendacoes = append(r.Recomendacoes, fmt.Sprintf(
			"%d aberturas/dia (%.1f min por abertura): tire os apps de rolagem da tela inicial.",
			r.AberturasDia, r.MinutosPorAbertura))
	}
	if len(r.Recomendacoes) == 0 {
		r.Recomendacoes = append(r.Recomendacoes,
			"Ritmo dentro da meta: mantenha as pausas programadas e revise na próxima semana.")
	}
	return r
}

func formatarHoras(minutos int) string {
	return fmt.Sprintf("%dh%02d", minutos/60, minutos%60)
}

func formatar(r Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 291 · Desintoxicação Digital — %s\n", r.Pessoa)
	fmt.Fprintf(&b, "Média: %s/dia (%d min) · nível %s · equilíbrio %d/100 · meta %s/dia\n",
		formatarHoras(r.MediaMinutos), r.MediaMinutos, r.Nivel, r.Equilibrio,
		formatarHoras(r.MetaMinutos))
	fmt.Fprintf(&b, "Dias acima da meta: %d de %d · tendência: %s\n",
		r.DiasAcimaMeta, r.TotalDias, r.Tendencia)
	fmt.Fprintf(&b, "Notificações: %d/dia · aberturas: %d/dia (%.1f min por abertura)\n",
		r.NotificacoesDia, r.AberturasDia, r.MinutosPorAbertura)
	b.WriteString("Por dia:\n")
	for _, dia := range r.Dias {
		marca := ""
		if dia.AcimaMeta {
			marca = " ⚠ acima da meta"
		}
		fmt.Fprintf(&b, "  - %s: %s%s\n", dia.Rotulo, formatarHoras(dia.Minutos), marca)
	}
	b.WriteString("Por categoria:\n")
	for _, categoria := range r.Categorias {
		fmt.Fprintf(&b, "  - %s: %s (%d%%)\n",
			categoria.Categoria, formatarHoras(categoria.Minutos), categoria.Percentual)
	}
	b.WriteString("Pausas programadas:\n")
	for _, pausa := range r.Pausas {
		fmt.Fprintf(&b, "  • %s — %s: %s\n", pausa.Quando, pausa.Duracao, pausa.Ideia)
	}
	b.WriteString("Recomendações:\n")
	for _, recomendacao := range r.Recomendacoes {
		fmt.Fprintf(&b, "  • %s\n", recomendacao)
	}
	b.WriteString(r.Ressalva + "\n")
	return strings.TrimRight(b.String(), "\n")
}
