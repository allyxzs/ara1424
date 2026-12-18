# ARA 1424 · Gravity Assist Simulator

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="logo">

**Sobrevuelos de honda: ángulo de desvío y delta-v heliocéntrico gratis.**

![print](assets/print.png)

## Qué hace

Matemáticas de honda en cónicas parcheadas: ángulo de desvío desde el periastro y el v-infinito, velocidad heliocéntrica antes/después para la geometría elegida, desvío máximo a 300 km y el periastro que da exactamente 60°. El escenario rosa muestra la curva; cambia el ángulo de entrada a 30° y el mismo sobrevuelo se vuelve freno — la geometría lo es todo.

![chart](assets/grafico.svg)

## Demo (salida real)

```
$ ./bin/ara1424 demo
Gravity Assist Simulator — Earth flyby demo
turning_angle_deg: 76.205
exit_v_inf_km_s: 6.0000
helio_speed_before_km_s: 27.2795
helio_speed_after_km_s: 34.3627
helio_delta_v_km_s: 7.0833
max_turning_deg: 77.221
periapsis_for_60deg_km: 4701.2
verdict: gain
```

## Cómo ejecutarlo

Solo biblioteca estándar, cero dependencias. El servidor escucha solo en `127.0.0.1:14240`.

```sh
./bin/ara1424 demo                 # deterministic offline demo
./bin/ara1424 assist exemplo/assist.json
./bin/ara1424 serve                # http://127.0.0.1:14240  (EN/PT/ES selector)
make check                        # tests + chart diff + demo + example
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1424","porta":14240}`
- `GET /api/demo` → fixed demo input + result
- `POST /api/assist` → JSON body with the input fields, JSON result with a `verdict` code

## Pruebas

Las pruebas cubren las matemáticas centrales, la API HTTP y los tres idiomas (diccionarios EN/PT/ES con las mismas claves, READMEs enlazados).

## Privacidad

Local y privado: sin red externa, sin CDN, sin telemetría. Tus entradas nunca salen de esta máquina.

## Límites honestos

Cónicas parcheadas, planar, sobrevuelo instantáneo: el planeta es un pozo fijo y se ignora su cambio de velocidad. La navegación real exige efemérides completas.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
