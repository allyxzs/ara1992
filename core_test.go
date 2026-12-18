package main

import (
	"strings"
	"testing"
)

func TestDemoPressureAltitude(t *testing.T) {
	r, err := convert(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.MinutesLow != 42 { // 120/3=40, +5% at 800 m
		t.Fatalf("minutes = %v, want 42", r.MinutesLow)
	}
	if !strings.Contains(r.AltitudeAdjustment, "+5%") {
		t.Fatalf("adjustment = %q", r.AltitudeAdjustment)
	}
}

func TestPressureSeaLevel(t *testing.T) {
	r, _ := convert(Input{Food: "beans", ConventionalMinutes: 90, Target: "pressure"})
	if r.MinutesLow != 30 {
		t.Fatalf("minutes = %v, want 30", r.MinutesLow)
	}
}

func TestSlowBands(t *testing.T) {
	lo, _ := convert(Input{ConventionalMinutes: 120, Target: "slow_low"})
	if lo.MinutesLow != 480 || lo.MinutesHigh != 600 {
		t.Fatalf("slow low = %v-%v", lo.MinutesLow, lo.MinutesHigh)
	}
	hi, _ := convert(Input{ConventionalMinutes: 20, Target: "slow_high"})
	if hi.MinutesLow != 90 || hi.MinutesHigh != 120 {
		t.Fatalf("slow high = %v-%v", hi.MinutesLow, hi.MinutesHigh)
	}
}

func TestQuickReleaseWarning(t *testing.T) {
	r, _ := convert(Input{ConventionalMinutes: 60, Target: "pressure", NaturalRelease: false})
	found := false
	for _, w := range r.Warnings {
		if strings.Contains(w, "Quick release") {
			found = true
		}
	}
	if !found {
		t.Fatal("missing quick-release warning")
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []Input{
		{ConventionalMinutes: 0, Target: "pressure"},
		{ConventionalMinutes: 60, Target: "microwave"},
		{ConventionalMinutes: 60, Target: "pressure", AltitudeM: 9000},
	} {
		if _, err := convert(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "slow low") {
		t.Fatal("grafico not deterministic")
	}
}
