package main

// Trilingual page (EN default, PT, ES).
const Page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1388 — Historic Cities Explorer</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#ff2ea633,transparent),radial-gradient(800px 500px at 110% 110%,#8b5cf633,transparent),#140714;color:#fff0f8}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fff0f8;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ff2ea6,#8b5cf6);color:#101418}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#d8b4cc;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px}
.map{position:relative;height:350px;border-radius:24px;background:radial-gradient(500px 260px at 70% 20%,rgba(255,255,255,.09),transparent),rgba(255,255,255,.04);border:1px solid rgba(255,255,255,.16);overflow:hidden}.map svg{position:absolute;inset:0;width:100%;height:100%}.pin{position:absolute;transform:translate(-50%,-50%);text-align:center}.pin i{display:block;width:18px;height:18px;margin:auto;border-radius:50%;background:#ff2ea6;box-shadow:0 0 18px #ff2ea6;border:2px solid #fff}.pin span{font-size:12px;color:#fff0f8;text-shadow:0 1px 6px #000}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;cursor:pointer;border:1px solid transparent}
.row.sel{border-color:#ff2ea6}.row .bar{flex:1 1 160px;height:10px;border-radius:99px;background:rgba(255,255,255,.15);align-self:center;overflow:hidden}.row .bar i{display:block;height:100%;background:linear-gradient(90deg,#ff2ea6,#8b5cf6)}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.35);color:#fff0f8;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#ff2ea6,#8b5cf6);color:#101418;cursor:pointer;margin-top:12px}
.note{color:#d8b4cc;font-size:14px;line-height:1.55;margin-top:16px}ul{line-height:1.7}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1388</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2><div id="hero"></div>
<h3 id="selname">–</h3><ul id="actions"></ul></section>
<section class="card"><h2 data-i18n="ranking"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Historic Cities Explorer", "subtitle": "A discreet neon landmark map: curiosity scores, hidden connections and a walking route — private and offline.", "hero": "Landmark map", "ranking": "Landmarks by curiosity", "try": "Explore your landmarks", "tryhint": "Paste JSON like the example ({\"places\":[...]}) with x/y on a 0–100 grid.", "run": "Explore", "score": "curiosity", "ok": "Map updated.", "err": "Invalid JSON or places.", "hidden_gem": "hidden gem", "notable": "notable", "classic": "classic", "visit_early": "Visit early, before the crowds", "follow_theme": "Follow its theme thread to linked landmarks", "read_plaque": "Read the plaque and note one curiosity", "photo_detail": "Photograph one architectural detail", "ask_local": "Ask a local for the unofficial story", "start_here": "Start the walking route here", "limits": "Honest limits: a local exploration aid based on coordinates you provide (abstract 0–100 grid, not real geolocation). It does not replace official guides, maps or heritage authorities; respect access rules at each site."}, "pt": {"title": "Explorador de Cidades Históricas", "subtitle": "Um mapa de marcos em neon discreto: notas de curiosidade, conexões escondidas e rota a pé — privado e offline.", "hero": "Mapa de marcos", "ranking": "Marcos por curiosidade", "try": "Explore seus marcos", "tryhint": "Cole JSON como o exemplo ({\"places\":[...]}) com x/y numa grade 0–100.", "run": "Explorar", "score": "curiosidade", "ok": "Mapa atualizado.", "err": "JSON ou marcos inválidos.", "hidden_gem": "tesouro escondido", "notable": "notável", "classic": "clássico", "visit_early": "Visite cedo, antes do movimento", "follow_theme": "Siga o fio do tema até os marcos ligados", "read_plaque": "Leia a placa e anote uma curiosidade", "photo_detail": "Fotografe um detalhe arquitetônico", "ask_local": "Pergunte a um morador a história não oficial", "start_here": "Comece a rota a pé aqui", "limits": "Limites honestos: ajuda local de exploração a partir de coordenadas que você fornece (grade abstrata 0–100, não geolocalização real). Não substitui guias, mapas ou órgãos oficiais de patrimônio; respeite as regras de acesso de cada local."}, "es": {"title": "Explorador de Ciudades Históricas", "subtitle": "Un mapa de hitos en neón discreto: notas de curiosidad, conexiones escondidas y ruta a pie — privado y sin conexión.", "hero": "Mapa de hitos", "ranking": "Hitos por curiosidad", "try": "Explora tus hitos", "tryhint": "Pega JSON como el ejemplo ({\"places\":[...]}) con x/y en una cuadrícula 0–100.", "run": "Explorar", "score": "curiosidad", "ok": "Mapa actualizado.", "err": "JSON o hitos no válidos.", "hidden_gem": "tesoro escondido", "notable": "notable", "classic": "clásico", "visit_early": "Visita temprano, antes de la multitud", "follow_theme": "Sigue el hilo del tema hasta los hitos conectados", "read_plaque": "Lee la placa y anota una curiosidad", "photo_detail": "Fotografía un detalle arquitectónico", "ask_local": "Pregunta a un vecino la historia no oficial", "start_here": "Empieza aquí la ruta a pie", "limits": "Límites honestos: ayuda local de exploración a partir de coordenadas que aportas (cuadrícula abstracta 0–100, no geolocalización real). No sustituye a guías, mapas ni organismos oficiales de patrimonio; respeta las reglas de acceso de cada sitio."}};
let lang=localStorage.getItem("ara1388-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang];
 const lines=data.connections.map(c=>{const A=data.items.find(i=>i.name===c[0]),B=data.items.find(i=>i.name===c[1]);return A&&B?'<line x1="'+A.x+'" y1="'+(100-A.y)+'" x2="'+B.x+'" y2="'+(100-B.y)+'" stroke="#ff2ea6" stroke-opacity=".45" stroke-width=".7" stroke-dasharray="2 1.6"/>':''}).join('');document.getElementById('hero').innerHTML='<div class="map"><svg viewBox="0 0 100 100" preserveAspectRatio="none">'+lines+'</svg>'+data.items.map(r=>'<div class="pin" style="left:'+r.x+'%;top:'+(100-r.y)+'%" title="'+r.name+'"><i></i><span>'+r.name+'</span></div>').join('')+'</div>';
 document.getElementById("selname").textContent=data.items[sel].name;
 document.getElementById("actions").innerHTML=data.items[sel].actions.map(x=>"<li>"+t[x]+"</li>").join("");
 document.getElementById("rows").innerHTML=data.items.map((r,i)=>'<div class="row'+(i===sel?" sel":"")+'" data-i="'+i+'"><strong>'+r.name+'</strong><span class="bar"><i style="width:'+Math.min(100,r.score)+'%"></i></span><span>'+t.score+' '+r.score.toFixed(1)+' · '+t[r.level]+' · '+r.detail+'</span></div>').join("");
 document.querySelectorAll("[data-i]").forEach(e=>e.onclick=()=>{sel=+e.dataset.i;render();});}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1388-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/explore",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"places": [{"name": "Old Customs House", "century": 18, "theme": "trade", "x": 18, "y": 72}, {"name": "Hilltop Chapel", "century": 17, "theme": "faith", "x": 72, "y": 18}, {"name": "Aqueduct Arches", "century": 18, "theme": "water", "x": 44, "y": 40}, {"name": "Foundry Chimney", "century": 19, "theme": "industry", "x": 82, "y": 64}, {"name": "Market Cross", "century": 18, "theme": "trade", "x": 30, "y": 58}, {"name": "Lighthouse Steps", "century": 19, "theme": "sea", "x": 10, "y": 22}]},null,2);
apply();
</script></body></html>
`
