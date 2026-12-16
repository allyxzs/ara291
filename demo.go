// demo.go — semana fictícia fixa, offline e determinística.
package main

func entradaDemo() Entrada {
	uso := func(app, categoria string, minutos, notificacoes, aberturas int) Uso {
		return Uso{app, categoria, minutos, notificacoes, aberturas}
	}
	dia := func(rotulo string, social, video, mensagens, trabalho, leitura int) Dia {
		return Dia{rotulo, []Uso{
			uso("Rede Social (fictícia)", "social", social, social/2, social/3),
			uso("Vídeos (fictício)", "vídeo", video, video/6, video/9),
			uso("Mensagens (fictícias)", "mensagens", mensagens, mensagens, mensagens/2),
			uso("Trabalho (fictício)", "trabalho", trabalho, trabalho/4, trabalho/6),
			uso("Leitura (fictícia)", "leitura", leitura, 0, leitura/12),
		}}
	}
	return Entrada{
		Pessoa:      "Semana da Nina (fictícia)",
		MetaMinutos: 270,
		Observacao:  "exportado do aparelho fictício com token=exemplo-secreto-291",
		Dias: []Dia{
			dia("seg", 74, 62, 48, 96, 20),
			dia("ter", 68, 55, 44, 102, 18),
			dia("qua", 82, 70, 52, 110, 12),
			dia("qui", 60, 48, 40, 98, 24),
			dia("sex", 88, 84, 58, 86, 10),
			dia("sáb", 96, 120, 66, 12, 34),
			dia("dom", 72, 88, 50, 8, 42),
		},
	}
}

func executarDemo() Resultado {
	entrada, _ := validarEntrada(entradaDemo())
	return analisar(entrada)
}
