package main

// Demo determinística e offline: pauta fictícia fixa, data de referência fixa.
func PautaDemo() Pauta {
	return Pauta{Titulo: "O rio que encolheu", Tema: "clima e rio", Data: "2026-12-10", Fotos: []Foto{
		{ID: "F01", Arquivo: "rio_001.jpg", Quem: "Dona Rita, pescadora", OQue: "arrasta a canoa sobre a lama seca", Onde: "leito do rio Verde, margem sul", Quando: "10 de dezembro de 2026", Consentimento: true, Contexto: "seca histórica; nível 2,1 m abaixo da média", NotaTecnica: 9, NotaNarrativa: 10},
		{ID: "F02", Arquivo: "rio_014.jpg", Quem: "crianças da comunidade", OQue: "brincam no leito seco", Onde: "rio Verde", Quando: "10 de dezembro de 2026", Consentimento: false, Contexto: "menores sem autorização dos responsáveis", NotaTecnica: 8, NotaNarrativa: 9},
		{ID: "F03", Arquivo: "rio_022.jpg", Quem: "o leito rachado do rio", OQue: "se estende até o horizonte", Onde: "ponte velha, km 12", Quando: "10 de dezembro de 2026", Consentimento: true, Manipulada: true, Contexto: "céu substituído na pós", NotaTecnica: 10, NotaNarrativa: 8},
		{ID: "F04", Arquivo: "rio_031.jpg", Quem: "Seu Aldo", OQue: "mostra a marca da água de 2019 no pilar", Onde: "", Quando: "10 de dezembro de 2026", Consentimento: true, Contexto: "", NotaTecnica: 7, NotaNarrativa: 8},
		{ID: "F05", Arquivo: "rio_040.jpg", Quem: "redes vazias penduradas", OQue: "secam ao sol da tarde", Onde: "porto da comunidade", Quando: "10 de dezembro de 2026", Consentimento: true, Contexto: "fecho da matéria", NotaTecnica: 8, NotaNarrativa: 7},
	}}
}
