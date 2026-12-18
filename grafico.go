package main

import "fmt"

// Deterministic SVG chart: turning angle vs periapsis altitude (demo planet).
func ChartSVG() string {
	alts := []float64{300, 1000, 3000, 10000, 30000}
	rows := ""
	mx := 0.0
	vals := make([]float64, len(alts))
	for i, alt := range alts {
		vals[i] = turningDeg(DemoInput.Mu, DemoInput.PlanetRadius+alt, DemoInput.VInf)
		if vals[i] > mx {
			mx = vals[i]
		}
	}
	for i, alt := range alts {
		y := 70 + i*54
		w := int(430 * vals[i] / mx)
		rows += fmt.Sprintf("<text x=\"24\" y=\"%d\" fill=\"#c9d6e2\" font-size=\"15\">alt %.0f km</text><rect x=\"250\" y=\"%d\" width=\"%d\" height=\"26\" rx=\"13\" fill=\"#f472b6\"/><text x=\"%d\" y=\"%d\" fill=\"#f2f6fb\" font-size=\"15\" font-weight=\"bold\">%.1f deg</text>",
			y+20, alt, y, w, 262+w, y+20, vals[i])
	}
	h := 70 + len(alts)*54 + 24
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 820 %d\" font-family=\"system-ui,sans-serif\"><rect width=\"820\" height=\"%d\" rx=\"24\" fill=\"#0a0f16\"/><text x=\"24\" y=\"42\" fill=\"#f2f6fb\" font-size=\"21\" font-weight=\"bold\">Turning angle vs periapsis altitude (Earth, v-inf 6 km/s)</text>%s</svg>\n", h, h, rows)
}
