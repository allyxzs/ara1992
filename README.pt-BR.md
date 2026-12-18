# ara1992 · Slow Cooker and Pressure Cooker Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Converta tempos convencionais para pressão ou cozimento lento — com o manômetro à vista.**

## O que faz

Converte um tempo de cozimento convencional para minutos na pressão (com ajuste de altitude) ou faixas do cozimento lento baixo/alto, com orientação de líquido e liberação de pressão.

## Demo (determinística, offline)

```bash
./bin/ara1992 demo
./bin/ara1992 convert exemplo/convert.json
```

```json
{
  "food": "beef stew",
  "target": "pressure",
  "conventional_minutes": 120,
  "converted_minutes": "42",
  "minutes_low": 42,
  "minutes_high": 42,
  "altitude_adjustment": "+5% for altitude",
  "liquid_note": "at least the manufacturer's minimum liquid (often 250 ml); food covered only as the manual allows",
  "release_note": "natural release 10-15 min, then vent remaining steam away from face and hands",
  "warnings": [
    "Never fill past the manufacturer's max line (less for foaming foods) and never force the lid."
  ]
}
```

![Print da interface](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1992 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1992 serve        # http://127.0.0.1:19920
./bin/ara1992 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês por padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1992","porta":19920}` |
| `GET /api/demo` | resultado da demo determinística |
| `POST /api/convert` | cálculo principal, corpo JSON como `exemplo/convert.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos do núcleo, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local e privado: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

O manual do fabricante sempre vence: limite de enchimento, líquido mínimo, cuidados com borracha e válvula e método de liberação do seu modelo exato prevalecem sobre qualquer coisa aqui. Nunca force a tampa, nunca encha demais (especialmente alimentos que espumam, como feijão e grãos), mantenha rosto e mãos longe da saída de vapor e não use panela danificada. Conversões são ponto de partida — confira o ponto e temperaturas internas seguras.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (19xx — Comida, Sabor & Origens).
