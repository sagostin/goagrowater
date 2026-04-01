package hydraulic

type PumpSpec struct {
	NominalFlowRateLH float64
	MaxFlowRateLH     float64
	NominalHeadM      float64
	MaxHeadM          float64
	NominalPowerKW    float64
	EfficiencyPct     float64
	NPSHRequiredM     float64
	SuctionLiftMaxM   float64
}

type PumpSelection struct {
	SelectedPump     PumpSpec
	RequiredFlowLH   float64
	RequiredHeadM    float64
	MotorPowerKW     float64
	ActualEfficiency float64
	NPSHAvailableM   float64
	IsNPSHOk         bool
}

func ComputePumpHeadRequired(flowRateLH float64, totalDynamicHeadM float64, suctionLiftM float64) float64 {
	return totalDynamicHeadM + suctionLiftM
}

func SelectPump(flowRateLH float64, headM float64) PumpSpec {
	pumps := []PumpSpec{
		{NominalFlowRateLH: 500, MaxFlowRateLH: 800, NominalHeadM: 30, MaxHeadM: 45, NominalPowerKW: 1.5, EfficiencyPct: 65, NPSHRequiredM: 3.0, SuctionLiftMaxM: 6.0},
		{NominalFlowRateLH: 1000, MaxFlowRateLH: 1500, NominalHeadM: 35, MaxHeadM: 50, NominalPowerKW: 2.2, EfficiencyPct: 70, NPSHRequiredM: 3.5, SuctionLiftMaxM: 6.0},
		{NominalFlowRateLH: 2000, MaxFlowRateLH: 3000, NominalHeadM: 40, MaxHeadM: 60, NominalPowerKW: 4.0, EfficiencyPct: 72, NPSHRequiredM: 4.0, SuctionLiftMaxM: 5.5},
		{NominalFlowRateLH: 4000, MaxFlowRateLH: 5500, NominalHeadM: 45, MaxHeadM: 65, NominalPowerKW: 7.5, EfficiencyPct: 75, NPSHRequiredM: 4.5, SuctionLiftMaxM: 5.0},
		{NominalFlowRateLH: 8000, MaxFlowRateLH: 10000, NominalHeadM: 50, MaxHeadM: 70, NominalPowerKW: 15.0, EfficiencyPct: 78, NPSHRequiredM: 5.0, SuctionLiftMaxM: 4.5},
		{NominalFlowRateLH: 15000, MaxFlowRateLH: 20000, NominalHeadM: 55, MaxHeadM: 80, NominalPowerKW: 30.0, EfficiencyPct: 80, NPSHRequiredM: 5.5, SuctionLiftMaxM: 4.0},
	}

	for _, pump := range pumps {
		if flowRateLH <= pump.MaxFlowRateLH && headM <= pump.MaxHeadM {
			return pump
		}
	}
	return pumps[len(pumps)-1]
}

func ComputeMotorPower(flowRateLH float64, totalHeadM float64, efficiencyPct float64) float64 {
	if flowRateLH <= 0 || totalHeadM <= 0 {
		return 0
	}
	flowM3S := flowRateLH / 1000.0 / 3600.0
	powerW := (WaterDensity * Gravity * flowM3S * totalHeadM) / (efficiencyPct / 100)
	return powerW / 1000
}

func ComputeNPSHA(suctionLiftM float64, suctionPipeLengthM float64, atmosphericPressureM float64, frictionLossSuctionM float64) float64 {
	return atmosphericPressureM - suctionLiftM - frictionLossSuctionM
}

func CheckNPSH(npshAvailable, npshRequired float64) bool {
	return npshAvailable >= npshRequired+0.5
}
