package main

// Trilingual page (EN default, PT/ES selector, saved preference).
const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Gravity Assist Simulator · ARA 1424</title>
<style>
:root{--acc:#f472b6;--acc2:#a78bfa;--bg:#070b12;--card:rgba(255,255,255,.055);--line:rgba(255,255,255,.13);--txt:#f2f6fb;--mut:#9fb2c3}
*{box-sizing:border-box}body{margin:0;font-family:ui-rounded,system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,color-mix(in srgb,var(--acc) 26%,transparent),transparent 60%),radial-gradient(700px 480px at -10% 110%,color-mix(in srgb,var(--acc2) 18%,transparent),transparent 60%),var(--bg);color:var(--txt);min-height:100vh}
.wrap{max-width:1120px;margin:0 auto;padding:26px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.pill{background:var(--card);border:1px solid var(--line);border-radius:999px;padding:9px 16px;backdrop-filter:blur(10px);font-weight:700}
.pill b{color:var(--acc)}
.langs{display:flex;gap:6px;background:var(--card);border:1px solid var(--line);border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:var(--mut);font-weight:800;padding:7px 14px;border-radius:999px;cursor:pointer}
.langs button.on{background:var(--acc);color:#10131a}
h1{font-size:clamp(30px,5vw,52px);margin:26px 0 6px;letter-spacing:-.02em}
.sub{color:var(--mut);font-size:17px;max-width:720px;line-height:1.5}
.grid{display:grid;gap:18px;margin-top:26px}
.grid.tower{grid-template-columns:230px 1fr 1fr}.grid.board{grid-template-columns:1fr 1fr}.grid.stage{grid-template-columns:1fr 1.15fr}.grid.arc{grid-template-columns:1fr 1fr}
.heroWide{grid-column:1/-1;text-align:center}
.card{background:var(--card);border:1px solid var(--line);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
.card h2{margin:0 0 16px;font-size:15px;text-transform:uppercase;letter-spacing:.14em;color:var(--acc)}
.heroSvg{width:100%;height:auto;max-height:340px}
.grid.tower .heroSvg{max-height:420px}
.heroLab{text-align:center;color:var(--mut);font-weight:700;margin-top:8px}
label{display:block;color:var(--mut);font-size:13px;font-weight:700;margin:0 0 6px}
.field{margin-bottom:14px}
input{width:100%;background:rgba(0,0,0,.35);border:1px solid var(--line);border-radius:14px;color:var(--txt);padding:12px 14px;font-size:16px;font-variant-numeric:tabular-nums}
input:focus{outline:2px solid var(--acc);border-color:transparent}
.btns{display:flex;flex-wrap:wrap;gap:10px;margin-top:18px}
button.act{border:0;border-radius:999px;padding:13px 24px;font-weight:800;font-size:15px;cursor:pointer;background:linear-gradient(120deg,var(--acc),var(--acc2));color:#10131a}
button.ghost{background:transparent;color:var(--txt);border:1px solid var(--line)}
.big{font-size:clamp(38px,6vw,62px);font-weight:900;letter-spacing:-.03em;line-height:1}
.big small{font-size:18px;color:var(--acc);font-weight:800}
.verdict{display:inline-block;margin:14px 0 4px;padding:8px 16px;border-radius:999px;background:color-mix(in srgb,var(--acc) 20%,transparent);border:1px solid var(--acc);font-weight:800}
.row{display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap;padding:11px 2px;border-bottom:1px dashed var(--line)}
.row span{color:var(--mut)} .row b{font-variant-numeric:tabular-nums;text-align:right}
.note{margin-top:18px;color:var(--mut);line-height:1.55;background:rgba(0,0,0,.25);border:1px solid var(--line);border-radius:18px;padding:16px 18px}
.err{color:#fda4af;font-weight:700;min-height:20px;margin-top:10px}
footer{margin-top:26px;color:var(--mut);font-size:13px;text-align:center}
@media(max-width:820px){.grid.tower,.grid.board,.grid.stage,.grid.arc{grid-template-columns:1fr}}
</style></head><body><div class="wrap">
<header><div class="brand"><span class="pill">ARA <b>1424</b></span><span class="pill">127.0.0.1:14240</span></div>
<nav class="langs" aria-label="Language"><button data-lang="en" class="on">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<main class="grid stage">
<section class="card"><svg viewBox="0 0 520 300" class="heroSvg" aria-hidden="true"><circle cx="330" cy="170" r="52" fill="url(#pg)"/><defs><radialGradient id="pg"><stop offset="0" stop-color="#a78bfa"/><stop offset="1" stop-color="#f472b6"/></radialGradient></defs><circle cx="330" cy="170" r="74" fill="none" stroke="rgba(255,255,255,.3)" stroke-dasharray="4 7"/><path d="M20 40 C180 60 250 110 268 168 C286 226 380 250 505 235" fill="none" stroke="#f472b6" stroke-width="4" stroke-linecap="round"/><path d="M20 40 C180 60 250 110 268 168" fill="none" stroke="rgba(255,255,255,.35)" stroke-width="2" stroke-dasharray="3 8"/><circle cx="268" cy="168" r="8" fill="#fff"/><path d="M470 222l35 13-32 16z" fill="#a78bfa"/></svg><p class="heroLab" data-i18n="hero"></p></section>
<section class="card"><h2 data-i18n="inputs"></h2><div id="fields"></div>
<div class="btns"><button class="act" id="calc" data-i18n="calculate"></button><button class="act ghost" id="demo" data-i18n="demoBtn"></button></div>
<p class="err" id="err"></p></section>
<section class="card"><h2 data-i18n="results"></h2><div class="big" id="big">—</div>
<div><span class="verdict" id="verdict" hidden></span></div><div id="rows"></div>
<p class="note" data-i18n="note"></p></section>
</main><footer data-i18n="footer"></footer></div>
<script>
var I18N={"en":{"inputs":"Inputs","calculate":"Calculate","demoBtn":"Load demo","results":"Results","error":"Check the inputs: values must be positive and consistent.","footer":"Local-first · runs only on 127.0.0.1 · no telemetry · English / Português / Español","title":"Gravity Assist Simulator","subtitle":"Slingshot flybys: turning angle and free heliocentric delta-v.","hero":"Slingshot curve stage","note":"Patched-conic, planar, instant flyby: the planet is a fixed gravity well and its own velocity change is ignored. Real navigation needs full ephemerides.","f_mu_km3_s2":"Planet μ (km³/s²)","f_planet_radius_km":"Planet radius (km)","f_v_inf_km_s":"Hyperbolic excess v∞ (km/s)","f_periapsis_alt_km":"Periapsis altitude (km)","f_planet_velocity_km_s":"Planet orbital speed (km/s)","f_incoming_angle_deg":"Incoming v∞ angle vs planet motion (°)","r_turning_angle_deg":"Turning angle δ","r_exit_v_inf_km_s":"Exit v∞ (same magnitude)","r_helio_speed_before_km_s":"Heliocentric speed before","r_helio_speed_after_km_s":"Heliocentric speed after","r_helio_delta_v_km_s":"Free heliocentric Δv","r_max_turning_deg":"Max turn at 300 km altitude","r_periapsis_for_60deg_km":"Periapsis altitude for 60° turn","v_gain":"Net heliocentric gain","v_loss":"Net heliocentric loss (braking flyby)"},"pt":{"inputs":"Entradas","calculate":"Calcular","demoBtn":"Carregar demo","results":"Resultados","error":"Confira as entradas: valores devem ser positivos e consistentes.","footer":"Local e privado · roda só em 127.0.0.1 · sem telemetria · English / Português / Español","title":"Gravity Assist Simulator","subtitle":"Sobrevoos de estilingue: ângulo de desvio e delta-v heliocêntrico grátis.","hero":"Palco da curva do estilingue","note":"Cônicas remendadas, planar, sobrevoo instantâneo: o planeta é um poço fixo e sua mudança de velocidade é ignorada. Navegação real exige efemérides completas.","f_mu_km3_s2":"μ do planeta (km³/s²)","f_planet_radius_km":"Raio do planeta (km)","f_v_inf_km_s":"Excesso hiperbólico v∞ (km/s)","f_periapsis_alt_km":"Altitude do periastro (km)","f_planet_velocity_km_s":"Velocidade orbital do planeta (km/s)","f_incoming_angle_deg":"Ângulo do v∞ de entrada (°)","r_turning_angle_deg":"Ângulo de desvio δ","r_exit_v_inf_km_s":"v∞ de saída (mesmo módulo)","r_helio_speed_before_km_s":"Velocidade heliocêntrica antes","r_helio_speed_after_km_s":"Velocidade heliocêntrica depois","r_helio_delta_v_km_s":"Δv heliocêntrico grátis","r_max_turning_deg":"Desvio máx. a 300 km","r_periapsis_for_60deg_km":"Altitude p/ desvio de 60°","v_gain":"Ganho heliocêntrico líquido","v_loss":"Perda heliocêntrica (freio)"},"es":{"inputs":"Entradas","calculate":"Calcular","demoBtn":"Cargar demo","results":"Resultados","error":"Revisa las entradas: los valores deben ser positivos y consistentes.","footer":"Local y privado · solo en 127.0.0.1 · sin telemetría · English / Português / Español","title":"Gravity Assist Simulator","subtitle":"Sobrevuelos de honda: ángulo de desvío y delta-v heliocéntrico gratis.","hero":"Escenario de la curva de honda","note":"Cónicas parcheadas, planar, sobrevuelo instantáneo: el planeta es un pozo fijo y se ignora su cambio de velocidad. La navegación real exige efemérides completas.","f_mu_km3_s2":"μ del planeta (km³/s²)","f_planet_radius_km":"Radio del planeta (km)","f_v_inf_km_s":"Exceso hiperbólico v∞ (km/s)","f_periapsis_alt_km":"Altitud del periastro (km)","f_planet_velocity_km_s":"Velocidad orbital del planeta (km/s)","f_incoming_angle_deg":"Ángulo del v∞ de entrada (°)","r_turning_angle_deg":"Ángulo de desvío δ","r_exit_v_inf_km_s":"v∞ de salida (mismo módulo)","r_helio_speed_before_km_s":"Velocidad heliocéntrica antes","r_helio_speed_after_km_s":"Velocidad heliocéntrica después","r_helio_delta_v_km_s":"Δv heliocéntrico gratis","r_max_turning_deg":"Desvío máx. a 300 km","r_periapsis_for_60deg_km":"Altitud para desvío de 60°","v_gain":"Ganancia heliocéntrica neta","v_loss":"Pérdida heliocéntrica (frenado)"}};
var FIELDS=[{"id": "mu_km3_s2", "def": 398600.4418}, {"id": "planet_radius_km", "def": 6371}, {"id": "v_inf_km_s", "def": 6}, {"id": "periapsis_alt_km", "def": 500}, {"id": "planet_velocity_km_s", "def": 29.78}, {"id": "incoming_angle_deg", "def": 120}], RESULTS=[{"id": "turning_angle_deg", "unit": "\u00b0"}, {"id": "exit_v_inf_km_s", "unit": "km/s"}, {"id": "helio_speed_before_km_s", "unit": "km/s"}, {"id": "helio_speed_after_km_s", "unit": "km/s"}, {"id": "helio_delta_v_km_s", "unit": "km/s"}, {"id": "max_turning_deg", "unit": "\u00b0"}, {"id": "periapsis_for_60deg_km", "unit": "km"}], ENDPOINT="/api/assist";
var lang=localStorage.getItem("ara1424-lang")||"en"; if(!I18N[lang]) lang="en";
var last=null;
function t(k){return I18N[lang][k]||k;}
function fmt(v){ if(typeof v!=="number") return String(v); var a=Math.abs(v);
  if(a>=10000) return v.toLocaleString("en-US",{maximumFractionDigits:0});
  if(a>=100) return v.toFixed(1); if(a>=1) return v.toFixed(3).replace(/0+$/,"").replace(/\.$/,"");
  return v.toFixed(4).replace(/0+$/,"").replace(/\.$/,""); }
function buildFields(){ var box=document.getElementById("fields"); box.innerHTML="";
  FIELDS.forEach(function(f){ var d=document.createElement("div"); d.className="field";
    var l=document.createElement("label"); l.textContent=t("f_"+f.id); l.htmlFor="in_"+f.id;
    var i=document.createElement("input"); i.id="in_"+f.id; i.type="number"; i.step="any"; i.value=f.def;
    d.appendChild(l); d.appendChild(i); box.appendChild(d); }); }
function render(){ if(!last) return; var r=last.result||last;
  var first=RESULTS[0]; document.getElementById("big").innerHTML=fmt(r[first.id])+" <small>"+first.unit+"</small>";
  var vd=document.getElementById("verdict");
  if(r.verdict){ vd.hidden=false; vd.textContent=t("v_"+r.verdict); } else vd.hidden=true;
  var rows=document.getElementById("rows"); rows.innerHTML="";
  RESULTS.forEach(function(x){ var d=document.createElement("div"); d.className="row";
    var s=document.createElement("span"); s.textContent=t("r_"+x.id);
    var b=document.createElement("b"); b.textContent=fmt(r[x.id])+(x.unit?" "+x.unit:"");
    d.appendChild(s); d.appendChild(b); rows.appendChild(d); }); }
function applyLang(){ document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent=t(el.getAttribute("data-i18n")); });
  document.querySelectorAll(".langs button").forEach(function(b){ b.classList.toggle("on",b.getAttribute("data-lang")===lang); });
  var keep={}; FIELDS.forEach(function(f){ var i=document.getElementById("in_"+f.id); if(i) keep[f.id]=i.value; });
  buildFields(); FIELDS.forEach(function(f){ if(keep[f.id]!==undefined) document.getElementById("in_"+f.id).value=keep[f.id]; });
  render(); }
document.querySelectorAll(".langs button").forEach(function(b){ b.addEventListener("click",function(){
  lang=b.getAttribute("data-lang"); localStorage.setItem("ara1424-lang",lang); applyLang(); }); });
function collect(){ var o={}; FIELDS.forEach(function(f){ o[f.id]=parseFloat(document.getElementById("in_"+f.id).value); }); return o; }
document.getElementById("calc").addEventListener("click",function(){
  fetch(ENDPOINT,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(collect())})
   .then(function(r){ if(!r.ok) throw new Error("bad"); return r.json(); })
   .then(function(j){ last=j; document.getElementById("err").textContent=""; render(); })
   .catch(function(){ document.getElementById("err").textContent=t("error"); }); });
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(function(j){ last=j;
    if(j.input) FIELDS.forEach(function(f){ if(j.input[f.id]!==undefined) document.getElementById("in_"+f.id).value=j.input[f.id]; });
    document.getElementById("err").textContent=""; render(); }); });
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(function(j){ last=j; render(); }).catch(function(){});
</script></body></html>
`
