package main

import (
	"fmt"
	"math"
)

// Input is the JSON body for the convert command / POST /api/convert.
type Input struct {
	Food                string  `json:"food"`
	ConventionalMinutes float64 `json:"conventional_minutes"`
	Target              string  `json:"target"`
	AltitudeM           float64 `json:"altitude_m"`
	NaturalRelease      bool    `json:"natural_release"`
}

// Result is the converted plan.
type Result struct {
	Food                string   `json:"food"`
	Target              string   `json:"target"`
	ConventionalMinutes float64  `json:"conventional_minutes"`
	ConvertedMinutes    string   `json:"converted_minutes"`
	MinutesLow          float64  `json:"minutes_low"`
	MinutesHigh         float64  `json:"minutes_high"`
	AltitudeAdjustment  string   `json:"altitude_adjustment"`
	LiquidNote          string   `json:"liquid_note"`
	ReleaseNote         string   `json:"release_note"`
	Warnings            []string `json:"warnings"`
}

func demoInput() Input {
	return Input{Food: "beef stew", ConventionalMinutes: 120, Target: "pressure",
		AltitudeM: 800, NaturalRelease: true}
}

func slowRange(conv float64, high bool) (float64, float64) {
	// Classic conversion bands (conventional minutes -> slow-cooker minutes).
	switch {
	case conv <= 30:
		if high {
			return 90, 120
		}
		return 240, 360
	case conv <= 60:
		if high {
			return 120, 180
		}
		return 360, 480
	case conv <= 120:
		if high {
			return 240, 300
		}
		return 480, 600
	default:
		if high {
			return 300, 360
		}
		return 600, 720
	}
}

func convert(in Input) (Result, error) {
	if in.ConventionalMinutes <= 0 || in.ConventionalMinutes > 24*60 {
		return Result{}, fmt.Errorf("conventional_minutes must be between 1 and 1440")
	}
	if in.AltitudeM < 0 || in.AltitudeM > 6000 {
		return Result{}, fmt.Errorf("altitude_m must be between 0 and 6000")
	}
	food := in.Food
	if food == "" {
		food = "dish"
	}
	r := Result{Food: food, Target: in.Target, ConventionalMinutes: in.ConventionalMinutes,
		Warnings: []string{}}
	switch in.Target {
	case "pressure":
		mins := math.Max(2, in.ConventionalMinutes/3)
		adj := "none (below 600 m)"
		if in.AltitudeM > 600 {
			steps := math.Ceil((in.AltitudeM - 600) / 300)
			factor := 1 + 0.05*steps
			mins *= factor
			adj = fmt.Sprintf("+%g%% for altitude", steps*5)
		}
		r.MinutesLow = math.Round(mins)
		r.MinutesHigh = r.MinutesLow
		r.AltitudeAdjustment = adj
		r.LiquidNote = "at least the manufacturer's minimum liquid (often 250 ml); food covered only as the manual allows"
		if in.NaturalRelease {
			r.ReleaseNote = "natural release 10-15 min, then vent remaining steam away from face and hands"
		} else {
			r.ReleaseNote = "quick release only if the manual allows it for this food; keep hands and face clear of the vent"
			r.Warnings = append(r.Warnings,
				"Quick release can foam and clog the valve with beans, grains and soups - check the manual.")
		}
		r.Warnings = append(r.Warnings,
			"Never fill past the manufacturer's max line (less for foaming foods) and never force the lid.")
	case "slow_low", "slow_high":
		lo, hi := slowRange(in.ConventionalMinutes, in.Target == "slow_high")
		r.MinutesLow, r.MinutesHigh = lo, hi
		r.AltitudeAdjustment = "not applied to slow cooking; allow extra time and check doneness"
		r.LiquidNote = "slow cookers keep moisture: reduce added liquid by about 1/3 versus stovetop"
		r.ReleaseNote = "no pressure to release; lift the lid away from your face (steam)"
		r.Warnings = append(r.Warnings,
			"Do not start from frozen meat in a slow cooker; thaw first and keep the lid closed.")
	default:
		return Result{}, fmt.Errorf("target must be pressure, slow_low or slow_high")
	}
	if r.MinutesLow == r.MinutesHigh {
		r.ConvertedMinutes = fmt.Sprintf("%g", r.MinutesLow)
	} else {
		r.ConvertedMinutes = fmt.Sprintf("%g-%g", r.MinutesLow, r.MinutesHigh)
	}
	return r, nil
}
