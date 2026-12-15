package main

// Demo determinística e offline: log fictício fixo (mesmo de exemplo/app.log).
const logDemo = `2026-12-15T04:00:01Z INFO api servidor ouvindo na porta 7150
2026-12-15T04:00:12Z INFO api GET /pedidos 200 em 42ms
2026-12-15T04:01:03Z ERROR api timeout ao chamar pagamentos apos 3000ms pedido 8812
2026-12-15T04:01:20Z ERROR api timeout ao chamar pagamentos apos 3100ms pedido 8819
2026-12-15T04:01:44Z ERROR api timeout ao chamar pagamentos apos 2950ms pedido 8825
2026-12-15T04:01:59Z ERROR api timeout ao chamar pagamentos apos 3200ms pedido 8831
2026-12-15T04:02:10Z WARN fila fila de emails com 1200 mensagens acumuladas
2026-12-15T04:02:31Z ERROR worker connection refused ao conectar em 10.0.0.8:5432
2026-12-15T04:02:47Z ERROR worker connection refused ao conectar em 10.0.0.9:5432
2026-12-15T04:03:05Z ERROR api token expirado para usuario ana@exemplo.com token=segredo123
2026-12-15T04:03:19Z INFO api GET /saude 200 em 3ms
2026-12-15T04:03:40Z WARN api rate limit 429 do provedor de cep
2026-12-15T04:04:02Z ERROR api timeout ao chamar pagamentos apos 3050ms pedido 8840
2026-12-15T04:04:15Z INFO worker lote 77 concluido em 900ms
2026-12-15T04:04:30Z FATAL worker no space left on device ao gravar relatorio
`

func Demo() Resumo { return Analisar(logDemo) }
