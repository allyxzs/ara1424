package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printResult(in Input) error {
	r, err := Analyze(in)
	if err != nil {
		return err
	}
	fmt.Printf("turning_angle_deg: %.3f\n", r.TurningAngleDeg)
	fmt.Printf("exit_v_inf_km_s: %.4f\n", r.ExitVInf)
	fmt.Printf("helio_speed_before_km_s: %.4f\n", r.HelioBefore)
	fmt.Printf("helio_speed_after_km_s: %.4f\n", r.HelioAfter)
	fmt.Printf("helio_delta_v_km_s: %.4f\n", r.HelioDeltaV)
	fmt.Printf("max_turning_deg: %.3f\n", r.MaxTurningDeg)
	fmt.Printf("periapsis_for_60deg_km: %.1f\n", r.PeriapsisFor60Deg)
	fmt.Printf("verdict: %s\n", r.Verdict)
	return nil
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, x := range args {
		if x == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	head := map[string]string{
		"en": "Gravity Assist Simulator — Earth flyby demo",
		"pt": "Simulador de Assistência Gravitacional — sobrevoo da Terra",
		"es": "Simulador de Asistencia Gravitacional — sobrevuelo de la Tierra",
	}[lang]
	if head == "" {
		fmt.Fprintln(os.Stderr, "usage: --lang en|pt|es")
		os.Exit(2)
	}
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Println("usage: ara1424 demo|assist <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		return
	}
	var err error
	switch args[0] {
	case "--version":
		fmt.Println("ara1424 1.0.0")
	case "demo":
		fmt.Println(head)
		err = printResult(DemoInput)
	case "assist":
		var data []byte
		if len(args) > 1 {
			data, err = os.ReadFile(args[1])
		}
		if err == nil {
			var in Input
			if err = json.Unmarshal(data, &in); err == nil {
				err = printResult(in)
			}
		}
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		err = os.WriteFile(path, []byte(ChartSVG()), 0o644)
		if err == nil {
			fmt.Println(path)
		}
	case "serve":
		err = serve()
	default:
		fmt.Fprintln(os.Stderr, "unknown command")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
