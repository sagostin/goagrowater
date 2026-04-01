package hydraulic

import (
	"math"
)

const (
	WaterDensity       = 998.0    // kg/m³ at 20°C
	Gravity            = 9.81     // m/s²
	KinematicViscosity = 1.004e-6 // m²/s at 20°C
)

type PipeSpec struct {
	InnerDiameterMm float64
	OuterDiameterMm float64
	WallThicknessMm float64
	Material        string
	MaxPressureKpa  float64
}

var StandardPipeSizes = []PipeSpec{
	{InnerDiameterMm: 13.6, OuterDiameterMm: 16.0, WallThicknessMm: 1.2, Material: "PE", MaxPressureKpa: 400},
	{InnerDiameterMm: 17.6, OuterDiameterMm: 20.0, WallThicknessMm: 1.2, Material: "PE", MaxPressureKpa: 400},
	{InnerDiameterMm: 22.4, OuterDiameterMm: 25.0, WallThicknessMm: 1.3, Material: "PE", MaxPressureKpa: 400},
	{InnerDiameterMm: 28.0, OuterDiameterMm: 32.0, WallThicknessMm: 2.0, Material: "PE", MaxPressureKpa: 400},
	{InnerDiameterMm: 35.4, OuterDiameterMm: 40.0, WallThicknessMm: 2.3, Material: "PE", MaxPressureKpa: 400},
	{InnerDiameterMm: 44.2, OuterDiameterMm: 50.0, WallThicknessMm: 2.9, Material: "PE", MaxPressureKpa: 400},
	{InnerDiameterMm: 55.4, OuterDiameterMm: 63.0, WallThicknessMm: 3.8, Material: "PE", MaxPressureKpa: 400},
	{InnerDiameterMm: 70.2, OuterDiameterMm: 75.0, WallThicknessMm: 2.4, Material: "PVC", MaxPressureKpa: 1200},
	{InnerDiameterMm: 89.4, OuterDiameterMm: 110.0, WallThicknessMm: 10.3, Material: "PVC", MaxPressureKpa: 1200},
	{InnerDiameterMm: 111.2, OuterDiameterMm: 125.0, WallThicknessMm: 6.9, Material: "PVC", MaxPressureKpa: 1200},
	{InnerDiameterMm: 138.0, OuterDiameterMm: 160.0, WallThicknessMm: 11.0, Material: "PVC", MaxPressureKpa: 1200},
}

type FlowSegment struct {
	FlowRateLH       float64
	DiameterMm       float64
	LengthM          float64
	FittingCount     int
	FittingType      string
	ElevationChangeM float64
}

type PipeSizingResult struct {
	SelectedPipe        PipeSpec
	VelocityMs          float64
	ReynoldsNumber      float64
	FrictionFactor      float64
	FrictionLossM       float64
	FittingLossM        float64
	TotalLossM          float64
	PressureAtEndKpa    float64
	IsWithinMaxVelocity bool
	IsWithinMaxPressure bool
}

func HazenWilliams(flowRateLH float64, diameterMm float64, lengthM float64, cFactor float64) float64 {
	if flowRateLH <= 0 || diameterMm <= 0 || lengthM <= 0 {
		return 0
	}
	flowM3S := flowRateLH / 1000.0 / 3600.0
	diameterM := diameterMm / 1000.0
	hf := 10.67 * math.Pow(lengthM, 1.852) * math.Pow(flowM3S, 1.852) / math.Pow(cFactor, 1.852) / math.Pow(diameterM, 4.8705)
	return hf
}

func DarcyWeisbach(flowRateLH float64, diameterMm float64, lengthM float64) float64 {
	if flowRateLH <= 0 || diameterMm <= 0 || lengthM <= 0 {
		return 0
	}
	flowM3S := flowRateLH / 1000.0 / 3600.0
	diameterM := diameterMm / 1000.0
	velocity := flowM3S / (math.Pi * math.Pow(diameterM/2, 2))
	if velocity <= 0 {
		return 0
	}
	re := velocity * diameterM / KinematicViscosity
	var ff float64
	if re < 2300 {
		ff = 64 / re
	} else if re < 4000 {
		ff = 0.03
	} else {
		ff = 0.25 / math.Pow(math.Log10(0.0001513/re+1.11/(3.7*diameterM*1000)), 2)
	}
	hf := ff * (lengthM / diameterM) * (math.Pow(velocity, 2) / (2 * Gravity))
	return hf
}

func FittingLoss(fittingCount int, fittingType string, velocityMs float64) float64 {
	kvValues := map[string]float64{
		"elbow_90":    0.9,
		"elbow_45":    0.4,
		"tee_through": 0.6,
		"tee_branch":  1.8,
		"coupling":    0.3,
		"reducer":     0.5,
		"valve_gate":  0.2,
		"valve_globe": 10.0,
		"valve_ball":  0.3,
		"valve_check": 2.5,
		"entrance":    0.5,
		"exit":        1.0,
	}
	kv, ok := kvValues[fittingType]
	if !ok {
		kv = 1.0
	}
	h := kv * (math.Pow(velocityMs, 2) / (2 * Gravity))
	return float64(fittingCount) * h
}

func SelectPipe(flowRateLH float64, maxVelocityMs float64) PipeSpec {
	flowM3S := flowRateLH / 1000.0 / 3600.0
	minDiameter := math.Sqrt(4*flowM3S/(math.Pi*maxVelocityMs)) * 1000
	for _, pipe := range StandardPipeSizes {
		if pipe.InnerDiameterMm >= minDiameter {
			return pipe
		}
	}
	return StandardPipeSizes[len(StandardPipeSizes)-1]
}

func SizePipeSegment(seg FlowSegment, maxVelocityMs float64, standard string) PipeSizingResult {
	pipe := SelectPipe(seg.FlowRateLH, maxVelocityMs)
	flowM3S := seg.FlowRateLH / 1000.0 / 3600.0
	diameterM := pipe.InnerDiameterMm / 1000.0
	velocity := flowM3S / (math.Pi * math.Pow(diameterM/2, 2))

	var frictionLossM float64
	if standard == "FAO" || standard == "ISO" {
		frictionLossM = HazenWilliams(seg.FlowRateLH, pipe.InnerDiameterMm, seg.LengthM, 140)
	} else {
		frictionLossM = DarcyWeisbach(seg.FlowRateLH, pipe.InnerDiameterMm, seg.LengthM)
	}

	fittingLossM := FittingLoss(seg.FittingCount, seg.FittingType, velocity)
	totalLoss := frictionLossM + fittingLossM + seg.ElevationChangeM

	pressureEndKpa := 0.0
	if totalLoss > 0 {
		pressureEndKpa = totalLoss * WaterDensity * Gravity / 1000
	}

	return PipeSizingResult{
		SelectedPipe:        pipe,
		VelocityMs:          velocity,
		FrictionLossM:       frictionLossM,
		FittingLossM:        fittingLossM,
		TotalLossM:          totalLoss,
		PressureAtEndKpa:    pressureEndKpa,
		IsWithinMaxVelocity: velocity <= maxVelocityMs,
		IsWithinMaxPressure: pipe.MaxPressureKpa >= 200,
	}
}
