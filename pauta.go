package main

import (
	"fmt"
	"sort"
	"strings"
)

// Foto é um quadro da folha de contato descrito pelo editor (nunca a imagem em si).
type Foto struct {
	ID            string `json:"id"`
	Arquivo       string `json:"arquivo"`
	Quem          string `json:"quem"`
	OQue          string `json:"oque"`
	Onde          string `json:"onde"`
	Quando        string `json:"quando"`
	Consentimento bool   `json:"consentimento"`
	Manipulada    bool   `json:"manipulada"`
	Contexto      string `json:"contexto"`
	NotaTecnica   int    `json:"notaTecnica"`   // 0..10 foco/exposição
	NotaNarrativa int    `json:"notaNarrativa"` // 0..10 força da história
}

type Pauta struct {
	Titulo string `json:"titulo"`
	Tema   string `json:"tema"`
	Data   string `json:"data"`
	Fotos  []Foto `json:"fotos"`
}

type Avaliacao struct {
	Foto       Foto     `json:"foto"`
	Pontos     int      `json:"pontos"`
	Legenda    string   `json:"legenda"`
	Alertas    []string `json:"alertas"`
	Publicavel bool     `json:"publicavel"`
}

// ShotList monta a lista de planos obrigatórios conforme o tema da pauta.
func ShotList(p Pauta) []string {
	base := []string{"abertura: plano geral que situa onde a história acontece",
		"personagem: retrato ambiental de quem vive a história",
		"ação: o momento decisivo, sem encenação",
		"detalhe: mãos, ferramenta ou objeto que carrega o sentido",
		"fecho: imagem de respiro que devolve o leitor ao lugar"}
	tema := strings.ToLower(p.Tema)
	switch {
	case strings.Contains(tema, "clima") || strings.Contains(tema, "rio") || strings.Contains(tema, "seca"):
		base = append(base, "escala: referência humana diante da paisagem alterada", "antes/depois: mesmo ponto, luz parecida")
	case strings.Contains(tema, "escola") || strings.Contains(tema, "educa"):
		base = append(base, "sala vazia e sala cheia, do mesmo ângulo", "quadro/lousa com a data visível")
	case strings.Contains(tema, "saúde") || strings.Contains(tema, "hospital"):
		base = append(base, "fila/espera sem expor rostos identificáveis sem consentimento", "profissional em ação, de costas se preciso")
	default:
		base = append(base, "bastidor: o que o público não vê")
	}
	return base
}

func legenda(f Foto) string {
	partes := []string{}
	if f.Quem != "" {
		partes = append(partes, f.Quem)
	}
	if f.OQue != "" {
		partes = append(partes, f.OQue)
	}
	if f.Onde != "" {
		partes = append(partes, "em "+f.Onde)
	}
	if f.Quando != "" {
		partes = append(partes, "("+f.Quando+")")
	}
	s := strings.Join(partes, " ")
	if s == "" {
		return "(legenda vazia — quem, o quê, onde e quando faltam)"
	}
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

// Avaliar pontua, monta a legenda e levanta alertas éticos. Foto manipulada
// ou sem consentimento nunca é publicável, por melhor que seja a nota.
func Avaliar(f Foto) Avaliacao {
	a := Avaliacao{Foto: f, Legenda: legenda(f), Publicavel: true}
	a.Pontos = clamp(f.NotaTecnica, 0, 10)*4 + clamp(f.NotaNarrativa, 0, 10)*6
	for _, campo := range []struct{ nome, valor string }{
		{"quem", f.Quem}, {"o quê", f.OQue}, {"onde", f.Onde}, {"quando", f.Quando}} {
		if strings.TrimSpace(campo.valor) == "" {
			a.Alertas = append(a.Alertas, "legenda sem "+campo.nome)
			a.Pontos -= 8
		}
	}
	if !f.Consentimento {
		a.Alertas = append(a.Alertas, "sem consentimento registrado — não publicar rosto identificável")
		a.Publicavel = false
	}
	if f.Manipulada {
		a.Alertas = append(a.Alertas, "imagem manipulada além do ajuste básico — fora da edição jornalística")
		a.Publicavel = false
	}
	if strings.TrimSpace(f.Contexto) == "" {
		a.Alertas = append(a.Alertas, "sem contexto: risco de leitura fora da cena real")
		a.Pontos -= 6
	}
	if a.Pontos < 0 {
		a.Pontos = 0
	}
	return a
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Editar ordena a folha de contato: publicáveis primeiro, por pontos;
// desempate estável pelo id, para a edição ser reproduzível.
func Editar(p Pauta) []Avaliacao {
	out := make([]Avaliacao, 0, len(p.Fotos))
	for _, f := range p.Fotos {
		out = append(out, Avaliar(f))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Publicavel != out[j].Publicavel {
			return out[i].Publicavel
		}
		if out[i].Pontos != out[j].Pontos {
			return out[i].Pontos > out[j].Pontos
		}
		return out[i].Foto.ID < out[j].Foto.ID
	})
	return out
}

func Relatorio(p Pauta) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Pauta: %s (%s) — %s\n\nShot list:\n", p.Titulo, p.Tema, p.Data)
	for i, s := range ShotList(p) {
		fmt.Fprintf(&b, "  %d. %s\n", i+1, s)
	}
	b.WriteString("\nFolha de contato editada (lápis vermelho = alerta):\n")
	pub := 0
	for _, a := range Editar(p) {
		marca := "✓"
		if !a.Publicavel {
			marca = "✕"
		} else {
			pub++
		}
		fmt.Fprintf(&b, "  %s %s %s — %d pts\n     %s\n", marca, a.Foto.ID, a.Foto.Arquivo, a.Pontos, a.Legenda)
		for _, al := range a.Alertas {
			fmt.Fprintf(&b, "     ✎ %s\n", al)
		}
	}
	fmt.Fprintf(&b, "\nPublicáveis: %d de %d. A decisão final é do editor humano; o agente só marca a folha.\n", pub, len(p.Fotos))
	return b.String()
}
