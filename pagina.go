package main

// Mesa do editor de fotografia: folhas de contato sobre tampo escuro,
// círculos de lápis vermelho, lupa que segue o cursor sobre a folha.
const paginaHTML = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 850 · Fotojornalismo Assistido</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,serif;background:#241f1a;color:#efe7d8}
header{padding:18px 28px 6px}h1{margin:0;font-size:30px;letter-spacing:.5px}h1 b{color:#e2574c}
.sub{color:#c9bda6;font-style:italic;margin:4px 0 0}
.mesa{display:grid;grid-template-columns:1.5fr 1fr;gap:22px;padding:20px 28px 30px}
@media(max-width:900px){.mesa{grid-template-columns:1fr}}
.folha{background:#f4efe4;color:#2b2620;padding:16px 16px 10px;box-shadow:0 14px 30px rgba(0,0,0,.5);transform:rotate(-.6deg);position:relative;cursor:none}
.folha h2{font-family:monospace;font-size:13px;letter-spacing:2px;margin:0 0 10px;color:#6b6257}
.grade{display:grid;grid-template-columns:repeat(3,1fr);gap:10px}
.quadro{position:relative;border:6px solid #1c1a17;background:#87a6b8;aspect-ratio:4/3;overflow:hidden}
.quadro span{position:absolute;left:4px;bottom:2px;font-family:monospace;font-size:11px;color:#fff;text-shadow:0 1px 2px #000}
.quadro .ceu{position:absolute;inset:0 0 45% 0;background:#cfe0e8}
.quadro .chao{position:absolute;inset:55% 0 0 0;background:#a8895c}
.quadro .sol{position:absolute;width:22px;height:22px;border-radius:50%;background:#e8b23a;top:8px;right:10px}
.marcado:after{content:"";position:absolute;inset:8% 12%;border:4px solid #b3392e;border-radius:50%;transform:rotate(-4deg)}
.barrado{filter:grayscale(1)}.barrado:before{content:"✕";position:absolute;inset:0;display:grid;place-items:center;font-size:54px;color:#b3392e;z-index:2}
.lupa{position:absolute;width:130px;height:130px;border:7px solid #8a6d3b;border-radius:50%;pointer-events:none;display:none;background:rgba(255,255,255,.14);box-shadow:inset 0 0 24px rgba(255,255,255,.35);z-index:3}
.lupa:after{content:"";position:absolute;width:64px;height:13px;background:#5d4630;right:-52px;bottom:-18px;transform:rotate(38deg);border-radius:6px}
.painel{background:#2e2822;border:1px solid #4a4036;padding:18px}
.painel h2{margin:0 0 10px;font-size:19px}label{display:block;font-size:13px;color:#c9bda6;margin:10px 0 4px}
textarea{width:100%;height:190px;background:#1c1814;color:#efe7d8;border:1px solid #4a4036;font-family:monospace;font-size:12px;padding:8px}
button{background:#b3392e;color:#fff;border:0;padding:11px 18px;font-family:Georgia,serif;font-size:15px;cursor:pointer;margin-top:12px}
button:hover{background:#96291f}pre{white-space:pre-wrap;background:#1c1814;padding:12px;font-size:12.5px;line-height:1.5;max-height:340px;overflow:auto}
.rodape{padding:0 28px 24px;color:#9a8c74;font-size:13px}
</style></head><body>
<header><h1>ARA <b>850</b> · Fotojornalismo Assistido</h1>
<p class="sub">A folha de contato na mesa, o lápis vermelho na mão — a edição é sua.</p></header>
<main class="mesa">
<section class="folha" id="folha"><h2>FOLHA DE CONTATO · RIO VERDE · 10/12/2026 · passe a lupa</h2>
<div class="grade" id="grade"></div><div class="lupa" id="lupa"></div>
<p style="font-family:monospace;font-size:12px;color:#6b6257">círculo vermelho = escolhida · ✕ = barrada na ética</p></section>
<section class="painel"><h2>Editar pauta (JSON)</h2>
<label for="entrada">Pauta com fotos, legendas e consentimento</label>
<textarea id="entrada"></textarea>
<button id="editar">Marcar a folha</button>
<pre id="saida">Carregando a demo…</pre></section>
</main>
<p class="rodape">Local e privado: roda só em 127.0.0.1:8500, sem nuvem. O agente marca alertas de consentimento, manipulação e legenda incompleta — quem publica é o editor humano, seguindo o código de ética da redação.</p>
<script>
const grade=document.getElementById('grade');
for(let i=1;i<=9;i++){const d=document.createElement('div');d.className='quadro'+(i===1||i===5?' marcado':'')+(i===2||i===3?' barrado':'');
d.innerHTML='<div class="ceu"></div><div class="chao"></div><div class="sol"></div><span>F0'+i+'</span>';grade.appendChild(d);}
const folha=document.getElementById('folha'),lupa=document.getElementById('lupa');
folha.addEventListener('mousemove',e=>{const r=folha.getBoundingClientRect();lupa.style.display='block';
lupa.style.left=(e.clientX-r.left-65)+'px';lupa.style.top=(e.clientY-r.top-65)+'px';});
folha.addEventListener('mouseleave',()=>lupa.style.display='none');
async function demo(){const r=await fetch('/api/demo');const j=await r.json();
document.getElementById('entrada').value=JSON.stringify(j.pauta,null,2);
document.getElementById('saida').textContent=j.relatorio;}
document.getElementById('editar').onclick=async()=>{
let corpo;try{corpo=JSON.parse(document.getElementById('entrada').value);}
catch(e){document.getElementById('saida').textContent='JSON inválido: '+e.message;return;}
const r=await fetch('/api/editar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
const j=await r.json();document.getElementById('saida').textContent=j.relatorio||j.erro;};
demo();
</script></body></html>`
