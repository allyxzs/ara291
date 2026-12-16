// main.go — CLI do ARA 291 · Desintoxicação Digital.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const ajuda = `ARA 291 · Desintoxicação Digital — pausas, limites e uso consciente das telas

Uso:
  ara291 demo                       demonstração determinística offline
  ara291 analisar <arquivo.json>    analisa a semana de uso do arquivo
  ara291 grafico <saida.svg>        grava o SVG (tempo por dia × meta)
  ara291 serve [--porta N]          sobe a UI em 127.0.0.1:2910
  ara291 --version                  versão
  ara291 ajuda                      esta ajuda

Local e privado: nada é coletado nem sai da sua máquina.`

func executar(args []string) int {
	comando := "ajuda"
	if len(args) > 0 {
		comando = args[0]
	}
	resto := []string{}
	if len(args) > 1 {
		resto = args[1:]
	}
	switch comando {
	case "ajuda", "--help", "-h":
		fmt.Println(ajuda)
		return 0
	case "--version", "-v":
		fmt.Println("ara291 " + Versao)
		return 0
	case "demo":
		fmt.Println(formatar(executarDemo()))
		return 0
	case "analisar":
		if len(resto) == 0 {
			fmt.Fprintln(os.Stderr, "erro: uso: ara291 analisar <arquivo.json>")
			return 1
		}
		conteudo, err := os.ReadFile(resto[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro: não consegui ler %s\n", resto[0])
			return 1
		}
		var entrada Entrada
		if err := json.Unmarshal(conteudo, &entrada); err != nil {
			fmt.Fprintf(os.Stderr, "erro: JSON inválido em %s\n", resto[0])
			return 1
		}
		entrada, err = validarEntrada(entrada)
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro: %s\n", err)
			return 1
		}
		fmt.Println(formatar(analisar(entrada)))
		return 0
	case "grafico":
		if len(resto) == 0 {
			fmt.Fprintln(os.Stderr, "erro: uso: ara291 grafico <saida.svg>")
			return 1
		}
		if err := os.WriteFile(resto[0], []byte(gerarGrafico()), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "erro: não consegui gravar %s\n", resto[0])
			return 1
		}
		return 0
	case "serve":
		porta := PortaPadrao
		for i, arg := range resto {
			if arg == "--porta" {
				if i+1 >= len(resto) {
					fmt.Fprintln(os.Stderr, "erro: --porta precisa de um número")
					return 1
				}
				valor, err := strconv.Atoi(resto[i+1])
				if err != nil || valor < 1 || valor > 65535 {
					fmt.Fprintln(os.Stderr, "erro: --porta entre 1 e 65535")
					return 1
				}
				porta = valor
			}
		}
		if err := servir(porta); err != nil {
			fmt.Fprintf(os.Stderr, "erro: %s\n", err)
			return 1
		}
		return 0
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s\n", comando, ajuda)
		return 2
	}
}

func main() {
	os.Exit(executar(os.Args[1:]))
}
