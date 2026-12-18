package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func close(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestDemoTurningAngle(t *testing.T) {
	r, err := Analyze(DemoInput)
	if err != nil {
		t.Fatal(err)
	}
	close(t, r.TurningAngleDeg, 76.205, 0.01)
	close(t, r.ExitVInf, 6, 1e-9)
}

func TestDemoGain(t *testing.T) {
	r, _ := Analyze(DemoInput)
	close(t, r.HelioBefore, 27.279, 0.01)
	close(t, r.HelioAfter, 34.363, 0.01)
	close(t, r.HelioDeltaV, 7.083, 0.01)
	if r.Verdict != "gain" {
		t.Fatalf("verdict %s", r.Verdict)
	}
}

func TestBrakingGeometryLoses(t *testing.T) {
	in := DemoInput
	in.IncomingAngleDeg = 30
	r, _ := Analyze(in)
	if r.Verdict != "loss" || r.HelioDeltaV >= 0 {
		t.Fatalf("expected loss, got %+v", r)
	}
}

func TestHigherPeriapsisTurnsLess(t *testing.T) {
	near, _ := Analyze(DemoInput)
	far := DemoInput
	far.PeriapsisAlt = 20000
	r, _ := Analyze(far)
	if r.TurningAngleDeg >= near.TurningAngleDeg {
		t.Fatal("farther periapsis should turn less")
	}
	if near.MaxTurningDeg <= near.TurningAngleDeg {
		t.Fatal("max turning at 300 km should exceed demo turning")
	}
}

func TestPeriapsisFor60(t *testing.T) {
	r, _ := Analyze(DemoInput)
	in := DemoInput
	in.PeriapsisAlt = r.PeriapsisFor60Deg
	r2, err := Analyze(in)
	if err != nil {
		t.Fatal(err)
	}
	close(t, r2.TurningAngleDeg, 60, 0.1)
}

func TestValidation(t *testing.T) {
	for _, mutate := range []func(*Input){
		func(i *Input) { i.Mu = 0 },
		func(i *Input) { i.VInf = -1 },
		func(i *Input) { i.IncomingAngleDeg = 200 },
	} {
		in := DemoInput
		mutate(&in)
		if _, err := Analyze(in); err == nil {
			t.Fatal("expected error")
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "#f472b6") {
		t.Fatal("chart not deterministic / missing accent")
	}
}

func TestI18nSameKeyCount(t *testing.T) {
	counts := map[string]int{}
	for _, lang := range []string{"en", "pt", "es"} {
		marker := "\"" + lang + "\":{"
		start := strings.Index(pageHTML, marker)
		if start < 0 {
			t.Fatalf("missing %s dictionary", lang)
		}
		rest := pageHTML[start+len(marker):]
		end := strings.Index(rest, "},\"")
		if end < 0 {
			end = strings.Index(rest, "};")
		}
		counts[lang] = strings.Count(rest[:end], "\":\"")
	}
	if counts["en"] != counts["pt"] || counts["en"] != counts["es"] || counts["en"] < 20 {
		t.Fatalf("key counts %v", counts)
	}
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1424-lang"} {
		if !strings.Contains(pageHTML, token) {
			t.Fatalf("missing %s", token)
		}
	}
}

func TestReadmes(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", name, link)
			}
		}
	}
}
