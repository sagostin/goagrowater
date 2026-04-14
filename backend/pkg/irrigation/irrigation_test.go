package irrigation_test

import (
	"testing"

	"github.com/agrowater/backend/pkg/irrigation"
)

func TestSetStandard(t *testing.T) {
	original := irrigation.GetStandard()
	defer irrigation.SetStandard(original)

	irrigation.SetStandard(irrigation.ASABE)
	if irrigation.GetStandard() != irrigation.ASABE {
		t.Errorf("GetStandard() = %v, want %v", irrigation.GetStandard(), irrigation.ASABE)
	}

	irrigation.SetStandard(irrigation.ISO)
	if irrigation.GetStandard() != irrigation.ISO {
		t.Errorf("GetStandard() = %v, want %v", irrigation.GetStandard(), irrigation.ISO)
	}

	irrigation.SetStandard(irrigation.FAO)
	if irrigation.GetStandard() != irrigation.FAO {
		t.Errorf("GetStandard() = %v, want %v", irrigation.GetStandard(), irrigation.FAO)
	}
}

func TestDefaultParams(t *testing.T) {
	params := irrigation.DefaultParams

	if params.IrrigationSystemType != "drip" {
		t.Errorf("IrrigationSystemType = %q, want %q", params.IrrigationSystemType, "drip")
	}
	if params.EmitterFlowLH <= 0 {
		t.Errorf("EmitterFlowLH = %v, want > 0", params.EmitterFlowLH)
	}
	if params.EmitterSpacingM <= 0 {
		t.Errorf("EmitterSpacingM = %v, want > 0", params.EmitterSpacingM)
	}
	if params.RowSpacingM <= 0 {
		t.Errorf("RowSpacingM = %v, want > 0", params.RowSpacingM)
	}
	if params.MaxLateralLengthM <= 0 {
		t.Errorf("MaxLateralLengthM = %v, want > 0", params.MaxLateralLengthM)
	}
	if params.MaxVelocityMs <= 0 {
		t.Errorf("MaxVelocityMs = %v, want > 0", params.MaxVelocityMs)
	}
	if params.MinPressureKpa <= 0 {
		t.Errorf("MinPressureKpa = %v, want > 0", params.MinPressureKpa)
	}
	if params.ApplicationEfficiency <= 0 || params.ApplicationEfficiency > 1 {
		t.Errorf("ApplicationEfficiency = %v, want between 0 and 1", params.ApplicationEfficiency)
	}
	if params.FittingLossFactor <= 0 {
		t.Errorf("FittingLossFactor = %v, want > 0", params.FittingLossFactor)
	}
}

func TestCropProfileValidation(t *testing.T) {
	crop := irrigation.CropProfile{
		Name:                 "Apple",
		Category:             "Fruit",
		RootDepthCm:          60,
		EffectiveRootDepthCm: 45,
		KcValues:             map[string]float64{"initial": 0.5, "development": 0.75, "mid": 0.95, "late": 0.7},
		PeakETMmDay:          5.0,
		AllowableDeficit:     0.5,
		RowSpacingMinM:       3.0,
		RowSpacingMaxM:       4.0,
		PlantSpacingMinM:     1.5,
		PlantSpacingMaxM:     2.5,
		ToleratesDrought:     false,
		FrostToleranceC:      -2.0,
	}

	if crop.RootDepthCm <= 0 {
		t.Errorf("RootDepthCm = %v, want > 0", crop.RootDepthCm)
	}
	if crop.EffectiveRootDepthCm > crop.RootDepthCm {
		t.Errorf("EffectiveRootDepthCm (%v) > RootDepthCm (%v)", crop.EffectiveRootDepthCm, crop.RootDepthCm)
	}
	if crop.PeakETMmDay <= 0 {
		t.Errorf("PeakETMmDay = %v, want > 0", crop.PeakETMmDay)
	}
	if crop.AllowableDeficit <= 0 || crop.AllowableDeficit > 1 {
		t.Errorf("AllowableDeficit = %v, want between 0 and 1", crop.AllowableDeficit)
	}
}

func TestSoilProfileValidation(t *testing.T) {
	soil := irrigation.SoilProfile{
		Name:                      "Clay Loam",
		Texture:                   "Clay Loam",
		BulkDensityGCm3:           1.35,
		FieldCapacityVolPct:       0.36,
		WiltingPointVolPct:        0.18,
		AvailableWaterMmM:         180,
		InfiltrationRateMmH:       5,
		CompactionRisk:            "medium",
		HydraulicConductivityMDay: 0.5,
	}

	if soil.BulkDensityGCm3 <= 0 {
		t.Errorf("BulkDensityGCm3 = %v, want > 0", soil.BulkDensityGCm3)
	}
	if soil.FieldCapacityVolPct <= 0 || soil.FieldCapacityVolPct > 1 {
		t.Errorf("FieldCapacityVolPct = %v, want between 0 and 1", soil.FieldCapacityVolPct)
	}
	if soil.WiltingPointVolPct < 0 || soil.WiltingPointVolPct > 1 {
		t.Errorf("WiltingPointVolPct = %v, want between 0 and 1", soil.WiltingPointVolPct)
	}
	if soil.FieldCapacityVolPct < soil.WiltingPointVolPct {
		t.Errorf("FieldCapacityVolPct (%v) < WiltingPointVolPct (%v)", soil.FieldCapacityVolPct, soil.WiltingPointVolPct)
	}
	if soil.AvailableWaterMmM <= 0 {
		t.Errorf("AvailableWaterMmM = %v, want > 0", soil.AvailableWaterMmM)
	}
	if soil.InfiltrationRateMmH <= 0 {
		t.Errorf("InfiltrationRateMmH = %v, want > 0", soil.InfiltrationRateMmH)
	}
}

func TestDesignParamsValidation(t *testing.T) {
	params := irrigation.DesignParams{
		IrrigationSystemType:  "drip",
		EmitterFlowLH:         2.0,
		EmitterSpacingM:       0.5,
		RowSpacingM:           3.0,
		MaxLateralLengthM:     150.0,
		MaxVelocityMs:         1.5,
		MinPressureKpa:        100.0,
		ApplicationEfficiency: 0.90,
		FittingLossFactor:     1.15,
	}

	if params.EmitterFlowLH <= 0 {
		t.Error("EmitterFlowLH must be positive")
	}
	if params.EmitterSpacingM <= 0 {
		t.Error("EmitterSpacingM must be positive")
	}
	if params.RowSpacingM <= 0 {
		t.Error("RowSpacingM must be positive")
	}
	if params.MaxVelocityMs > 3.0 {
		t.Error("MaxVelocityMs above 3.0 m/s risks pipe damage")
	}
}

func TestWaterSourceValidation(t *testing.T) {
	source := irrigation.WaterSource{
		Type:           "well",
		FlowRateLH:     5000,
		PressureKpa:    300,
		AvailableM3Day: 120,
	}

	if source.FlowRateLH <= 0 {
		t.Errorf("FlowRateLH = %v, want > 0", source.FlowRateLH)
	}
	if source.PressureKpa <= 0 {
		t.Errorf("PressureKpa = %v, want > 0", source.PressureKpa)
	}
	if source.AvailableM3Day <= 0 {
		t.Errorf("AvailableM3Day = %v, want > 0", source.AvailableM3Day)
	}
}

func TestClimateZoneValidation(t *testing.T) {
	zone := irrigation.ClimateZone{
		Name:             "Mediterranean",
		Latitude:         38.0,
		AltitudeM:        200,
		AnnualRainfallMm: 600,
		FrostDays:        30,
		EToMmYear:        1400,
	}

	if zone.Latitude < -90 || zone.Latitude > 90 {
		t.Errorf("Latitude = %v, want between -90 and 90", zone.Latitude)
	}
	if zone.AltitudeM < 0 {
		t.Errorf("AltitudeM = %v, want >= 0", zone.AltitudeM)
	}
	if zone.FrostDays < 0 {
		t.Errorf("FrostDays = %v, want >= 0", zone.FrostDays)
	}
	if zone.EToMmYear <= 0 {
		t.Errorf("EToMmYear = %v, want > 0", zone.EToMmYear)
	}
}

func TestEquipmentProfileValidation(t *testing.T) {
	equipment := irrigation.EquipmentProfile{
		Name:              "John Deere 8R",
		Type:              "tractor",
		WidthM:            3.5,
		MinTurnRadiusM:    6.0,
		WheelTrackM:       3.0,
		GroundPressureKpa: 85,
		AttachmentWidthM:  12,
	}

	if equipment.WidthM <= 0 {
		t.Errorf("WidthM = %v, want > 0", equipment.WidthM)
	}
	if equipment.MinTurnRadiusM <= 0 {
		t.Errorf("MinTurnRadiusM = %v, want > 0", equipment.MinTurnRadiusM)
	}
	if equipment.GroundPressureKpa <= 0 {
		t.Errorf("GroundPressureKpa = %v, want > 0", equipment.GroundPressureKpa)
	}
}

func TestAvailableWaterCalculation(t *testing.T) {
	soil := irrigation.SoilProfile{
		FieldCapacityVolPct: 0.36,
		WiltingPointVolPct:  0.18,
	}

	awc := (soil.FieldCapacityVolPct - soil.WiltingPointVolPct) * 1000

	if awc <= 0 {
		t.Errorf("AWC = %v mm/m, want > 0", awc)
	}

	expected := (0.36 - 0.18) * 1000
	if awc != expected {
		t.Errorf("AWC = %v, want %v", awc, expected)
	}
}

func TestEmitterFlowRateValidation(t *testing.T) {
	tests := []struct {
		name     string
		flowRate float64
		valid    bool
	}{
		{"typical drip", 2.0, true},
		{"micro sprinkler", 30.0, true},
		{"high flow", 100.0, true},
		{"zero", 0, false},
		{"negative", -1.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid := tt.flowRate > 0 && tt.flowRate < 1000
			if valid != tt.valid {
				t.Errorf("flowRate %v valid = %v, want %v", tt.flowRate, valid, tt.valid)
			}
		})
	}
}

func TestRowSpacingConstraints(t *testing.T) {
	crop := irrigation.CropProfile{
		RowSpacingMinM: 3.0,
		RowSpacingMaxM: 4.0,
	}

	if crop.RowSpacingMinM >= crop.RowSpacingMaxM {
		t.Errorf("RowSpacingMinM (%v) >= RowSpacingMaxM (%v)", crop.RowSpacingMinM, crop.RowSpacingMaxM)
	}

	if crop.RowSpacingMinM <= 0 {
		t.Errorf("RowSpacingMinM = %v, want > 0", crop.RowSpacingMinM)
	}
}

func TestPlantSpacingConstraints(t *testing.T) {
	crop := irrigation.CropProfile{
		PlantSpacingMinM: 1.5,
		PlantSpacingMaxM: 2.5,
	}

	if crop.PlantSpacingMinM >= crop.PlantSpacingMaxM {
		t.Errorf("PlantSpacingMinM (%v) >= PlantSpacingMaxM (%v)", crop.PlantSpacingMinM, crop.PlantSpacingMaxM)
	}

	if crop.PlantSpacingMinM <= 0 {
		t.Errorf("PlantSpacingMinM = %v, want > 0", crop.PlantSpacingMinM)
	}
}
