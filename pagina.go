package main

// paginaHTML is the trilingual page (EN default, PT/ES selector, saved preference).
const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Slow Cooker and Pressure Cooker Lab · ara1992</title>
<style>
:root{--acc:#4ade80;--bg:#0a0e16;--panel:rgba(24,33,50,.72);--line:#2b3a55;--txt:#eaf0fa;--mut:#9fb0c7}
*{box-sizing:border-box}body{margin:0;background:radial-gradient(900px 500px at 85% -10%,#4ade8033,transparent),var(--bg);color:var(--txt);font-family:system-ui,Segoe UI,Roboto,sans-serif}
.wrap{max-width:1080px;margin:0 auto;padding:28px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:flex-start;justify-content:space-between}
h1{margin:4px 0;font-size:clamp(28px,4.5vw,44px);letter-spacing:-.02em}
.sub{color:var(--mut);max-width:620px;line-height:1.5}
.pill{display:inline-block;padding:4px 12px;border:1px solid var(--acc);color:var(--acc);border-radius:999px;font-weight:700;font-size:13px}
.langs{display:flex;gap:6px}.langs button{background:var(--panel);color:var(--mut);border:1px solid var(--line);border-radius:999px;padding:7px 14px;cursor:pointer;font-weight:700}
.langs button.on{background:var(--acc);color:#0a0e16;border-color:var(--acc)}
.card{background:var(--panel);backdrop-filter:blur(10px);border:1px solid var(--line);border-radius:20px;padding:20px;box-shadow:0 18px 40px rgba(0,0,0,.35)}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:16px;margin-top:18px}
.field{display:flex;flex-direction:column;gap:7px;color:var(--mut);font-size:14px;font-weight:600}
.field input,.field select,.field textarea{background:#0d1422;color:var(--txt);border:1px solid var(--line);border-radius:12px;padding:11px 12px;font-size:16px;width:100%}
.field input[type=checkbox]{width:22px;height:22px;accent-color:var(--acc)}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:16px}
button.go{background:var(--acc);color:#0a0e16;border:0;border-radius:999px;padding:12px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:var(--acc);border:1px solid var(--acc);border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.row{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px;padding:9px 2px;border-bottom:1px solid #22304a}
.row b{color:var(--acc);font-size:17px;text-align:right;overflow-wrap:anywhere}
.warn{background:#3a2410;border:1px solid #b45309;color:#fcd9a8;border-radius:14px;padding:12px 16px;margin-top:12px;line-height:1.55}
.big{font-size:clamp(34px,6vw,58px);font-weight:900;color:var(--acc);line-height:1}
footer{color:var(--mut);font-size:13px;margin-top:22px;line-height:1.6}
.hero{display:flex;align-items:center;justify-content:center;min-height:190px;position:relative;overflow:hidden}
.gauge{width:320px;height:170px;border:5px solid var(--acc);border-bottom:0;border-radius:170px 170px 0 0;background:repeating-conic-gradient(from 270deg at 50% 100%,#4ade8033 0 4deg,transparent 4deg 18deg),radial-gradient(circle at 50% 100%,#16263a,#0b1220);position:relative}
.needle{width:6px;height:128px;background:var(--acc);border-radius:4px;position:absolute;left:calc(50% - 3px);bottom:0;transform-origin:50% 100%;transform:rotate(38deg);animation:sway 2.6s ease-in-out infinite alternate}
@keyframes sway{from{transform:rotate(30deg)}to{transform:rotate(46deg)}}
.hub{width:30px;height:30px;border-radius:50%;background:var(--acc);position:absolute;left:calc(50% - 15px);bottom:-12px}
.steam{position:absolute;right:12%;top:22px;display:flex;gap:14px}
.steam i{width:16px;height:16px;border:3px solid var(--acc);border-radius:50%;opacity:.75;animation:rise 2.2s ease-in infinite}
.steam i:nth-child(2){animation-delay:.7s}.steam i:nth-child(3){animation-delay:1.4s}
@keyframes rise{from{transform:translateY(26px);opacity:0}40%{opacity:.85}to{transform:translateY(-34px);opacity:0}}
</style></head>
<body><div class="wrap">
<header><div><span class="pill">ara1992 · 19xx</span><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<div class="langs"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div></header>
<section class="card hero"><div class="gauge"><div class="needle"></div><div class="hub"></div></div><div class="steam"><i></i><i></i><i></i></div></section>
<div class="grid"><section class="card"><div class="grid" style="margin:0"><label class="field"><span data-i18n="f_food">Food</span><input type="text" id="f_food" value="beef stew"></label>
<label class="field"><span data-i18n="f_conventional_minutes">Conventional time (minutes)</span><input type="number" step="any" id="f_conventional_minutes" value="120"></label>
<label class="field"><span data-i18n="f_target">Target method</span><select id="f_target"><option value="pressure" data-i18n="opt_pressure" selected>Pressure cooker</option><option value="slow_low" data-i18n="opt_slow_low">Slow cooker, low</option><option value="slow_high" data-i18n="opt_slow_high">Slow cooker, high</option></select></label>
<label class="field"><span data-i18n="f_altitude_m">Altitude (meters)</span><input type="number" step="any" id="f_altitude_m" value="800"></label>
<label class="field"><span data-i18n="f_natural_release">Natural pressure release</span><input type="checkbox" id="f_natural_release" checked></label>
</div>
<div class="actions"><button class="go" id="calc" data-i18n="calculate"></button><button class="ghost" id="demoBtn" data-i18n="demo"></button></div></section>
<section class="card"><h2 data-i18n="result"></h2><div id="out"><p class="sub" data-i18n="empty"></p></div></section></div>
<section class="card" style="margin-top:16px"><h2 data-i18n="limits"></h2><p class="sub" style="max-width:none" data-i18n="limits_text"></p></section>
<footer data-i18n="footer"></footer></div>
<script>
const I18N = {"en": {"calculate": "Calculate", "demo": "Load demo", "result": "Result", "warnings": "Warnings", "limits": "Honest limits", "footer": "Local-first · 127.0.0.1 only · zero dependencies · no telemetry", "error": "Error", "empty": "Fill the form and calculate — or load the deterministic demo.", "checklist": "Checklist", "title": "Slow Cooker and Pressure Cooker Lab", "subtitle": "Convert conventional times to pressure or slow cooking — with the steam gauge in view.", "limits_text": "The manufacturer's manual always wins: fill limits, minimum liquid, gasket and valve care, and release method for your exact model override anything here. Never force a lid open, never overfill (especially foaming foods like beans and grains), keep face and hands away from the steam vent, and do not use a damaged cooker. Conversions are starting points — check doneness and safe internal temperatures.", "f_food": "Food", "f_conventional_minutes": "Conventional time (minutes)", "f_target": "Target method", "opt_pressure": "Pressure cooker", "opt_slow_low": "Slow cooker, low", "opt_slow_high": "Slow cooker, high", "f_altitude_m": "Altitude (meters)", "f_natural_release": "Natural pressure release"}, "pt": {"calculate": "Calcular", "demo": "Carregar demo", "result": "Resultado", "warnings": "Alertas", "limits": "Limites honestos", "footer": "Local e privado · só 127.0.0.1 · zero dependências · sem telemetria", "error": "Erro", "empty": "Preencha o formulário e calcule — ou carregue a demo determinística.", "checklist": "Lista de conferência", "title": "Slow Cooker and Pressure Cooker Lab", "subtitle": "Converta tempos convencionais para pressão ou cozimento lento — com o manômetro à vista.", "limits_text": "O manual do fabricante sempre vence: limite de enchimento, líquido mínimo, cuidados com borracha e válvula e método de liberação do seu modelo exato prevalecem sobre qualquer coisa aqui. Nunca force a tampa, nunca encha demais (especialmente alimentos que espumam, como feijão e grãos), mantenha rosto e mãos longe da saída de vapor e não use panela danificada. Conversões são ponto de partida — confira o ponto e temperaturas internas seguras.", "f_food": "Alimento", "f_conventional_minutes": "Tempo convencional (minutos)", "f_target": "Método destino", "opt_pressure": "Panela de pressão", "opt_slow_low": "Cozimento lento, baixo", "opt_slow_high": "Cozimento lento, alto", "f_altitude_m": "Altitude (metros)", "f_natural_release": "Liberação natural da pressão"}, "es": {"calculate": "Calcular", "demo": "Cargar demo", "result": "Resultado", "warnings": "Avisos", "limits": "Límites honestos", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias · sin telemetría", "error": "Error", "empty": "Completa el formulario y calcula — o carga la demo determinista.", "checklist": "Lista de verificación", "title": "Slow Cooker and Pressure Cooker Lab", "subtitle": "Convierte tiempos convencionales a presión o cocción lenta — con el manómetro a la vista.", "limits_text": "El manual del fabricante siempre gana: límite de llenado, líquido mínimo, cuidados de la junta y la válvula y método de liberación de tu modelo exacto prevalecen sobre todo lo aquí indicado. Nunca fuerces la tapa, nunca sobrellenes (especialmente alimentos que espuman, como frijoles y granos), mantén cara y manos lejos de la salida de vapor y no uses una olla dañada. Las conversiones son un punto de partida: verifica la cocción y temperaturas internas seguras.", "f_food": "Alimento", "f_conventional_minutes": "Tiempo convencional (minutos)", "f_target": "Método destino", "opt_pressure": "Olla a presión", "opt_slow_low": "Cocción lenta, baja", "opt_slow_high": "Cocción lenta, alta", "f_altitude_m": "Altitud (metros)", "f_natural_release": "Liberación natural de la presión"}};
let lang = localStorage.getItem("ara1992-lang") || "en";
if(!I18N[lang]) lang = "en";
function apply(l){ lang = l; localStorage.setItem("ara1992-lang", l); document.documentElement.lang = l === "pt" ? "pt-BR" : l;
  document.querySelectorAll("[data-i18n]").forEach(el => { const v = I18N[l][el.dataset.i18n]; if(v !== undefined) el.textContent = v; });
  document.querySelectorAll(".langs button").forEach(b => b.classList.toggle("on", b.dataset.lang === l)); }
document.querySelectorAll(".langs button").forEach(b => b.addEventListener("click", () => apply(b.dataset.lang)));
function render(data){
  const out = document.getElementById("out"); out.innerHTML = "";
  if(data.error){ out.innerHTML = '<div class="warn"></div>'; out.firstChild.textContent = I18N[lang].error + ": " + data.error; return; }
  const warns = data.warnings || [];
  Object.entries(data).forEach(([k,v]) => { if(k === "warnings") return;
    const r = document.createElement("div"); r.className = "row";
    const a = document.createElement("span"); a.textContent = k;
    const b = document.createElement("b"); b.textContent = Array.isArray(v) ? v.map(x => typeof x === "object" ? Object.values(x).join(" · ") : x).join(" | ") : String(v);
    r.append(a,b); out.appendChild(r); });
  if(warns.length){ const w = document.createElement("div"); w.className = "warn";
    w.textContent = I18N[lang].warnings + ": " + warns.join(" "); out.appendChild(w); } }
async function post(url, body){ const r = await fetch(url, {method:"POST", headers:{"Content-Type":"application/json"}, body: JSON.stringify(body)}); render(await r.json()); }
document.getElementById("calc").addEventListener("click", () => {
  try{ post("/api/convert", {food:document.getElementById('f_food').value,conventional_minutes:parseFloat(document.getElementById('f_conventional_minutes').value),target:document.getElementById('f_target').value,altitude_m:parseFloat(document.getElementById('f_altitude_m').value),natural_release:document.getElementById('f_natural_release').checked}); }catch(e){ render({error: String(e)}); } });
document.getElementById("demoBtn").addEventListener("click", async () => render(await (await fetch("/api/demo")).json()));
apply(lang);
</script></body></html>
`
