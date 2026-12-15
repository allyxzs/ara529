package main

// pagina.go — a prancheta de academia: placa de madeira, presilha de
// metal, folha pautada com margem vermelha e séries riscadas a lápis.
// HTML/CSS/JS inline, sem CDN nem fonte externa. Funcional: risca as
// séries da última sessão da demo, mostra o resumo vindo de /api/demo e
// calcula a próxima carga via POST /api/sugerir.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 529 — Fitness Coach · prancheta</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; min-height:100vh; font-family: Georgia, "Times New Roman", serif;
    background: radial-gradient(1100px 600px at 50% -10%, #4a5d50 0%, #2e3b33 55%, #1e2822 100%);
    color:#33302a; padding:34px 14px 60px; }
  .prancheta { max-width:860px; margin:0 auto; transform: rotate(-.6deg);
    background: linear-gradient(160deg,#a9743f,#8a5a2e 60%,#7a4e26);
    border-radius:18px; padding:64px 26px 30px; position:relative;
    box-shadow: 0 30px 60px rgba(0,0,0,.55), inset 0 2px 0 rgba(255,255,255,.25); }
  .presilha { position:absolute; top:-16px; left:50%; transform:translateX(-50%);
    width:230px; height:64px; border-radius:12px;
    background: linear-gradient(180deg,#d7dde2,#9aa6ae 55%,#7d8a93);
    box-shadow: 0 6px 14px rgba(0,0,0,.4), inset 0 2px 0 #fff; }
  .presilha::before { content:""; position:absolute; top:10px; left:50%; transform:translateX(-50%);
    width:64px; height:22px; border:5px solid #6d7a83; border-bottom:none; border-radius:34px 34px 0 0; }
  .presilha::after { content:"ARA 529"; position:absolute; bottom:6px; left:0; right:0; text-align:center;
    font-family: Arial, sans-serif; font-weight:700; letter-spacing:3px; font-size:13px; color:#46525b; }
  .folha { background:
      linear-gradient(90deg, transparent 56px, rgba(217,138,138,.75) 56px, rgba(217,138,138,.75) 58px, transparent 58px),
      repeating-linear-gradient(180deg, #f7f2df 0 27px, #b9c9d6 27px 28px);
    border-radius:4px; padding:22px 30px 30px 76px; box-shadow: 0 4px 18px rgba(0,0,0,.35); }
  h1 { margin:2px 0 0; font-size:34px; line-height:28px; }
  .slogan { font-style:italic; color:#6b6455; margin:0; line-height:28px; }
  h2 { font-size:20px; margin:26px 0 2px; line-height:28px; color:#3e6b4f; }
  p, li { line-height:28px; margin:0; }
  .lapis { font-family:"Segoe Script","Bradley Hand","Comic Sans MS",cursive; color:#4a4238; }
  table { border-collapse:collapse; width:100%; font-size:15px; }
  th, td { text-align:left; padding:3px 8px 3px 0; line-height:22px; border-bottom:1px dotted #b3a888; }
  th { color:#3e6b4f; font-variant:small-caps; letter-spacing:1px; }
  .serie { display:inline-flex; align-items:center; gap:6px; margin-right:14px; cursor:pointer; }
  .serie input { width:18px; height:18px; accent-color:#3e6b4f; cursor:pointer; }
  .serie.riscada span { text-decoration: line-through wavy #8a3324 2px; color:#8a7f68; }
  .progresso { height:14px; border:2px solid #6b6455; border-radius:8px; overflow:hidden; background:#fffdf4; margin:6px 0 2px; }
  .progresso div { height:100%; width:0; background: repeating-linear-gradient(45deg,#3e6b4f 0 10px,#356047 10px 20px); transition:width .35s; }
  .resumo { display:flex; flex-wrap:wrap; gap:10px 26px; }
  .resumo b { font-size:22px; color:#2c4f39; }
  .resumo small { display:block; color:#6b6455; font-variant:small-caps; letter-spacing:1px; }
  form { display:flex; flex-wrap:wrap; gap:10px 14px; align-items:end; margin-top:6px; }
  label { font-size:13px; color:#6b6455; display:flex; flex-direction:column; gap:3px; }
  input[type=number], input[type=text] { font:inherit; font-size:16px; width:86px; padding:5px 8px;
    border:none; border-bottom:2px solid #8a7f68; background:rgba(255,255,255,.45); border-radius:4px 4px 0 0; }
  input[type=text] { width:170px; }
  button { font:inherit; font-weight:700; cursor:pointer; border:none; border-radius:8px;
    padding:9px 18px; background:#3e6b4f; color:#f7f2df; box-shadow:0 3px 0 #2c4f39; }
  button:active { transform:translateY(2px); box-shadow:0 1px 0 #2c4f39; }
  #resultado { margin-top:10px; min-height:28px; }
  .carimbo { margin-top:26px; border:3px double #8a3324; color:#8a3324; border-radius:8px;
    padding:8px 14px; transform:rotate(-1.2deg); font-size:14px; line-height:21px; background:rgba(255,255,255,.35); }
  footer { text-align:center; color:#cfe0d4; margin-top:22px; font-size:14px; }
  @media (max-width:640px){ .folha{padding:18px 16px 24px 66px} h1{font-size:27px} }
</style>
</head>
<body>
<main class="prancheta">
  <div class="presilha" aria-hidden="true"></div>
  <div class="folha">
    <h1>Fitness Coach</h1>
    <p class="slogan">Risque a série feita. A próxima carga a prancheta calcula.</p>
    <p class="lapis">Marina — semana 2 · sessão de sexta, 11/12 ✎</p>

    <h2>Sessão de hoje — risque ao terminar</h2>
    <div id="sessao"></div>
    <div class="progresso" aria-hidden="true"><div id="barra"></div></div>
    <p class="lapis" id="contagem">0 de 12 séries riscadas</p>

    <h2>Duas semanas em números</h2>
    <div class="resumo" id="resumo"><p>Buscando a demo local…</p></div>
    <div id="exercicios"></div>
    <p class="lapis" id="zonas"></p>

    <h2>Qual é a próxima carga?</h2>
    <p>Progressão dupla: informe as séries de hoje (reps × kg, RPE) e a faixa-alvo.</p>
    <form id="form-sugerir">
      <label>Exercício <input type="text" id="f-nome" value="Agachamento livre"></label>
      <label>Reps mín <input type="number" id="f-min" value="8" min="1" max="100"></label>
      <label>Reps máx <input type="number" id="f-max" value="12" min="1" max="100"></label>
      <label>Série 1 reps <input type="number" class="f-reps" value="12" min="1"></label>
      <label>Série 2 reps <input type="number" class="f-reps" value="12" min="1"></label>
      <label>Série 3 reps <input type="number" class="f-reps" value="12" min="1"></label>
      <label>Carga (kg) <input type="number" id="f-carga" value="42.5" step="0.5" min="0"></label>
      <label>RPE maior <input type="number" id="f-rpe" value="8" step="0.5" min="0" max="10"></label>
      <button type="submit">Calcular</button>
    </form>
    <p id="resultado" class="lapis" role="status"></p>

    <div class="carimbo">RESSALVA — estimativas locais (Epley, Karvonen/Tanaka, MET).
      Não substituem profissional de educação física nem de saúde. Dor, tontura,
      falta de ar ou condição médica pedem avaliação profissional antes de treinar.</div>
  </div>
</main>
<footer>ARA 529 · roda só em 127.0.0.1:5290 · nenhum dado sai desta máquina</footer>
<script>
const ultimaSessao = [
  { nome:"Agachamento livre", series:[[12,42.5],[12,42.5],[12,42.5]] },
  { nome:"Supino reto",       series:[[10,32.5],[9,32.5],[8,32.5]] },
  { nome:"Remada curvada",    series:[[12,37.5],[11,37.5],[10,37.5]] },
  { nome:"Levantamento terra",series:[[5,70],[4,70],[4,70]] }
];
const fmt = (v,c=0) => v.toLocaleString("pt-BR",{minimumFractionDigits:c,maximumFractionDigits:c});
const sessaoEl = document.getElementById("sessao");
let total = 0;
for (const ex of ultimaSessao) {
  const p = document.createElement("p");
  p.innerHTML = "<b>" + ex.nome + "</b><br>";
  for (const [reps,carga] of ex.series) {
    total++;
    const rotulo = document.createElement("label");
    rotulo.className = "serie";
    rotulo.innerHTML = '<input type="checkbox"><span>' + reps + " × " + fmt(carga,1) + " kg</span>";
    rotulo.querySelector("input").addEventListener("change", ev => {
      rotulo.classList.toggle("riscada", ev.target.checked);
      const feitas = document.querySelectorAll(".serie input:checked").length;
      document.getElementById("barra").style.width = (100*feitas/total) + "%";
      document.getElementById("contagem").textContent =
        feitas + " de " + total + " séries riscadas" + (feitas===total ? " — treino fechado! ✎" : "");
    });
    p.appendChild(rotulo);
  }
  sessaoEl.appendChild(p);
}
fetch("/api/demo").then(r => r.json()).then(a => {
  document.getElementById("resumo").innerHTML =
    "<div><b>" + fmt(a.volumeTotalKg) + " kg</b><small>volume total</small></div>" +
    "<div><b>+" + fmt(a.variacaoVolumePct,1) + "%</b><small>última × primeira</small></div>" +
    "<div><b>" + fmt(a.aderenciaPct) + "%</b><small>aderência à meta</small></div>" +
    "<div><b>" + fmt(a.kcalTotalEstimadas) + " kcal</b><small>gasto estimado</small></div>";
  let html = "<table><tr><th>Exercício</th><th>Volume</th><th>1RM est.</th><th>Próxima</th></tr>";
  a.porExercicio.forEach((e,i) => {
    const s = a.sugestoesProximaSessao[i];
    html += "<tr><td>" + e.nome + "</td><td>" + fmt(e.volumeKg) + " kg</td><td>" +
      fmt(e.melhor1rmKg,1) + " kg</td><td>" + s.acao + " → " + fmt(s.proximaKg,1) + " kg</td></tr>";
  });
  document.getElementById("exercicios").innerHTML = html + "</table>";
  document.getElementById("zonas").textContent = "zonas de FC (Karvonen): " +
    a.zonas.map(z => z.nome.split(" ")[0] + " " + z.minBpm + "–" + z.maxBpm).join(" · ") + " bpm";
}).catch(() => { document.getElementById("resumo").textContent = "Demo local indisponível."; });

document.getElementById("form-sugerir").addEventListener("submit", async ev => {
  ev.preventDefault();
  const carga = parseFloat(document.getElementById("f-carga").value);
  const rpe = parseFloat(document.getElementById("f-rpe").value);
  const corpo = {
    nome: document.getElementById("f-nome").value || "Exercício", grupo: "geral",
    repsMin: parseInt(document.getElementById("f-min").value,10),
    repsMax: parseInt(document.getElementById("f-max").value,10),
    series: [...document.querySelectorAll(".f-reps")].map(i =>
      ({ reps: parseInt(i.value,10), cargaKg: carga, rpe }))
  };
  const saida = document.getElementById("resultado");
  try {
    const r = await fetch("/api/sugerir", { method:"POST",
      headers:{"content-type":"application/json"}, body: JSON.stringify(corpo) });
    const d = await r.json();
    if (!r.ok) throw new Error(d.erro || "erro");
    saida.textContent = "volume " + fmt(d.volumeKg) + " kg · 1RM est. " + fmt(d.melhor1rmKg,1) +
      " kg · " + d.sugestao.acao + " para " + fmt(d.sugestao.proximaKg,1) + " kg — " + d.sugestao.motivo;
  } catch (e) { saida.textContent = "Não deu: " + e.message; }
});
</script>
</body>
</html>
`
