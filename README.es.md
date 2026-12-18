# ara1992 · Slow Cooker and Pressure Cooker Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Convierte tiempos convencionales a presión o cocción lenta — con el manómetro a la vista.**

## Qué hace

Convierte un tiempo de cocción convencional a minutos en olla a presión (con ajuste de altitud) o rangos de cocción lenta baja/alta, con orientación de líquido y liberación de presión.

## Demo (determinista, sin conexión)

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

![Captura de la interfaz](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1992 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1992 serve        # http://127.0.0.1:19920
./bin/ara1992 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1992","porta":19920}` |
| `GET /api/demo` | resultado de la demo determinista |
| `POST /api/convert` | cálculo principal, cuerpo JSON como `exemplo/convert.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos del núcleo, la validación, el determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local y privado: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

El manual del fabricante siempre gana: límite de llenado, líquido mínimo, cuidados de la junta y la válvula y método de liberación de tu modelo exacto prevalecen sobre todo lo aquí indicado. Nunca fuerces la tapa, nunca sobrellenes (especialmente alimentos que espuman, como frijoles y granos), mantén cara y manos lejos de la salida de vapor y no uses una olla dañada. Las conversiones son un punto de partida: verifica la cocción y temperaturas internas seguras.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (19xx — Comida, Sabor y Orígenes).
