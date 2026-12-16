![demo](assets/demo.gif)

# ARA 850 · Fotojornalismo Assistido

![logo](assets/logo.svg)

**A folha de contato na mesa, o lápis vermelho na mão — a edição é sua.**

Agente local e privado (Go, só biblioteca padrão) para a mesa do editor de fotografia: monta a shot list da pauta, ordena a folha de contato por força técnica e narrativa, escreve a legenda completa (quem, o quê, onde, quando) e marca a lápis vermelho o que a ética barra — foto sem consentimento ou manipulada nunca entra na edição, por melhor que seja a nota.

## O que faz

- **Shot list por tema** — abertura, personagem, ação, detalhe e fecho, com planos extras para clima/rio, escola, saúde etc.
- **Edição da folha de contato** — pontos = técnica×4 + narrativa×6, descontos por legenda incompleta e falta de contexto; publicáveis primeiro, ordem reproduzível.
- **Legenda completa** — montada dos campos quem/o quê/onde/quando, com alerta do que falta.
- **Checagem ética** — sem consentimento registrado ou com manipulação além do ajuste básico: barrada, com o motivo escrito.
- **Mesa do editor na web** — folhas de contato marcadas a lápis vermelho e lupa que segue o cursor, em `127.0.0.1:8500`.

## Demo (saída real, determinística e offline)

```text
Pauta: O rio que encolheu (clima e rio) — 2026-12-10

Shot list:
  1. abertura: plano geral que situa onde a história acontece
  2. personagem: retrato ambiental de quem vive a história
  3. ação: o momento decisivo, sem encenação
  4. detalhe: mãos, ferramenta ou objeto que carrega o sentido
  5. fecho: imagem de respiro que devolve o leitor ao lugar
  6. escala: referência humana diante da paisagem alterada
  7. antes/depois: mesmo ponto, luz parecida

Folha de contato editada (lápis vermelho = alerta):
  ✓ F01 rio_001.jpg — 96 pts
     Dona Rita, pescadora arrasta a canoa sobre a lama seca em leito do rio Verde, margem sul (10 de dezembro de 2026).
  ✓ F05 rio_040.jpg — 74 pts
     Redes vazias penduradas secam ao sol da tarde em porto da comunidade (10 de dezembro de 2026).
  ✓ F04 rio_031.jpg — 62 pts
     Seu Aldo mostra a marca da água de 2019 no pilar (10 de dezembro de 2026).
     ✎ legenda sem onde
     ✎ sem contexto: risco de leitura fora da cena real
  ✕ F03 rio_022.jpg — 88 pts
     O leito rachado do rio se estende até o horizonte em ponte velha, km 12 (10 de dezembro de 2026).
     ✎ imagem manipulada além do ajuste básico — fora da edição jornalística
  ✕ F02 rio_014.jpg — 86 pts
     Crianças da comunidade brincam no leito seco em rio Verde (10 de dezembro de 2026).
     ✎ sem consentimento registrado — não publicar rosto identificável

Publicáveis: 3 de 5. A decisão final é do editor humano; o agente só marca a folha.
```

![print da mesa do editor](assets/print.png)

![gráfico de pontos da folha](assets/grafico.svg)

## Como rodar

```bash
./bin/ara850 demo                      # pauta fictícia editada
./bin/ara850 pauta exemplo/pauta.json  # sua pauta: shot list + edição + alertas
./bin/ara850 grafico assets/grafico.svg
./bin/ara850 serve                     # mesa do editor em http://127.0.0.1:8500/
make check                             # testes + gráfico byte a byte
```

O formato da pauta está em `exemplo/pauta.json`: cada foto traz `quem`, `oque`, `onde`, `quando`, `consentimento`, `manipulada`, `contexto`, `notaTecnica` e `notaNarrativa` (0–10). As imagens em si nunca são lidas — só a descrição do editor.

## API JSON (só nesta máquina)

- `GET /api/health` → `{"ok":true,"agente":"ara850","porta":8500}`
- `GET /api/demo` → pauta, shot list, avaliações e relatório da demo
- `POST /api/editar` → recebe a pauta em JSON e devolve shot list, avaliações e relatório

## Testes

`go vet` + `go test ./...` cobrem shot list, legenda, barreiras éticas, ordenação, demo/gráfico determinísticos e o servidor (health, demo, POST, página, JSON inválido).

## Privacidade e ressalva

Nada sai da máquina: servidor só em `127.0.0.1`, sem rede externa, sem telemetria, zero dependências. O agente marca alertas; **quem decide publicar é o editor humano**, seguindo o código de ética da redação e a legislação sobre imagem e menores — a ferramenta não substitui esse juízo.

## Licença

MIT — Copyright (c) 2026 allyxzs.
