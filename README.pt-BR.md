# ARA 1424 · Gravity Assist Simulator

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="logo">

**Sobrevoos de estilingue: ângulo de desvio e delta-v heliocêntrico grátis.**

![print](assets/print.png)

## O que faz

Matemática de estilingue em cônicas remendadas: ângulo de desvio a partir do periastro e do v-infinito, velocidade heliocêntrica antes/depois para a geometria escolhida, desvio máximo a 300 km e o periastro que rende exatamente 60°. O palco rosa mostra a curva; mude o ângulo de entrada para 30° e o mesmo sobrevoo vira freio — geometria é tudo.

![chart](assets/grafico.svg)

## Demo (saída real)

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

## Como rodar

Só biblioteca padrão, zero dependências. O servidor escuta só em `127.0.0.1:14240`.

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

## Testes

Os testes cobrem a matemática central, a API HTTP e os três idiomas (dicionários EN/PT/ES com as mesmas chaves, READMEs linkados).

## Privacidade

Local e privado: sem rede externa, sem CDN, sem telemetria. Suas entradas nunca saem desta máquina.

## Limites honestos

Cônicas remendadas, planar, sobrevoo instantâneo: o planeta é um poço fixo e sua mudança de velocidade é ignorada. Navegação real exige efemérides completas.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
