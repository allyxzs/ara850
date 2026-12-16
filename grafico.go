package main

import "fmt"
import "strings"

// GraficoSVG: barras dos pontos da folha editada, determinístico byte a byte.
func GraficoSVG() string {
	avs := Editar(PautaDemo())
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="720" height="360" viewBox="0 0 720 360">` + "\n")
	b.WriteString(`<rect width="720" height="360" fill="#f4efe4"/>` + "\n")
	b.WriteString(`<text x="36" y="40" font-family="monospace" font-size="18" fill="#2b2620">ARA 850 · folha de contato — pontos por foto</text>` + "\n")
	for i, a := range avs {
		y := 70 + i*52
		cor := "#b3392e"
		if a.Publicavel {
			cor = "#33523f"
		}
		w := a.Pontos * 5
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="monospace" font-size="14" fill="#2b2620">%s</text>`+"\n", y+16, a.Foto.ID)
		fmt.Fprintf(&b, `<rect x="90" y="%d" width="%d" height="24" fill="%s"/>`+"\n", y, w, cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="14" fill="#2b2620">%d pts</text>`+"\n", 98+w, y+16, a.Pontos)
	}
	b.WriteString(`<text x="36" y="345" font-family="monospace" font-size="12" fill="#6b6257">verde = publicável · vermelho = barrada na ética (consentimento/manipulação)</text>` + "\n</svg>\n")
	return b.String()
}
