package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1072 — Road Atlas</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 85% -10%,#123a6e,transparent),radial-gradient(760px 520px at -10% 115%,#0a2a52,transparent),#050b16;color:#eaf3ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.15);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#cfe4ff;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#4da3ff,#38bdf8);color:#03182e}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#9dbfdd;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.38);margin-top:18px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:20px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:32px;display:block;color:#fff}.kpi span{color:#9dbfdd;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.kpi em{color:#4da3ff;font-style:normal;font-size:15px}
#schematic{width:100%;height:auto;display:block}
.filters{display:flex;flex-wrap:wrap;gap:12px;align-items:end}
.filters label{display:flex;flex-direction:column;gap:6px;color:#9dbfdd;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
select,input{border-radius:999px;border:1px solid rgba(255,255,255,.22);background:#071426;color:#eaf3ff;padding:10px 16px;font-size:15px;min-width:0}
.bar-row{display:grid;grid-template-columns:minmax(110px,170px) 1fr auto;gap:12px;align-items:center;margin-top:10px}
.bar{height:18px;border-radius:999px;background:rgba(255,255,255,.09);overflow:hidden}
.bar i{display:block;height:100%;border-radius:999px;background:linear-gradient(90deg,#2563eb,#4da3ff,#38bdf8)}
.row{display:flex;flex-wrap:wrap;gap:10px 16px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.055);margin-top:10px;border-left:6px solid #4da3ff}
.tag{display:inline-block;border-radius:999px;padding:3px 11px;background:rgba(77,163,255,.16);color:#bcd9ff;font-size:13px;font-weight:700}
.mut{color:#9dbfdd}.note{color:#8fb0d4;font-size:14px;line-height:1.55;margin-top:14px}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#040d1a;color:#eaf3ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#4da3ff,#38bdf8);color:#03182e;cursor:pointer;margin-top:12px}
.legend{display:flex;flex-wrap:wrap;gap:8px 18px;margin-top:10px;color:#bcd9ff;font-size:14px}
.dot{display:inline-block;width:12px;height:12px;border-radius:50%;margin-right:6px;vertical-align:-1px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1072 · 127.0.0.1:10720</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="kpis">
<div class="kpi"><span data-i18n="covered"></span><b><span id="k-covered">–</span><em> km</em></b></div>
<div class="kpi"><span data-i18n="coverage"></span><b><span id="k-coverage">–</span><em>%</em></b></div>
<div class="kpi"><span data-i18n="segments"></span><b id="k-segments">–</b></div>
<div class="kpi"><span data-i18n="highways"></span><b id="k-highways">–</b></div>
<div class="kpi"><span data-i18n="gaps"></span><b id="k-gaps">–</b></div>
<div class="kpi"><span data-i18n="longest"></span><b style="font-size:22px" id="k-longest">–</b></div>
</div>
<section class="card"><h2 data-i18n="map"></h2><p class="note" data-i18n="maphint"></p>
<div id="mapbox"></div><div class="legend" id="legend"></div></section>
<section class="card"><h2 data-i18n="byregion"></h2><div id="regions"></div></section>
<section class="card"><h2 data-i18n="filters"></h2>
<div class="filters">
<label><span data-i18n="region"></span><select id="f-region"></select></label>
<label><span data-i18n="type"></span><select id="f-type"></select></label>
<label><span data-i18n="search"></span><input id="f-search" type="search"></label>
</div><p class="note" id="showing"></p><h2 data-i18n="places"></h2><div id="list"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Road Atlas",subtitle:"A schematic atlas of the road stretches and places you record — highways by region and state, covered kilometres, gaps and pavement, all on your machine.",map:"Schematic road map",maphint:"Each lane is a region; each line is a highway scaled by its own km range. Blocks are recorded stretches, dots are places, dashed amber is an uncovered gap. Schematic only — not geographic cartography.",covered:"Covered",coverage:"Coverage",segments:"Segments",highways:"Highways",gaps:"Gaps",longest:"Longest stretch",byregion:"Covered km by region",filters:"Filter the atlas",allregions:"All regions",alltypes:"All place types",search:"Search place or highway",showing:"Showing {n} of {total} segments",places:"Places along the roads",try:"Map your own stretches",tryhint:"Paste JSON like the example ({\"segments\":[...]}) and map it locally.",analyze:"Map it",limits:"Honest limits: this organizes road data you supply; it is not official cartography and does not replace official road agencies, signage or navigation. Always follow on-the-road signs and official guidance.",ok:"Atlas updated.",err:"Invalid JSON or segments.",region:"Region",state:"State",km:"km",type:"Place type",pavement:"Pavement",place:"Place",highway:"Highway",type_fuel:"fuel stop",type_toll:"toll",type_city:"city",type_lookout:"lookout",type_rest:"rest area",type_junction:"junction",pave_paved:"paved",pave_concrete:"concrete",pave_gravel:"gravel",pave_dirt:"dirt",reg_southeast:"Southeast",reg_south:"South",reg_northeast:"Northeast",reg_centralwest:"Central-West",reg_north:"North",gaplabel:"gap",uncovered:"uncovered"},
pt:{title:"Atlas de Estradas",subtitle:"Um atlas esquemático dos trechos e lugares de estrada que você registra — rodovias por região e estado, quilômetros cobertos, lacunas e pavimento, tudo na sua máquina.",map:"Mapa esquemático de rodovias",maphint:"Cada faixa é uma região; cada linha é uma rodovia em escala pela sua própria faixa de km. Blocos são trechos registrados, pontos são lugares, âmbar tracejado é lacuna sem cobertura. Apenas esquemático — não é cartografia geográfica.",covered:"Cobertos",coverage:"Cobertura",segments:"Trechos",highways:"Rodovias",gaps:"Lacunas",longest:"Trecho mais longo",byregion:"Km cobertos por região",filters:"Filtre o atlas",allregions:"Todas as regiões",alltypes:"Todos os tipos de lugar",search:"Buscar lugar ou rodovia",showing:"Mostrando {n} de {total} trechos",places:"Lugares ao longo das estradas",try:"Mapeie seus próprios trechos",tryhint:"Cole JSON como o exemplo ({\"segments\":[...]}) e mapeie localmente.",analyze:"Mapear",limits:"Limites honestos: isto organiza dados de estradas que você fornece; não é cartografia oficial e não substitui órgãos rodoviários oficiais, sinalização ou navegação. Siga sempre a sinalização da via e as orientações oficiais.",ok:"Atlas atualizado.",err:"JSON ou trechos inválidos.",region:"Região",state:"Estado",km:"km",type:"Tipo de lugar",pavement:"Pavimento",place:"Lugar",highway:"Rodovia",type_fuel:"posto",type_toll:"pedágio",type_city:"cidade",type_lookout:"mirante",type_rest:"área de descanso",type_junction:"entroncamento",pave_paved:"asfalto",pave_concrete:"concreto",pave_gravel:"cascalho",pave_dirt:"terra",reg_southeast:"Sudeste",reg_south:"Sul",reg_northeast:"Nordeste",reg_centralwest:"Centro-Oeste",reg_north:"Norte",gaplabel:"lacuna",uncovered:"sem cobertura"},
es:{title:"Atlas de Carreteras",subtitle:"Un atlas esquemático de los tramos y lugares de carretera que registras — autopistas por región y estado, kilómetros cubiertos, huecos y pavimento, todo en tu máquina.",map:"Mapa esquemático de carreteras",maphint:"Cada banda es una región; cada línea es una carretera a escala por su propio rango de km. Los bloques son tramos registrados, los puntos son lugares, el ámbar discontinuo es un hueco sin cobertura. Solo esquemático — no es cartografía geográfica.",covered:"Cubiertos",coverage:"Cobertura",segments:"Tramos",highways:"Carreteras",gaps:"Huecos",longest:"Tramo más largo",byregion:"Km cubiertos por región",filters:"Filtra el atlas",allregions:"Todas las regiones",alltypes:"Todos los tipos de lugar",search:"Buscar lugar o carretera",showing:"Mostrando {n} de {total} tramos",places:"Lugares a lo largo de las carreteras",try:"Mapea tus propios tramos",tryhint:"Pega JSON como el ejemplo ({\"segments\":[...]}) y mapéalo localmente.",analyze:"Mapear",limits:"Límites honestos: esto organiza datos de carreteras que tú aportas; no es cartografía oficial y no sustituye a los organismos viales oficiales, la señalización ni la navegación. Sigue siempre las señales de la vía y las indicaciones oficiales.",ok:"Atlas actualizado.",err:"JSON o tramos no válidos.",region:"Región",state:"Estado",km:"km",type:"Tipo de lugar",pavement:"Pavimento",place:"Lugar",highway:"Carretera",type_fuel:"gasolinera",type_toll:"peaje",type_city:"ciudad",type_lookout:"mirador",type_rest:"área de descanso",type_junction:"cruce",pave_paved:"asfalto",pave_concrete:"hormigón",pave_gravel:"grava",pave_dirt:"tierra",reg_southeast:"Sudeste",reg_south:"Sur",reg_northeast:"Nordeste",reg_centralwest:"Centro-Oeste",reg_north:"Norte",gaplabel:"hueco",uncovered:"sin cobertura"}};
const TYPECOLOR={fuel:"#facc15",toll:"#fb923c",city:"#4da3ff",lookout:"#2dd4bf",rest:"#a78bfa",junction:"#f472b6"};
let lang=localStorage.getItem("ara1072-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const $=id=>document.getElementById(id);
const esc=s=>String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
const regName=r=>I18N[lang]["reg_"+r.toLowerCase().replace(/[^a-z]/g,"")]||r;
function filtered(){const rg=$("f-region").value,tp=$("f-type").value,q=$("f-search").value.trim().toLowerCase();
 return data.segments.filter(s=>(!rg||s.region===rg)&&(!tp||s.place_type===tp)&&(!q||(s.place+" "+s.highway+" "+s.state).toLowerCase().includes(q)));}
function renderMap(){const t=I18N[lang],segs=filtered();
 const span={};data.segments.forEach(s=>{const a=span[s.highway]||(span[s.highway]=[1e18,-1e18]);a[0]=Math.min(a[0],s.km_start);a[1]=Math.max(a[1],s.km_end);});
 const lanes=[];segs.forEach(s=>{let l=lanes.find(x=>x.region===s.region);if(!l){l={region:s.region,rows:[]};lanes.push(l);}
  let r=l.rows.find(x=>x.highway===s.highway);if(!r){r={highway:s.highway,segs:[]};l.rows.push(r);}r.segs.push(s);});
 const X0=120,X1=950;let y=8,out="";
 lanes.forEach(l=>{out+='<text x="16" y="'+(y+18)+'" font-size="17" font-weight="800" fill="#4da3ff">'+esc(regName(l.region))+'</text>';y+=30;
  l.rows.forEach(r=>{const a=span[r.highway],sc=v=>X0+(v-a[0])/Math.max(1,a[1]-a[0])*(X1-X0);
   out+='<text x="16" y="'+(y+22)+'" font-size="14" font-weight="700" fill="#cfe4ff">'+esc(r.highway)+'</text>';
   out+='<line x1="'+X0+'" y1="'+(y+16)+'" x2="'+X1+'" y2="'+(y+16)+'" stroke="rgba(255,255,255,.18)" stroke-width="3" stroke-linecap="round"/>';
   data.gaps.filter(g=>g.highway===r.highway).forEach(g=>{out+='<rect x="'+sc(g.from_km)+'" y="'+(y+8)+'" width="'+Math.max(4,sc(g.to_km)-sc(g.from_km))+'" height="16" rx="8" fill="rgba(251,191,36,.25)" stroke="#fbbf24" stroke-dasharray="5 4"><title>'+esc(t.gaplabel+" "+g.highway+" km "+g.from_km+"–"+g.to_km+" · "+g.length_km+" km "+t.uncovered)+'</title></rect>';});
   r.segs.forEach(s=>{const x1=sc(s.km_start),x2=sc(s.km_end),cx=(x1+x2)/2;
    out+='<rect x="'+x1+'" y="'+(y+7)+'" width="'+Math.max(6,x2-x1)+'" height="18" rx="9" fill="rgba(77,163,255,.45)" stroke="#4da3ff"><title>'+esc(s.place+" · "+s.state+" · km "+s.km_start+"–"+s.km_end)+'</title></rect>';
    out+='<circle cx="'+cx+'" cy="'+(y+16)+'" r="7" fill="'+TYPECOLOR[s.place_type]+'" stroke="#050b16" stroke-width="2"><title>'+esc(s.place+" · "+t["type_"+s.place_type])+'</title></circle>';
    out+='<text x="'+cx+'" y="'+(y+42)+'" font-size="11.5" text-anchor="middle" fill="#9dbfdd">'+esc(s.place)+'</text>';});
   out+='<text x="'+X0+'" y="'+(y+58)+'" font-size="10.5" fill="#6f93b8">km '+a[0]+'</text><text x="'+X1+'" y="'+(y+58)+'" font-size="10.5" text-anchor="end" fill="#6f93b8">km '+a[1]+'</text>';
   y+=66;});y+=8;});
 $("mapbox").innerHTML='<svg id="schematic" viewBox="0 0 980 '+Math.max(60,y)+'" role="img">'+out+'</svg>';
 $("legend").innerHTML=Object.keys(TYPECOLOR).map(k=>'<span><i class="dot" style="background:'+TYPECOLOR[k]+'"></i>'+esc(t["type_"+k])+'</span>').join("");
}
function render(){const d=data,t=I18N[lang];if(!d)return;
 $("k-covered").textContent=d.covered_km;$("k-coverage").textContent=d.coverage_pct;
 $("k-segments").textContent=d.count;$("k-highways").textContent=d.highways;$("k-gaps").textContent=d.gaps.length;
 $("k-longest").textContent=d.longest_place+" · "+d.longest_km+" km";
 const maxKm=Math.max(1,...d.by_region.map(g=>g.km));
 $("regions").innerHTML=d.by_region.map(g=>'<div class="bar-row"><span>'+esc(regName(g.name))+'</span><div class="bar"><i style="width:'+(g.km/maxKm*100)+'%"></i></div><strong>'+g.km+' km · '+g.segments+'</strong></div>').join("");
 const segs=filtered();
 $("showing").textContent=t.showing.replace("{n}",segs.length).replace("{total}",d.count);
 $("list").innerHTML=segs.map(s=>'<div class="row"><span><span class="tag">'+esc(s.highway)+'</span> <strong>'+esc(s.place)+'</strong> <span class="mut">'+esc(regName(s.region))+' · '+esc(s.state)+'</span></span><span class="mut">km '+s.km_start+'–'+s.km_end+' · '+s.length_km+' km · '+esc(t["type_"+s.place_type])+' · '+esc(t["pave_"+s.pavement])+'</span></div>').join("");
 renderMap();}
function buildFilters(){const t=I18N[lang],rv=$("f-region").value,tv=$("f-type").value;
 const regs=[...new Set(data.segments.map(s=>s.region))];
 $("f-region").innerHTML='<option value="">'+esc(t.allregions)+'</option>'+regs.map(r=>'<option value="'+esc(r)+'">'+esc(regName(r))+'</option>').join("");
 $("f-type").innerHTML='<option value="">'+esc(t.alltypes)+'</option>'+Object.keys(TYPECOLOR).map(k=>'<option value="'+k+'">'+esc(t["type_"+k])+'</option>').join("");
 $("f-region").value=rv;$("f-type").value=tv;}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data){buildFilters();render();}}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1072-lang",lang);apply();});
["f-region","f-type"].forEach(id=>$(id).onchange=render);
$("f-search").oninput=render;
$("run").onclick=async()=>{try{const r=await fetch("/api/atlas",{method:"POST",headers:{"Content-Type":"application/json"},body:$("input").value});
 if(!r.ok)throw 0;data=await r.json();buildFilters();render();$("msg").textContent=I18N[lang].ok;}
 catch(e){$("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
$("input").value=JSON.stringify({"segments":[{"highway":"ROD-101","region":"Southeast","state":"SP","km_start":0,"km_end":84,"place":"Porto Azul","place_type":"city","pavement":"paved"}]},null,2);
apply();
</script></body></html>`
