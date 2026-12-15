package main

func pagina() string {
	return `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 715 · Logs Inteligentes</title><style>
*{box-sizing:border-box}body{margin:0;background:#0b1714;color:#e8e2c8;font-family:Georgia,serif}
.sala{max-width:1060px;margin:0 auto;padding:26px 18px 50px}
.mesa{background:linear-gradient(160deg,#27443c,#162b26);border:6px solid #3a2a1a;border-radius:18px;padding:22px;box-shadow:0 18px 40px #0009}
h1{margin:0;font-size:30px;letter-spacing:.04em;color:#f4e9c8} .sub{color:#b9c9b4;font-style:italic}
.mostrador{display:flex;gap:18px;align-items:center;background:#0e201b;border:2px solid #c9a94e;border-radius:12px;padding:14px;margin:16px 0}
.dial{width:128px;height:128px;border-radius:50%;flex:none;background:radial-gradient(circle,#f4e9c8 0 58%,#c9a94e 59% 64%,#24382f 65%);position:relative}
.dial i{position:absolute;left:50%;top:50%;width:4px;height:52px;background:#c0392b;transform-origin:50% 0;transform:rotate(38deg)}
.dial b{position:absolute;inset:0;display:grid;place-items:center;color:#24382f;font-family:monospace}
.escala{flex:1;font-family:monospace;color:#9fd8b4}.escala div{border-bottom:1px dashed #3f6b58;padding:3px 0;display:flex;justify-content:space-between}
textarea{width:100%;min-height:130px;background:#f7efcf;color:#26332b;border:2px solid #c9a94e;border-radius:8px;padding:12px;font-family:monospace}
button{background:#c0392b;color:#fff;border:0;border-radius:999px;padding:11px 22px;font-size:16px;cursor:pointer;margin:12px 8px 0 0}
button.sec{background:#c9a94e;color:#26332b}
.pilhas{display:grid;grid-template-columns:repeat(auto-fill,minmax(290px,1fr));gap:16px;margin-top:20px}
.ficha{background:#f7efcf;color:#26332b;border-radius:4px;padding:14px 16px;box-shadow:4px 5px 0 #0007;transform:rotate(-.6deg)}
.ficha:nth-child(even){transform:rotate(.7deg)}
.ficha h3{margin:0 0 6px;font-size:15px;font-family:monospace}.ficha p{margin:5px 0;font-size:14px}
.selo{display:inline-block;padding:2px 9px;border-radius:999px;color:#fff;font-family:monospace;font-size:12px}
.ERROR,.FATAL{background:#c0392b}.WARN{background:#b8860b}.INFO{background:#2e7d6b}.DEBUG{background:#666}
.total{float:right;font-size:30px;color:#c0392b;font-weight:bold}
footer{color:#8fa58f;font-size:13px;margin-top:22px}
</style></head><body><div class="sala"><div class="mesa">
<h1>📻 Sala de Escuta · ARA 715</h1><p class="sub">Logs Inteligentes — cada erro repetido vira uma pilha de fichas na mesma frequência. Segredos são mascarados antes de agrupar; nada sai desta máquina.</p>
<div class="mostrador"><div class="dial"><i></i><b>7150</b></div><div class="escala" id="escala"><div><span>sintonizando…</span></div></div></div>
<label for="log">Cole o log (ou use a demo) e sintonize:</label>
<textarea id="log" placeholder="2026-12-15T04:01:03Z ERROR api timeout apos 3000ms"></textarea>
<button onclick="sintonizar()">Sintonizar</button><button class="sec" onclick="demo()">Ouvir a demo</button>
<div class="pilhas" id="pilhas"></div>
<footer>Local e privado · 127.0.0.1:7150 · API: GET /api/demo · POST /api/analisar {"texto":"…"}</footer>
</div></div><script>
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
function mostrar(r){
 document.getElementById('escala').innerHTML=
  '<div><span>linhas</span><b>'+r.parseadas+'</b></div><div><span>grupos (frequências)</span><b>'+r.grupos.length+'</b></div>'+
  '<div><span>taxa de erro</span><b>'+r.taxa_erro_pct.toFixed(1)+'%</b></div><div><span>pico</span><b>'+(r.pico_minuto?r.pico_erros+' erros em '+esc(r.pico_minuto):'—')+'</b></div>';
 document.getElementById('pilhas').innerHTML=r.grupos.map(g=>
  '<article class="ficha"><span class="total">×'+g.total+'</span><span class="selo '+g.nivel+'">'+g.nivel+'</span> <b>'+esc(g.servico)+'</b>'+
  '<h3>'+esc(g.template)+'</h3><p><b>Causa provável:</b> '+esc(g.causa_provavel)+'</p><p><b>Ação:</b> '+esc(g.acao_sugerida)+'</p>'+
  '<p style="font-family:monospace;font-size:12px">freq '+g.impressao+' · ex.: '+esc(g.exemplo)+'</p></article>').join('');
}
async function demo(){const r=await fetch('/api/demo');mostrar(await r.json());}
async function sintonizar(){const t=document.getElementById('log').value.trim();if(!t)return demo();
 const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({texto:t})});mostrar(await r.json());}
demo();
</script></body></html>`
}
