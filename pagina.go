// pagina.go — UI verde escuro calmo: anel de equilíbrio, barras da
// semana, linha do tempo das pausas programadas. Sem neon agressivo.
package main

import (
	"encoding/json"
	"strings"
)

func paginaHTML(demo Resultado) string {
	dados, _ := json.Marshal(demo)
	dadosSeguros := strings.ReplaceAll(string(dados), "<", "\\u003c")
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 291 — Desintoxicação Digital</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,'Segoe UI',sans-serif;color:#e7f6ec;
background:radial-gradient(900px 520px at 12% -10%,#14532d 0,transparent 55%),
radial-gradient(720px 460px at 105% 110%,#0c3520 0,transparent 52%),#0a1f14;min-height:100vh}
header{max-width:1100px;margin:0 auto;padding:26px 20px 4px;display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{margin:0;font-size:30px}h1 .n{color:#4ade80}.sub{color:#86a98f;margin:4px 0 0}
nav{display:flex;gap:8px;background:rgba(255,255,255,.05);border:1px solid rgba(74,222,128,.3);
border-radius:999px;padding:5px;backdrop-filter:blur(10px)}
nav button{border:0;background:transparent;color:#cdeeda;font:inherit;padding:7px 16px;border-radius:999px;cursor:pointer}
nav button.ativo{background:linear-gradient(120deg,#15803d,#4ade80);color:#052e16;font-weight:700}
main{max-width:1100px;margin:0 auto;padding:18px 20px 42px;display:grid;grid-template-columns:320px 1fr;gap:18px}
@media(max-width:860px){main{grid-template-columns:1fr}}
.painel{background:rgba(255,255,255,.045);border:1px solid rgba(74,222,128,.25);border-radius:24px;
padding:20px;backdrop-filter:blur(12px);box-shadow:0 18px 42px rgba(0,0,0,.45)}
.anel{width:210px;height:210px;margin:8px auto;border-radius:50%;display:flex;align-items:center;justify-content:center}
.anel .miolo{width:158px;height:158px;border-radius:50%;background:#0a1f14;display:flex;flex-direction:column;
align-items:center;justify-content:center;text-align:center}
.anel .valor{font-size:56px;font-weight:800;color:#4ade80;line-height:1}
.anel .rotulo{color:#86a98f;font-size:13px;letter-spacing:1px;text-transform:uppercase}
.semana{display:flex;align-items:flex-end;gap:12px;height:210px;border-bottom:2px solid rgba(74,222,128,.35);
padding:0 4px;position:relative}
.dia{flex:1;display:flex;flex-direction:column;align-items:center;justify-content:flex-end;height:100%}
.dia .coluna{width:100%;max-width:64px;border-radius:12px 12px 4px 4px;
background:linear-gradient(180deg,#4ade80,#15803d);transition:height .6s}
.dia.acima .coluna{background:linear-gradient(180deg,#facc15,#a16207)}
.dia .tempo{font-size:13px;color:#d9f99d;margin-bottom:6px;font-weight:700}
.rotulos{display:flex;gap:12px;padding:8px 4px 0}.rotulos span{flex:1;text-align:center;color:#86a98f}
.linha{margin:0 0 12px}.linha .topo{display:flex;justify-content:space-between;color:#cdeeda}
.trilho{height:13px;border-radius:999px;background:#123524;overflow:hidden;margin-top:5px}
.barra{height:100%;border-radius:999px;background:linear-gradient(90deg,#15803d,#4ade80)}
.pausas{list-style:none;margin:0;padding:0 0 0 18px;border-left:3px solid rgba(74,222,128,.4)}
.pausas li{position:relative;padding:0 0 16px 14px}
.pausas li::before{content:"";position:absolute;left:-27px;top:3px;width:15px;height:15px;border-radius:50%;
background:#4ade80;box-shadow:0 0 14px rgba(74,222,128,.6)}
.pausas .quando{font-weight:700;color:#d9f99d}
.chip{display:inline-block;background:rgba(74,222,128,.14);border:1px solid rgba(74,222,128,.35);
border-radius:999px;padding:2px 12px;font-size:13px;margin:0 6px 6px 0}
textarea{width:100%;min-height:160px;background:#06170d;color:#e7f6ec;border:1px solid rgba(74,222,128,.4);
border-radius:14px;padding:12px;font-family:ui-monospace,monospace;font-size:12px}
button.acao{background:linear-gradient(120deg,#15803d,#4ade80);border:0;color:#052e16;font-weight:700;
border-radius:999px;padding:10px 22px;font:inherit;cursor:pointer}
.nota{color:#86a98f;font-size:13px;line-height:1.55}.oculto{display:none}
</style></head><body>
<header><div><h1><span class="n">ARA 291</span> · Desintoxicação Digital</h1>
<p class="sub">Pausas, limites e uso consciente das telas — local, em 127.0.0.1:2910</p></div>
<nav><button data-aba="semana" class="ativo">Semana</button><button data-aba="pausas">Pausas</button><button data-aba="analisar">Analisar</button></nav></header>
<main>
<section class="painel"><div class="anel" id="anel"><div class="miolo">
<div class="valor" id="equilibrio">–</div><div class="rotulo">equilíbrio</div></div></div>
<p style="text-align:center"><b id="pessoa"></b><br><span class="nota" id="resumo"></span></p>
<p style="text-align:center" id="chips"></p>
<p class="nota" id="ressalva"></p></section>
<div>
<section class="painel" id="aba-semana"><h2 style="margin-top:0">Tempo de tela por dia</h2>
<div class="semana" id="semana"></div><div class="rotulos" id="rotulos"></div>
<h2 style="margin-top:24px">Por categoria</h2><div id="categorias"></div>
<h2 style="margin-top:24px">Recomendações</h2><div id="recomendacoes"></div></section>
<section class="painel oculto" id="aba-pausas"><h2 style="margin-top:0">Pausas programadas</h2>
<ul class="pausas" id="pausas"></ul>
<p class="nota">Pausa boa é pausa com hora e lugar: programe no relógio
do aparelho e deixe a tela em outro cômodo.</p></section>
<section class="painel oculto" id="aba-analisar"><h2 style="margin-top:0">Analisar outra semana</h2>
<p class="nota">Cole JSON com <code>pessoa</code>, <code>metaMinutos</code> e
<code>dias</code> (rotulo + usos com app, categoria, minutos, notificacoes,
aberturas). Nada é coletado: só o que você colar, analisado localmente;
segredos são mascarados (••••).</p>
<textarea id="entrada" aria-label="JSON de uso de tela"></textarea>
<p><button class="acao" id="rodar">Respirar e analisar</button></p><div id="erro"></div></section>
</div></main>
<script>
let dados=` + dadosSeguros + `;
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const horas=m=>Math.floor(m/60)+'h'+String(m%60).padStart(2,'0');
function mostrar(d){dados=d;
 document.getElementById('equilibrio').textContent=d.equilibrio;
 document.getElementById('anel').style.background=
  'conic-gradient(#4ade80 '+(d.equilibrio*3.6)+'deg,#123524 0)';
 document.getElementById('pessoa').textContent=d.pessoa;
 document.getElementById('resumo').textContent='média '+horas(d.mediaMinutos)+'/dia · nível '+d.nivel+
  ' · meta '+horas(d.metaMinutos)+'/dia · tendência '+d.tendencia;
 document.getElementById('chips').innerHTML=
  '<span class="chip">'+d.diasAcimaMeta+' de '+d.totalDias+' dias acima da meta</span>'+
  '<span class="chip">'+d.notificacoesDia+' notificações/dia</span>'+
  '<span class="chip">'+d.aberturasDia+' aberturas/dia</span>';
 document.getElementById('ressalva').textContent=d.ressalva;
 const max=Math.max(d.metaMinutos,...d.dias.map(x=>x.minutos));
 document.getElementById('semana').innerHTML=d.dias.map(x=>
  '<div class="dia'+(x.acimaMeta?' acima':'')+'"><div class="tempo">'+horas(x.minutos)+'</div>'+
  '<div class="coluna" style="height:'+Math.max(4,x.minutos/max*78)+'%"></div></div>').join('');
 document.getElementById('rotulos').innerHTML=d.dias.map(x=>'<span>'+esc(x.rotulo)+'</span>').join('');
 document.getElementById('categorias').innerHTML=d.categorias.map(c=>
  '<div class="linha"><div class="topo"><span>'+esc(c.categoria)+'</span><b>'+horas(c.minutos)+' · '+c.percentual+'%</b></div>'+
  '<div class="trilho"><div class="barra" style="width:'+c.percentual+'%"></div></div></div>').join('');
 document.getElementById('recomendacoes').innerHTML=d.recomendacoes.map(r=>'<p>• '+esc(r)+'</p>').join('');
 document.getElementById('pausas').innerHTML=d.pausas.map(p=>
  '<li><span class="quando">'+esc(p.quando)+'</span> · '+esc(p.duracao)+'<br>'+esc(p.ideia)+'</li>').join('');
}
mostrar(dados);
document.querySelectorAll('nav button').forEach(b=>b.onclick=()=>{
 document.querySelectorAll('nav button').forEach(x=>x.classList.toggle('ativo',x===b));
 ['semana','pausas','analisar'].forEach(a=>
  document.getElementById('aba-'+a).classList.toggle('oculto',a!==b.dataset.aba));});
document.getElementById('rodar').onclick=async()=>{
 const r=await fetch('/api/analisar',{method:'POST',headers:{'content-type':'application/json'},
  body:document.getElementById('entrada').value});
 const d=await r.json();
 if(d.erro){document.getElementById('erro').innerHTML='<p class="nota">⚠ '+esc(d.erro)+'</p>';return;}
 document.getElementById('erro').innerHTML='';mostrar(d.resultado);
 document.querySelector('nav button').click();};
</script></body></html>`
}
