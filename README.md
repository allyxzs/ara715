![demonstração](assets/demo.gif)

# 📻 ARA 715 — Logs Inteligentes

<img src="assets/logo.svg" width="96" alt="logo do ARA 715">

> Cada erro repetido vira uma pilha de fichas na mesma frequência.

Ferramenta **local e privada** da família ARA (Engenharia & Qualidade): roda na sua máquina, só com a biblioteca padrão de Go, sem nuvem, sem CDN e sem mandar dado nenhum para fora.

## O que faz

Lê logs em texto (`timestamp NIVEL servico mensagem`), **mascara segredos e e-mails antes de qualquer coisa**, normaliza valores variáveis (números, IPs, UUIDs, textos entre aspas) para formar o *template* de cada mensagem e agrupa repetições por impressão digital SHA-256. Para cada grupo aponta a **causa provável** e a **ação sugerida** (timeout, conexão recusada, disco cheio, token expirado, deadlock, rate limit, TLS…), além da taxa de erro e do minuto de pico.

## Demonstração (valores conferidos)

```
📻 ARA 715 Logs Inteligentes — 15 linhas, 10 grupos, taxa de erro 60.0%
Pico: 4 erros em 2026-12-15 04:01
 1. [ERROR] api ×5  timeout ao chamar pagamentos apos <n> pedido <n>
    causa: Dependência lenta ou rede congestionada (timeout)
 2. [ERROR] worker ×2  connection refused ao conectar em <ip>
```

![print da interface](assets/print.png)

![gráfico gerado pelo próprio agente](assets/grafico.svg)

## Como rodar

```sh
./bin/ara715 demo                    # demonstração determinística offline
./bin/ara715 analisar exemplo/app.log
cat app.log | ./bin/ara715 analisar - --json
./bin/ara715 grafico assets/grafico.svg
./bin/ara715 serve                   # http://127.0.0.1:7150
```

## Interface web

`./bin/ara715 serve` abre em `http://127.0.0.1:7150` (só localhost) — uma **sala de escuta de rádio**: mostrador com dial e escala de frequências, pilhas de fichas de papel (uma por grupo, levemente tortas como fichas de verdade) e o botão *Sintonizar*.

## API JSON

`GET /api/health` · `GET /api/demo` · `POST /api/analisar` com `{"texto": "<log>"}` (ou texto puro)

## Testes

```sh
make test   # 9 testes Go (`go vet` + `go test ./...`): normalização, mascaramento, parse, agrupamento da demo, causas, gráfico determinístico e servidor (health/demo/analisar).
make check  # testes + demo + gráfico byte a byte
```

## Privacidade

Tudo acontece localmente: nenhum arquivo, log ou consulta sai da máquina, e o servidor escuta apenas em `127.0.0.1:7150`.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
