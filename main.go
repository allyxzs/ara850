package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

func main() { os.Exit(executar(os.Args[1:])) }

func executar(args []string) int {
	if len(args) == 0 {
		ajuda()
		return 0
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara850 " + versao)
	case "--help", "-h", "help":
		ajuda()
	case "demo":
		fmt.Print(Relatorio(PautaDemo()))
	case "pauta":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara850 pauta exemplo/pauta.json")
			return 2
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var p Pauta
		if err := json.Unmarshal(dados, &p); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			return 1
		}
		fmt.Print(Relatorio(p))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			fmt.Println("gráfico gravado em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		porta := 8500
		for i := 1; i+1 < len(args); i++ {
			if args[i] == "--porta" {
				porta, _ = strconv.Atoi(args[i+1])
			}
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		ajuda()
		return 2
	}
	return 0
}

func ajuda() {
	fmt.Print(`ARA 850 · Fotojornalismo Assistido ` + versao + `
A folha de contato na mesa, o lápis vermelho na mão — a edição é sua.

Uso:
  ./bin/ara850 demo                    pauta fictícia editada (offline, determinística)
  ./bin/ara850 pauta exemplo/pauta.json  shot list + edição + alertas éticos
  ./bin/ara850 grafico [arquivo.svg]   barras de pontos da folha demo
  ./bin/ara850 serve [--porta 8500]    mesa do editor em http://127.0.0.1:8500/
  ./bin/ara850 --version
`)
}
