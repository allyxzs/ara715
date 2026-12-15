package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

const versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 715 — Logs Inteligentes (sala de escuta de rádio)
Uso:
  ara715 demo                 demonstração determinística offline
  ara715 analisar [arquivo]   agrupa um log (arquivo ou stdin)
  ara715 grafico [arquivo]    SVG dos grupos da demo
  ara715 serve                UI em http://127.0.0.1:7150
  ara715 --version | --help
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Println("ara715", versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(Demo().Texto())
	case "grafico":
		svg := GraficoSVG(Demo())
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("gráfico gravado em", args[1])
		} else {
			fmt.Print(svg)
		}
	case "analisar":
		var dados []byte
		var err error
		if len(args) > 1 && args[1] != "-" {
			dados, err = os.ReadFile(args[1])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res := Analisar(string(dados))
		if len(args) > 2 && args[2] == "--json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetEscapeHTML(false)
			enc.SetIndent("", "  ")
			_ = enc.Encode(res)
		} else {
			fmt.Print(res.Texto())
		}
	case "serve":
		fmt.Println("📻 ARA 715 em http://127.0.0.1:7150 (Ctrl+C para sair)")
		if err := http.ListenAndServe("127.0.0.1:7150", novoMux()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(2)
	}
}
