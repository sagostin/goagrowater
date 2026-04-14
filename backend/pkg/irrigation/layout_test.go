package irrigation_test

import (
	"testing"

	"github.com/agrowater/backend/pkg/irrigation"
)

func TestComputeRowLayoutBasic(t *testing.T) {
	input := irrigation.LayoutInput{
		ParcelAreaSqM:      10000,
		ParcelPerimeterM:   400,
		SlopeDegrees:       2.0,
		SlopeAspectDegrees: 180,
		SoilTypeID:         "soil-1",
		Crop: irrigation.CropProfile{
			Name:             "Apple",
			RowSpacingMinM:   3.0,
			RowSpacingMaxM:   4.0,
			PlantSpacingMinM: 1.5,
			PlantSpacingMaxM: 2.5,
		},
		Equipment: []irrigation.EquipmentProfile{
			{
				Name:           "Tractor",
				Type:           "tractor",
				WidthM:         2.5,
				MinTurnRadiusM: 5.0,
			},
		},
	}

	output := irrigation.ComputeRowLayout(input)

	if output.RowSpacingM <= 0 {
		t.Errorf("RowSpacingM = %v, want > 0", output.RowSpacingM)
	}
	if output.HeadlandWidthM <= 0 {
		t.Errorf("HeadlandWidthM = %v, want > 0", output.HeadlandWidthM)
	}
	if output.TotalRows <= 0 {
		t.Errorf("TotalRows = %v, want > 0", output.TotalRows)
	}
	if output.PlantsTotal <= 0 {
		t.Errorf("PlantsTotal = %v, want > 0", output.PlantsTotal)
	}
}

func TestComputeRowLayoutEquipmentWidth(t *testing.T) {
	input := irrigation.LayoutInput{
		ParcelAreaSqM:    10000,
		ParcelPerimeterM: 400,
		Crop: irrigation.CropProfile{
			RowSpacingMinM:   3.0,
			RowSpacingMaxM:   4.0,
			PlantSpacingMinM: 1.5,
		},
		Equipment: []irrigation.EquipmentProfile{
			{WidthM: 5.0, MinTurnRadiusM: 10.0},
		},
	}

	output := irrigation.ComputeRowLayout(input)

	if output.RowSpacingM < 5.5 {
		t.Errorf("RowSpacingM = %v, want >= 5.5 (equipment width + 0.5)", output.RowSpacingM)
	}
}

func TestComputeRowLayoutHeadlandMinWidth(t *testing.T) {
	input := irrigation.LayoutInput{
		ParcelAreaSqM:    5000,
		ParcelPerimeterM: 300,
		Crop: irrigation.CropProfile{
			RowSpacingMinM:   3.0,
			RowSpacingMaxM:   4.0,
			PlantSpacingMinM: 1.5,
		},
		Equipment: []irrigation.EquipmentProfile{
			{WidthM: 1.0, MinTurnRadiusM: 1.5},
		},
	}

	output := irrigation.ComputeRowLayout(input)

	if output.HeadlandWidthM < 3.0 {
		t.Errorf("HeadlandWidthM = %v, want >= 3.0 (minimum enforced)", output.HeadlandWidthM)
	}
}

func TestComputeRowLayoutSlopeAdjustment(t *testing.T) {
	input := irrigation.LayoutInput{
		ParcelAreaSqM:      10000,
		ParcelPerimeterM:   400,
		SlopeDegrees:       8.0,
		SlopeAspectDegrees: 90,
		Crop: irrigation.CropProfile{
			RowSpacingMinM:   3.0,
			RowSpacingMaxM:   4.0,
			PlantSpacingMinM: 1.5,
		},
		Equipment: []irrigation.EquipmentProfile{},
	}

	output := irrigation.ComputeRowLayout(input)

	if len(output.Warnings) == 0 {
		t.Error("Expected warning for slope > 5 degrees")
	}
}

func TestComputeRowLayoutSmallParcel(t *testing.T) {
	input := irrigation.LayoutInput{
		ParcelAreaSqM:    500,
		ParcelPerimeterM: 100,
		Crop: irrigation.CropProfile{
			RowSpacingMinM:   3.0,
			RowSpacingMaxM:   4.0,
			PlantSpacingMinM: 1.5,
		},
		Equipment: []irrigation.EquipmentProfile{
			{WidthM: 3.0, MinTurnRadiusM: 6.0},
		},
	}

	output := irrigation.ComputeRowLayout(input)

	if output.TotalRows < 1 {
		t.Errorf("TotalRows = %v, want >= 1 for small parcel", output.TotalRows)
	}
}

func TestAssessCompactionRisk(t *testing.T) {
	soil := irrigation.SoilProfile{
		Name:                "Clay",
		CompactionRisk:      "high",
		BulkDensityGCm3:     1.5,
		FieldCapacityVolPct: 0.40,
		WiltingPointVolPct:  0.22,
	}

	equipment := []irrigation.EquipmentProfile{
		{
			Name:              "Heavy Tractor",
			Type:              "tractor",
			WidthM:            3.5,
			GroundPressureKpa: 150,
		},
		{
			Name:              "Light Sprayer",
			Type:              "sprayer",
			WidthM:            2.0,
			GroundPressureKpa: 50,
		},
	}

	risks := irrigation.AssessCompactionRisk(soil, equipment, 10)

	if len(risks) != 2 {
		t.Errorf("len(risks) = %d, want 2", len(risks))
	}

	for _, risk := range risks {
		if risk.RiskLevel != "low" && risk.RiskLevel != "medium" && risk.RiskLevel != "high" {
			t.Errorf("RiskLevel = %q, want low/medium/high", risk.RiskLevel)
		}
	}
}

func TestAssessCompactionRiskNoEquipment(t *testing.T) {
	soil := irrigation.SoilProfile{
		Name:           "Sandy Loam",
		CompactionRisk: "low",
	}

	risks := irrigation.AssessCompactionRisk(soil, []irrigation.EquipmentProfile{}, 5)

	if len(risks) != 0 {
		t.Errorf("len(risks) = %d, want 0 for no equipment", len(risks))
	}
}

func TestNetPlantableArea(t *testing.T) {
	input := irrigation.LayoutInput{
		ParcelAreaSqM:      10000,
		ParcelPerimeterM:   400,
		SlopeDegrees:       1.0,
		SlopeAspectDegrees: 0,
		Crop: irrigation.CropProfile{
			RowSpacingMinM:   3.0,
			RowSpacingMaxM:   4.0,
			PlantSpacingMinM: 1.5,
		},
		Equipment: []irrigation.EquipmentProfile{},
	}

	output := irrigation.ComputeRowLayout(input)

	if output.NetPlantableAreaSqM > input.ParcelAreaSqM {
		t.Errorf("NetPlantableAreaSqM (%v) > ParcelAreaSqM (%v)", output.NetPlantableAreaSqM, input.ParcelAreaSqM)
	}

	if output.HeadlandAreaSqM < 0 {
		t.Errorf("HeadlandAreaSqM = %v, want >= 0", output.HeadlandAreaSqM)
	}
}
