package main

import "strings"
import "testing"

func TestShotListClima(t *testing.T) {
	s := ShotList(PautaDemo())
	if len(s) != 7 || !strings.Contains(s[5], "escala") {
		t.Fatalf("shot list inesperada: %v", s)
	}
}
func TestLegendaCompleta(t *testing.T) {
	a := Avaliar(PautaDemo().Fotos[0])
	if !strings.Contains(a.Legenda, "Dona Rita") || !strings.Contains(a.Legenda, "leito do rio Verde") || a.Pontos != 96 {
		t.Fatalf("legenda/pontos: %s %d", a.Legenda, a.Pontos)
	}
}
func TestSemConsentimentoBarra(t *testing.T) {
	a := Avaliar(PautaDemo().Fotos[1])
	if a.Publicavel {
		t.Fatal("sem consentimento tinha de barrar")
	}
}
func TestManipuladaBarra(t *testing.T) {
	if Avaliar(PautaDemo().Fotos[2]).Publicavel {
		t.Fatal("manipulada tinha de barrar")
	}
}
func TestLegendaIncompletaDesconta(t *testing.T) {
	a := Avaliar(PautaDemo().Fotos[3])
	if a.Pontos != 62 || len(a.Alertas) != 2 {
		t.Fatalf("pontos/alertas: %d %v", a.Pontos, a.Alertas)
	}
}
func TestEditarOrdenaPublicaveisPrimeiro(t *testing.T) {
	avs := Editar(PautaDemo())
	if avs[0].Foto.ID != "F01" || avs[len(avs)-1].Publicavel {
		t.Fatalf("ordem: %+v", avs)
	}
}
func TestDemoDeterministica(t *testing.T) {
	if Relatorio(PautaDemo()) != Relatorio(PautaDemo()) {
		t.Fatal("demo não determinística")
	}
	if !strings.Contains(Relatorio(PautaDemo()), "Publicáveis: 3 de 5") {
		t.Fatal("placar da demo")
	}
}
func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.Contains(g, "F01") || !strings.HasSuffix(g, "</svg>\n") {
		t.Fatal("gráfico")
	}
}
