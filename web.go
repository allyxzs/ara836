package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

const Porta = 8360

func pagina() string {
	c := ConjuntoDemo()
	var compartimentos strings.Builder
	for _, nome := range c.Icones {
		fmt.Fprintf(&compartimentos, `<figure class="casa"><div class="icone">%s</div><figcaption>%s</figcaption></figure>`, c.IconeSVG(nome), nome)
	}
	// compartimentos vazios da bandeja, como numa caixa de tipos
	for i := 0; i < 8; i++ {
		compartimentos.WriteString(`<figure class="casa vazia"><figcaption>·</figcaption></figure>`)
	}
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<title>ARA 836 — Ícones &amp; Pictogramas</title>
<style>
  body{margin:0;background:#241708;font-family:Georgia,serif;color:#f0dfba}
  .oficina{max-width:1060px;margin:0 auto;padding:30px 18px 50px}
  h1{text-align:center;letter-spacing:2px;margin:0}
  .sub{text-align:center;font-style:italic;color:#cbb27e}
  .bandeja{background:linear-gradient(180deg,#5a3d22,#4a3421);border:6px solid #2e2013;
    box-shadow:inset 0 0 0 3px #6e4f2c,0 18px 40px #000a;padding:16px;
    display:grid;grid-template-columns:repeat(4,1fr);gap:10px}
  @media(max-width:760px){.bandeja{grid-template-columns:repeat(2,1fr)}}
  .casa{margin:0;background:#f6ecd4;border:3px solid #2e2013;box-shadow:inset 0 4px 10px #0003;
    text-align:center;padding:14px 6px 8px}
  .casa.vazia{background:#3d2a16;min-height:110px}
  .casa figcaption{color:#4a3421;font-size:14px;margin-top:6px}
  .casa.vazia figcaption{color:#6e4f2c}
  .icone svg{width:72px;height:72px}
  .controles{display:flex;gap:14px;flex-wrap:wrap;justify-content:center;margin:20px 0}
  label{font-variant:small-caps;letter-spacing:1px}
  select,input{background:#f6ecd4;color:#4a3421;border:2px solid #2e2013;padding:6px;font-family:Georgia,serif}
  button{background:#b06a2c;color:#fff6e0;border:2px solid #2e2013;padding:9px 20px;
    font-family:Georgia,serif;font-size:16px;cursor:pointer}
  #saida{width:100%;height:120px;background:#1c1106;color:#d9c491;border:1px solid #6e4f2c;
    font-family:ui-monospace,monospace;font-size:11px;box-sizing:border-box}
  .rodape{text-align:center;color:#a98d5c;font-style:italic}
</style></head><body>
<div class="oficina">
  <h1>ÍCONES &amp; PICTOGRAMAS</h1>
  <p class="sub">ARA 836 · a bandeja de tipos do conjunto — mesmo traço, mesmo respiro, mesma grade</p>
  <div class="controles">
    <label>Forma <select id="forma"><option>circulo</option><option>quadrado</option><option>canto</option><option>nenhuma</option></select></label>
    <label>Traço <input id="traco" type="range" min="1" max="3" step="0.2" value="1.8"></label>
    <label>Padding <input id="padding" type="range" min="0" max="6" step="1" value="2"></label>
    <button id="gerar">Compor a bandeja</button>
  </div>
  <div class="bandeja" id="bandeja">` + compartimentos.String() + `</div>
  <p>Sprite pronto para colar (use <code>&lt;use href="#icone-casa"&gt;</code>):</p>
  <textarea id="saida" readonly></textarea>
  <p class="rodape">127.0.0.1:8360 · nenhum dado sai desta máquina</p>
</div>
<script>
const icones=["casa","sol","coracao","folha","sino","camera","livro","relogio"];
async function gerar(){
  const corpo={nome:"Kit da Padaria",traco:parseFloat(document.getElementById('traco').value),
    forma:document.getElementById('forma').value,padding:parseFloat(document.getElementById('padding').value),
    cor:"#7c3f16",icones};
  const r=await fetch('/api/sprite',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
  const texto=await r.text();
  document.getElementById('saida').value=texto;
  if(r.ok){
    const simbolos={};
    texto.replace(/<symbol id="icone-(\w+)"[^>]*>([\s\S]*?)<\/symbol>/g,(m,n,c)=>{simbolos[n]=c;});
    document.getElementById('bandeja').innerHTML=icones.map(n=>
      '<figure class="casa"><div class="icone"><svg viewBox="0 0 24 24">'+(simbolos[n]||'')+'</svg></div><figcaption>'+n+'</figcaption></figure>').join('')
      +'<figure class="casa vazia"><figcaption>·</figcaption></figure>'.repeat(8);
  }
}
document.getElementById('gerar').addEventListener('click',gerar);
gerar();
</script></body></html>`
}

// tratar é puro (método, rota, corpo) para testar sem rede.
func tratar(metodo, rota string, corpo []byte) (int, string, string) {
	switch {
	case metodo == "GET" && rota == "/":
		return 200, "text/html; charset=utf-8", pagina()
	case metodo == "GET" && rota == "/api/health":
		return 200, "application/json", fmt.Sprintf(`{"ok":true,"agente":"ara836","porta":%d}`, Porta)
	case metodo == "GET" && rota == "/api/demo":
		c := ConjuntoDemo()
		return 200, "application/json", fmt.Sprintf(`{"nome":%q,"icones":%d,"traco":%.1f,"forma":%q}`,
			c.Nome, len(c.Icones), c.Traco, c.Forma)
	case metodo == "POST" && rota == "/api/sprite":
		c, err := AnalisarConjunto(corpo)
		if err != nil {
			return 400, "application/json", fmt.Sprintf(`{"erro":%q}`, err.Error())
		}
		return 200, "image/svg+xml", c.SpriteSVG()
	case metodo == "POST" && rota == "/api/grade":
		c, err := AnalisarConjunto(corpo)
		if err != nil {
			return 400, "application/json", fmt.Sprintf(`{"erro":%q}`, err.Error())
		}
		return 200, "image/svg+xml", c.GradeSVG()
	default:
		return 404, "application/json", `{"erro":"rota não encontrada"}`
	}
}

func servir() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		corpo, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		status, tipo, resposta := tratar(r.Method, r.URL.Path, corpo)
		w.Header().Set("Content-Type", tipo)
		w.WriteHeader(status)
		io.WriteString(w, resposta)
	})
	fmt.Printf("ARA 836 Ícones & Pictogramas em http://127.0.0.1:%d (Ctrl+C para parar)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), mux)
}
