package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ARA 715 — Logs Inteligentes: agrupa erros repetidos por "frequência"
// (template normalizado), mascara segredos e aponta a causa provável.

type Linha struct {
	Quando  time.Time `json:"quando,omitempty"`
	Nivel   string    `json:"nivel"`
	Servico string    `json:"servico"`
	Msg     string    `json:"mensagem"`
	Bruta   string    `json:"-"`
}

type Grupo struct {
	Impressao string    `json:"impressao"`
	Template  string    `json:"template"`
	Nivel     string    `json:"nivel"`
	Servico   string    `json:"servico"`
	Total     int       `json:"total"`
	Primeira  time.Time `json:"primeira,omitempty"`
	Ultima    time.Time `json:"ultima,omitempty"`
	Exemplo   string    `json:"exemplo"`
	Causa     string    `json:"causa_provavel"`
	Acao      string    `json:"acao_sugerida"`
}

type Resumo struct {
	TotalLinhas int            `json:"total_linhas"`
	Parseadas   int            `json:"parseadas"`
	PorNivel    map[string]int `json:"por_nivel"`
	Grupos      []Grupo        `json:"grupos"`
	PicoMinuto  string         `json:"pico_minuto,omitempty"`
	PicoErros   int            `json:"pico_erros"`
	TaxaErro    float64        `json:"taxa_erro_pct"`
}

var (
	reLinha   = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?)\s+(TRACE|DEBUG|INFO|WARN|WARNING|ERROR|FATAL|CRITICAL)\s+\[?([A-Za-z0-9_.\-]+)\]?\s*[:\-]?\s*(.*)$`)
	reUUID    = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	reIP      = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}(?::\d+)?\b`)
	reEmail   = regexp.MustCompile(`(?i)\b[\w.+-]+@[\w-]+\.[\w.]+\b`)
	reHex     = regexp.MustCompile(`(?i)\b0x[0-9a-f]+\b|\b[0-9a-f]{16,}\b`)
	reNumero  = regexp.MustCompile(`\b\d+(?:[.,]\d+)?(?:ms|kb|mb|gb|s|%)?\b`)
	reAspas   = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	reSegredo = regexp.MustCompile(`(?i)\b(password|senha|token|secret|api[_-]?key|authorization)\s*[:=]\s*\S+`)
	reBearer  = regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._\-]+`)
)

// Mascarar remove segredos e PII antes de qualquer exibição/agrupamento.
func Mascarar(s string) string {
	s = reSegredo.ReplaceAllString(s, "$1=***")
	s = reBearer.ReplaceAllString(s, "Bearer ***")
	s = reEmail.ReplaceAllString(s, "<email>")
	return s
}

// Template troca valores variáveis por marcadores: é a "frequência" do grupo.
func Template(msg string) string {
	s := Mascarar(msg)
	s = reUUID.ReplaceAllString(s, "<uuid>")
	s = reIP.ReplaceAllString(s, "<ip>")
	s = reHex.ReplaceAllString(s, "<hex>")
	s = reAspas.ReplaceAllString(s, "<texto>")
	s = reNumero.ReplaceAllString(s, "<n>")
	return strings.Join(strings.Fields(s), " ")
}

func Impressao(servico, nivel, template string) string {
	h := sha256.Sum256([]byte(servico + "|" + nivel + "|" + template))
	return hex.EncodeToString(h[:])[:10]
}

func ParseLinha(bruta string) (Linha, bool) {
	bruta = strings.TrimSpace(bruta)
	if bruta == "" {
		return Linha{}, false
	}
	m := reLinha.FindStringSubmatch(bruta)
	if m == nil {
		// Linha solta (stack trace etc.): vira INFO do serviço "desconhecido".
		return Linha{Nivel: "INFO", Servico: "desconhecido", Msg: Mascarar(bruta), Bruta: bruta}, true
	}
	nivel := m[2]
	if nivel == "WARNING" {
		nivel = "WARN"
	}
	if nivel == "CRITICAL" {
		nivel = "FATAL"
	}
	var quando time.Time
	for _, f := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(f, m[1]); err == nil {
			quando = t
			break
		}
	}
	return Linha{Quando: quando, Nivel: nivel, Servico: m[3], Msg: Mascarar(m[4]), Bruta: bruta}, true
}

type regraCausa struct {
	termos []string
	causa  string
	acao   string
}

var regras = []regraCausa{
	{[]string{"timeout", "timed out", "deadline"}, "Dependência lenta ou rede congestionada (timeout)", "Meça a latência da dependência e revise timeouts/retries com backoff."},
	{[]string{"connection refused", "conexão recusada", "econnrefused"}, "Serviço de destino fora do ar ou porta errada", "Confira se o destino está de pé e se host/porta batem com o ambiente."},
	{[]string{"no space", "disco cheio", "enospc"}, "Disco cheio no host", "Libere espaço, rotacione logs e alerte em 80% de uso."},
	{[]string{"out of memory", "oom", "memória"}, "Pressão de memória / vazamento provável", "Capture heap profile e revise limites e caches sem teto."},
	{[]string{"401", "unauthorized", "token expirado", "autenticação"}, "Credencial expirada ou sem permissão", "Renove a credencial e confira escopos; nunca logue o token."},
	{[]string{"deadlock", "lock wait"}, "Contenção de locks no banco", "Ordene acessos às tabelas e encurte transações."},
	{[]string{"nullpointer", "nil pointer", "undefined is not"}, "Valor nulo não tratado no código", "Valide na borda e adicione teste do caso nulo."},
	{[]string{"rate limit", "429", "too many requests"}, "Limite de requisições do provedor", "Aplique fila/backoff e cache; respeite Retry-After."},
	{[]string{"certificate", "certificado", "tls", "ssl"}, "Certificado TLS vencido ou inválido", "Renove o certificado e monitore a validade."},
	{[]string{"validation", "validação", "invalid", "inválido"}, "Entrada inválida chegando à borda", "Reforce validação e devolva erro claro ao chamador."},
}

func CausaProvavel(template string) (string, string) {
	baixo := strings.ToLower(template)
	for _, r := range regras {
		for _, t := range r.termos {
			if strings.Contains(baixo, t) {
				return r.causa, r.acao
			}
		}
	}
	return "Sem padrão conhecido — inspecionar o exemplo e o contexto", "Reproduza localmente e adicione contexto (ids mascarados) ao log."
}

func Analisar(texto string) Resumo {
	res := Resumo{PorNivel: map[string]int{}}
	grupos := map[string]*Grupo{}
	errosPorMinuto := map[string]int{}
	for _, bruta := range strings.Split(texto, "\n") {
		if strings.TrimSpace(bruta) == "" {
			continue
		}
		res.TotalLinhas++
		linha, ok := ParseLinha(bruta)
		if !ok {
			continue
		}
		res.Parseadas++
		res.PorNivel[linha.Nivel]++
		tpl := Template(linha.Msg)
		imp := Impressao(linha.Servico, linha.Nivel, tpl)
		g, existe := grupos[imp]
		if !existe {
			causa, acao := CausaProvavel(tpl)
			g = &Grupo{Impressao: imp, Template: tpl, Nivel: linha.Nivel, Servico: linha.Servico, Exemplo: linha.Msg, Causa: causa, Acao: acao}
			grupos[imp] = g
		}
		g.Total++
		if !linha.Quando.IsZero() {
			if g.Primeira.IsZero() || linha.Quando.Before(g.Primeira) {
				g.Primeira = linha.Quando
			}
			if linha.Quando.After(g.Ultima) {
				g.Ultima = linha.Quando
			}
			if linha.Nivel == "ERROR" || linha.Nivel == "FATAL" {
				errosPorMinuto[linha.Quando.Format("2006-01-02 15:04")]++
			}
		}
	}
	for _, g := range grupos {
		res.Grupos = append(res.Grupos, *g)
	}
	sort.Slice(res.Grupos, func(i, j int) bool {
		if res.Grupos[i].Total != res.Grupos[j].Total {
			return res.Grupos[i].Total > res.Grupos[j].Total
		}
		return res.Grupos[i].Impressao < res.Grupos[j].Impressao
	})
	erros := res.PorNivel["ERROR"] + res.PorNivel["FATAL"]
	if res.Parseadas > 0 {
		res.TaxaErro = float64(erros) * 100 / float64(res.Parseadas)
	}
	for min, n := range errosPorMinuto {
		if n > res.PicoErros || (n == res.PicoErros && min < res.PicoMinuto) {
			res.PicoErros, res.PicoMinuto = n, min
		}
	}
	return res
}

func (r Resumo) Texto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "📻 ARA 715 Logs Inteligentes — %d linhas, %d grupos, taxa de erro %.1f%%\n", r.Parseadas, len(r.Grupos), r.TaxaErro)
	if r.PicoMinuto != "" {
		fmt.Fprintf(&b, "Pico: %d erros em %s\n", r.PicoErros, r.PicoMinuto)
	}
	for i, g := range r.Grupos {
		fmt.Fprintf(&b, "%2d. [%s] %s ×%d  %s\n    causa: %s\n    ação: %s\n", i+1, g.Nivel, g.Servico, g.Total, g.Template, g.Causa, g.Acao)
	}
	return b.String()
}
