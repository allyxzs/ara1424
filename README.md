# ARA 1424 · Gravity Assist Simulator

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="logo">

**Slingshot flybys: turning angle and free heliocentric delta-v.**

![print](assets/print.png)

## What it does

Patched-conic slingshot math: turning angle from periapsis and v-infinity, heliocentric speed before/after for a chosen approach geometry, max turn at 300 km and the periapsis that yields exactly 60°. The pink curve stage shows the bend; flip the incoming angle to 30° and the same flyby becomes a brake — geometry is everything.

![chart](assets/grafico.svg)

## Demo (real output)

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

## Run it

Standard library only, zero dependencies. The server binds to `127.0.0.1:14240` only.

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

## Tests

Tests cover the core math, the HTTP API and the three languages (EN/PT/ES dictionaries with identical keys, READMEs linked).

## Privacy

Local-first: no external network, no CDN, no telemetry. Your inputs never leave this machine.

## Honest limits

Patched-conic, planar, instant flyby: the planet is a fixed gravity well and its own velocity change is ignored. Real navigation needs full ephemerides.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
