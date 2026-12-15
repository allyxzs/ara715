package main

import (
	"strings"
	"testing"
)

func TestTemplateNormalizaVariaveis(t *testing.T) {
	a := Template("timeout apos 3000ms pedido 8812 em 10.0.0.8:5432")
	b := Template("timeout apos 999ms pedido 12 em 192.168.0.1:80")
	if a != b {
		t.Fatalf("templates diferem: %q vs %q", a, b)
	}
	if !strings.Contains(a, "<n>") || !strings.Contains(a, "<ip>") {
		t.Fatalf("marcadores ausentes: %q", a)
	}
}

func TestMascaraSegredosEEmail(t *testing.T) {
	s := Mascarar("token=abc123 senha: xyz ana@exemplo.com Bearer eyJhbGciOiJI")
	for _, vazou := range []string{"abc123", "ana@exemplo.com", "eyJhbGciOiJI"} {
		if strings.Contains(s, vazou) {
			t.Fatalf("vazou %q em %q", vazou, s)
		}
	}
}

func TestParseLinha(t *testing.T) {
	l, ok := ParseLinha("2026-12-15T04:01:03Z ERROR api timeout apos 3000ms")
	if !ok || l.Nivel != "ERROR" || l.Servico != "api" || l.Quando.Hour() != 4 {
		t.Fatalf("parse errado: %+v", l)
	}
	l2, _ := ParseLinha("2026-12-15 04:01:03 WARNING [fila] atrasada")
	if l2.Nivel != "WARN" || l2.Servico != "fila" {
		t.Fatalf("parse WARNING errado: %+v", l2)
	}
}

func TestDemoAgrupaTimeout(t *testing.T) {
	r := Demo()
	if r.Parseadas != 15 || len(r.Grupos) != 10 {
		t.Fatalf("demo: %d linhas, %d grupos", r.Parseadas, len(r.Grupos))
	}
	topo := r.Grupos[0]
	if topo.Total != 5 || !strings.Contains(topo.Template, "timeout") {
		t.Fatalf("topo errado: %+v", topo)
	}
	if r.PicoErros != 4 || r.PicoMinuto != "2026-12-15 04:01" {
		t.Fatalf("pico errado: %d em %q", r.PicoErros, r.PicoMinuto)
	}
	if r.TaxaErro != 60 {
		t.Fatalf("taxa de erro = %v, esperado 60", r.TaxaErro)
	}
}

func TestCausas(t *testing.T) {
	casos := map[string]string{
		"connection refused": "fora do ar",
		"no space left":      "Disco cheio",
		"deadlock detected":  "locks",
		"coisa estranha":     "Sem padrão",
	}
	for entrada, esperado := range casos {
		if causa, _ := CausaProvavel(entrada); !strings.Contains(causa, esperado) {
			t.Fatalf("%q -> %q, esperado conter %q", entrada, causa, esperado)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GraficoSVG(Demo()), GraficoSVG(Demo())
	if a != b || !strings.Contains(a, "×5") || !strings.HasPrefix(a, "<svg") {
		t.Fatal("gráfico não determinístico ou sem o grupo ×5")
	}
}

func TestAnalisarVazio(t *testing.T) {
	r := Analisar("\n\n")
	if r.Parseadas != 0 || len(r.Grupos) != 0 || r.TaxaErro != 0 {
		t.Fatalf("vazio deveria zerar: %+v", r)
	}
}
