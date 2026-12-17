package main
func Pagina() string { return `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1196</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:#1c0713;color:#f4f4f8}
.wrap{max-width:1080px;margin:auto;padding:22px} .hero{border-radius:28px;padding:30px;background:repeating-linear-gradient(90deg,#2a0a1c 0 46px,#3d0f29 46px 92px),linear-gradient(#1c0713,#1c0713);border:1px solid #e0457b66;backdrop-filter:blur(8px)}
h1{font-size:clamp(28px,5vw,52px);margin:8px 0} .sub{opacity:.88;max-width:720px}
.pills{display:flex;gap:8px;flex-wrap:wrap;align-items:center} button{border:1px solid #e0457b;background:#ffffff14;color:#fff;border-radius:999px;padding:8px 16px;cursor:pointer}
button.on{background:#e0457b;color:#111;font-weight:700} .warn{background:#7f1d1d;border:1px solid #f87171;border-radius:16px;padding:14px 16px;margin:16px 0;font-weight:600}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:14px;margin:16px 0}
.card{background:#ffffff12;border:1px solid #ffffff26;border-radius:22px;padding:18px;backdrop-filter:blur(8px)}
.big{font-size:56px;font-weight:800;color:#e0457b} .item{display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap;padding:12px 0;border-bottom:1px solid #ffffff1f}
.bar{height:10px;background:#ffffff1f;border-radius:99px;overflow:hidden;flex:1 1 160px} .bar i{display:block;height:100%;background:linear-gradient(90deg,#8e2453,#e0457b)}
.st-ok{color:#4ade80}.st-attention{color:#facc15}.st-critical{color:#f87171} footer{opacity:.75;margin:22px 0}
</style></head><body><div class="wrap">
<div class="pills"><span data-i18n="lang"></span><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div>
<section class="hero"><div data-i18n="hero"></div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<button id="run" data-i18n="run"></button></section>
<div class="warn" data-i18n="warning"></div>
<div class="grid"><div class="card"><div data-i18n="score"></div><div class="big" id="score">–</div></div>
<div class="card"><div data-i18n="total"></div><div class="big" id="total">–</div></div>
<div class="card"><div data-i18n="alerts"></div><div class="big" id="alerts">–</div></div></div>
<div class="card"><h2 data-i18n="items"></h2><div id="list"></div><p data-i18n="note"></p></div>
<footer data-i18n="footer"></footer></div>
<script id="i18n-data" type="application/json">{"en": {"title": "ARA 1196 — First Aid Guide", "subtitle": "plain-language scenario guide with steps, don'ts and when to call emergency services", "warning": "STRONG DISCLAIMER: This tool does NOT replace emergency services or medical care. In an emergency, call your local emergency number immediately and follow professional guidance.", "score": "Readiness score", "total": "Items", "alerts": "Alerts", "ok": "OK", "attention": "Attention", "critical": "Critical", "run": "Refresh demo", "items": "Demo items", "footer": "Local and private · 127.0.0.1 only · no cloud, no telemetry", "hero": "Calm, prepared, local.", "note": "Fictional demo data (2026-12-17). Your real data stays on this machine.", "lang": "Language"}, "pt": {"title": "ARA 1196 — Guia de Primeiros Socorros", "subtitle": "guia de cenários em linguagem simples, com passos, o que não fazer e quando chamar emergência", "warning": "RESSALVA FORTE: Esta ferramenta NÃO substitui serviço de emergência nem atendimento médico. Em emergência, ligue imediatamente para o serviço de emergência local e siga orientação profissional.", "score": "Índice de prontidão", "total": "Itens", "alerts": "Alertas", "ok": "OK", "attention": "Atenção", "critical": "Crítico", "run": "Atualizar demo", "items": "Itens da demo", "footer": "Local e privado · só 127.0.0.1 · sem nuvem, sem telemetria", "hero": "Calma, preparo, local.", "note": "Dados fictícios da demo (2026-12-17). Seus dados reais ficam nesta máquina.", "lang": "Idioma"}, "es": {"title": "ARA 1196 — Guía de Primeros Auxilios", "subtitle": "guía de escenarios en lenguaje simple, con pasos, qué no hacer y cuándo llamar a emergencias", "warning": "ADVERTENCIA FUERTE: Esta herramienta NO sustituye a los servicios de emergencia ni la atención médica. En una emergencia, llame de inmediato al servicio de emergencia local y siga la orientación profesional.", "score": "Índice de preparación", "total": "Elementos", "alerts": "Alertas", "ok": "OK", "attention": "Atención", "critical": "Crítico", "run": "Actualizar demo", "items": "Elementos de la demo", "footer": "Local y privado · solo 127.0.0.1 · sin nube, sin telemetría", "hero": "Calma, preparación, local.", "note": "Datos ficticios de la demo (2026-12-17). Sus datos reales quedan en esta máquina.", "lang": "Idioma"}}</script>
<script>
const D=JSON.parse(document.getElementById("i18n-data").textContent);let lang=localStorage.getItem("ara1196-lang") || "en";let data=null;
function apply(l){lang=D[l]?l:"en";localStorage.setItem("ara1196-lang",lang);document.documentElement.lang=lang==="pt"?"pt-BR":lang;
document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=D[lang][e.dataset.i18n]||"");
document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));render();}
function render(){if(!data)return;score.textContent=data.score+"%";total.textContent=data.total;alerts.textContent=data.alerts;
list.innerHTML=data.items.map(i=>'<div class="item"><b>'+i.name+'</b><span class="bar"><i style="width:'+i.value+'%"></i></span><span class="st-'+i.status+'">'+(D[lang][i.status]||i.status)+'</span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>apply(b.dataset.lang));
async function load(){data=await(await fetch("/api/demo")).json();render();} run.onclick=load; apply(lang); load();
</script></body></html>` }
