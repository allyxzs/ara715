package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG: barras horizontais por grupo (determinístico byte a byte).
func GraficoSVG(r Resumo) string {
	grupos := r.Grupos
	if len(grupos) > 8 {
		grupos = grupos[:8]
	}
	max := 1
	for _, g := range grupos {
		if g.Total > max {
			max = g.Total
		}
	}
	cores := map[string]string{"ERROR": "#c0392b", "FATAL": "#7b241c", "WARN": "#d4a017", "INFO": "#2e7d6b", "DEBUG": "#7f8c8d"}
	var b strings.Builder
	altura := 70 + len(grupos)*44
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="820" height="%d" viewBox="0 0 820 %d">`+"\n", altura, altura)
	b.WriteString(`<rect width="820" height="100%" fill="#10201d"/>` + "\n")
	fmt.Fprintf(&b, `<text x="28" y="36" font-family="monospace" font-size="20" fill="#f4e9c8">ARA 715 · grupos de log por frequência (%d linhas)</text>`+"\n", r.Parseadas)
	for i, g := range grupos {
		y := 58 + i*44
		larg := 420 * g.Total / max
		rotulo := g.Servico + " · " + g.Template
		if len([]rune(rotulo)) > 52 {
			rotulo = string([]rune(rotulo)[:52]) + "…"
		}
		fmt.Fprintf(&b, `<text x="28" y="%d" font-family="monospace" font-size="13" fill="#dfe8dd">%s</text>`+"\n", y+14, html.EscapeString(rotulo))
		fmt.Fprintf(&b, `<rect x="28" y="%d" width="%d" height="16" rx="3" fill="%s"/><text x="%d" y="%d" font-family="monospace" font-size="14" fill="#f4e9c8">×%d</text>`+"\n", y+18, larg, cores[g.Nivel], 36+larg, y+31, g.Total)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
