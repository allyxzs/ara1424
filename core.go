package main

import (
	"errors"
	"math"
)

// Gravity-assist (patched-conic, planar) core.

type Input struct {
	Mu              float64 `json:"mu_km3_s2"`
	PlanetRadius    float64 `json:"planet_radius_km"`
	VInf            float64 `json:"v_inf_km_s"`
	PeriapsisAlt    float64 `json:"periapsis_alt_km"`
	PlanetVelocity  float64 `json:"planet_velocity_km_s"`
	IncomingAngleDeg float64 `json:"incoming_angle_deg"`
}

type Result struct {
	TurningAngleDeg   float64 `json:"turning_angle_deg"`
	ExitVInf          float64 `json:"exit_v_inf_km_s"`
	HelioBefore       float64 `json:"helio_speed_before_km_s"`
	HelioAfter        float64 `json:"helio_speed_after_km_s"`
	HelioDeltaV       float64 `json:"helio_delta_v_km_s"`
	MaxTurningDeg     float64 `json:"max_turning_deg"`
	PeriapsisFor60Deg float64 `json:"periapsis_for_60deg_km"`
	Verdict           string  `json:"verdict"`
}

var DemoInput = Input{Mu: 398600.4418, PlanetRadius: 6371, VInf: 6, PeriapsisAlt: 500,
	PlanetVelocity: 29.78, IncomingAngleDeg: 120}

func turningDeg(mu, rp, vInf float64) float64 {
	e := 1 + rp*vInf*vInf/mu
	return 2 * math.Asin(1/e) * 180 / math.Pi
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

func Analyze(in Input) (Result, error) {
	for name, v := range map[string]float64{
		"mu_km3_s2": in.Mu, "planet_radius_km": in.PlanetRadius, "v_inf_km_s": in.VInf,
		"periapsis_alt_km": in.PeriapsisAlt, "planet_velocity_km_s": in.PlanetVelocity,
	} {
		if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return Result{}, errors.New(name + " must be a positive number")
		}
	}
	if in.IncomingAngleDeg < 0 || in.IncomingAngleDeg > 180 {
		return Result{}, errors.New("incoming_angle_deg must be between 0 and 180")
	}
	rp := in.PlanetRadius + in.PeriapsisAlt
	delta := turningDeg(in.Mu, rp, in.VInf)
	// Planet velocity along +x; incoming v-inf at the given angle from +x.
	// The flyby rotates v-inf by delta toward +x (prograde assist geometry).
	thIn := in.IncomingAngleDeg * math.Pi / 180
	thOut := thIn - delta*math.Pi/180
	before := math.Hypot(in.PlanetVelocity+in.VInf*math.Cos(thIn), in.VInf*math.Sin(thIn))
	after := math.Hypot(in.PlanetVelocity+in.VInf*math.Cos(thOut), in.VInf*math.Sin(thOut))
	// Periapsis altitude giving a 60-degree turn: e = 1/sin(30deg) = 2.
	rp60 := (1/math.Sin(math.Pi/6) - 1) * in.Mu / (in.VInf * in.VInf)
	verdict := "gain"
	if after < before {
		verdict = "loss"
	}
	return Result{
		TurningAngleDeg:   round(delta, 3),
		ExitVInf:          round(in.VInf, 4),
		HelioBefore:       round(before, 4),
		HelioAfter:        round(after, 4),
		HelioDeltaV:       round(after-before, 4),
		MaxTurningDeg:     round(turningDeg(in.Mu, in.PlanetRadius+300, in.VInf), 3),
		PeriapsisFor60Deg: round(rp60-in.PlanetRadius, 1),
		Verdict:           verdict,
	}, nil
}
