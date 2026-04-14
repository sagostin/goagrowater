package standards

type FAO struct{}

func (f FAO) ID() string { return "FAO" }

func (f FAO) HazenWilliamsCFactor(pipeMaterial string, isNew bool) float64 {
	cfactors := map[string]map[bool]float64{
		"PVC":       {true: 150, false: 130},
		"PE":        {true: 140, false: 120},
		"galv":      {true: 120, false: 110},
		"concrete":  {true: 120, false: 110},
		"cast_iron": {true: 100, false: 90},
	}
	if m, ok := cfactors[pipeMaterial]; ok {
		return m[isNew]
	}
	return 140
}

func (f FAO) MaxVelocityMs(application string) float64 {
	velocities := map[string]float64{
		"suction":  1.5,
		"mainline": 2.0,
		"submain":  2.5,
		"lateral":  3.0,
	}
	if v, ok := velocities[application]; ok {
		return v
	}
	return 1.5
}

func (f FAO) ApplicationEfficiency(systemType string) float64 {
	efficiencies := map[string]float64{
		"drip":             0.90,
		"micro_sprinkler":  0.85,
		"surface":          0.60,
		"impact_sprinkler": 0.78,
		"center_pivot":     0.85,
		"subsurface_drip":  0.95,
	}
	if e, ok := efficiencies[systemType]; ok {
		return e
	}
	return 0.85
}

func (f FAO) EmitterPressureKpa(systemType string) float64 {
	pressures := map[string]float64{
		"drip":             70,
		"micro_sprinkler":  150,
		"impact_sprinkler": 250,
		"center_pivot":     200,
	}
	if p, ok := pressures[systemType]; ok {
		return p
	}
	return 70
}

func (f FAO) AllowableDepletionMad(cropCategory string) float64 {
	mad := map[string]float64{
		"vegetable":  0.25,
		"tree_fruit": 0.45,
		"berry":      0.35,
		"grape":      0.50,
		"grain":      0.50,
		"other":      0.40,
	}
	if m, ok := mad[cropCategory]; ok {
		return m
	}
	return 0.40
}

func (f FAO) RootDepthGuidelines(category string) (minCm, maxCm float64) {
	switch category {
	case "vegetable_shallow":
		return 30, 60
	case "vegetable_deep":
		return 60, 90
	case "small_fruit":
		return 40, 60
	case "tree_fruit":
		return 90, 150
	case "grape":
		return 100, 200
	case "alfalfa":
		return 150, 300
	default:
		return 60, 100
	}
}

func (f FAO) AvailableWaterMmM(soilTexture string) float64 {
	aw := map[string]float64{
		"sand":       60,
		"sandy_loam": 115,
		"loam":       175,
		"silt_loam":  225,
		"clay_loam":  175,
		"clay":       215,
		"sandy_clay": 150,
		"silty_clay": 180,
	}
	if a, ok := aw[soilTexture]; ok {
		return a
	}
	return 150
}

func (f FAO) InfiltrationRateMmH(soilTexture string) float64 {
	ir := map[string]float64{
		"sand":       35,
		"sandy_loam": 15,
		"loam":       7.5,
		"silt_loam":  5.5,
		"clay_loam":  3.0,
		"clay":       1.25,
		"sandy_clay": 5.0,
		"silty_clay": 2.0,
	}
	if i, ok := ir[soilTexture]; ok {
		return i
	}
	return 5.0
}

func (f FAO) FittingLossKV(fittingType string) float64 {
	kv := map[string]float64{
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
	if k, ok := kv[fittingType]; ok {
		return k
	}
	return 1.0
}

func (f FAO) ChristiansenUniformity(systemType string) float64 {
	cu := map[string]float64{
		"drip":             90,
		"micro_sprinkler":  85,
		"impact_sprinkler": 80,
	}
	if c, ok := cu[systemType]; ok {
		return c
	}
	return 85
}

func (f FAO) DistributionUniformity(systemType string) float64 {
	du := map[string]float64{
		"drip":             85,
		"micro_sprinkler":  80,
		"impact_sprinkler": 75,
	}
	if d, ok := du[systemType]; ok {
		return d
	}
	return 80
}

var FAOData = FAO{}
