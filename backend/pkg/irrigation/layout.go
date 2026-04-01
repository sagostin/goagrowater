package irrigation

import (
	"encoding/json"
	"fmt"
	"math"
)

type LayoutInput struct {
	ParcelAreaSqM      float64
	ParcelPerimeterM   float64
	SlopeDegrees       float64
	SlopeAspectDegrees float64
	SoilTypeID         string
	Crop               CropProfile
	Equipment          []EquipmentProfile
}

type LayoutOutput struct {
	RowDirectionDegrees float64
	RowSpacingM         float64
	PlantSpacingM       float64
	HeadlandWidthM      float64
	TotalRows           int
	RowLengthM          float64
	TotalRowLengthM     float64
	HeadlandAreaSqM     float64
	NetPlantableAreaSqM float64
	PlantsTotal         int
	Warnings            []string
	PathGeoJSON         []byte
}

func ComputeRowLayout(in LayoutInput) LayoutOutput {
	var warnings []string
	out := LayoutOutput{}

	rowSpacing := (in.Crop.RowSpacingMinM + in.Crop.RowSpacingMaxM) / 2
	plantSpacing := in.Crop.PlantSpacingMinM

	maxEquipmentWidth := 0.0
	maxTurnRadius := 0.0
	for _, eq := range in.Equipment {
		if eq.WidthM > maxEquipmentWidth {
			maxEquipmentWidth = eq.WidthM
		}
		if eq.MinTurnRadiusM > maxTurnRadius {
			maxTurnRadius = eq.MinTurnRadiusM
		}
	}

	if rowSpacing < maxEquipmentWidth+0.5 {
		rowSpacing = maxEquipmentWidth + 0.5
		warnings = append(warnings, "Row spacing increased to accommodate equipment width")
	}

	headlandWidth := maxTurnRadius * 1.2
	if headlandWidth < 3.0 {
		headlandWidth = 3.0
	}

	areaHa := in.ParcelAreaSqM / 10000
	rowsPerHa := 10000 / rowSpacing
	totalRows := int(float64(rowsPerHa) * areaHa)
	if totalRows < 1 {
		totalRows = 1
	}

	rowLength := math.Sqrt(in.ParcelAreaSqM)
	if in.ParcelPerimeterM > 0 && in.ParcelPerimeterM/4 < rowLength {
		rowLength = in.ParcelPerimeterM / 4
	}

	headlandPerimeter := 2 * rowLength * 2 * headlandWidth
	headlandArea := headlandPerimeter * headlandWidth
	netArea := in.ParcelAreaSqM - headlandArea
	if netArea < 0 {
		netArea = in.ParcelAreaSqM * 0.9
		warnings = append(warnings, "Parcel too small for standard headlands, reduced accordingly")
	}

	plantsPerRow := int(rowLength / plantSpacing)
	if plantsPerRow < 1 {
		plantsPerRow = 1
	}
	totalPlants := plantsPerRow * totalRows

	slopeDirection := in.SlopeAspectDegrees
	if in.SlopeDegrees > 5 {
		if math.Abs(in.SlopeAspectDegrees-90) < 30 || math.Abs(in.SlopeAspectDegrees-270) < 30 {
			rowDirection := 0.0
			if in.SlopeAspectDegrees > 180 {
				rowDirection = 180
			}
			if rowDirection != slopeDirection {
				warnings = append(warnings, "Row direction adjusted to follow contours for slope > 5°")
			}
			slopeDirection = rowDirection
		}
	}

	out = LayoutOutput{
		RowDirectionDegrees: slopeDirection,
		RowSpacingM:         rowSpacing,
		PlantSpacingM:       plantSpacing,
		HeadlandWidthM:      headlandWidth,
		TotalRows:           totalRows,
		RowLengthM:          rowLength,
		TotalRowLengthM:     float64(totalRows) * rowLength,
		HeadlandAreaSqM:     headlandArea,
		NetPlantableAreaSqM: netArea,
		PlantsTotal:         totalPlants,
		Warnings:            warnings,
	}
	return out
}

func GenerateRowGeoJSON(layout LayoutOutput, parcelGeoJSON json.RawMessage) ([]byte, error) {
	type Feature struct {
		Type       string                 `json:"type"`
		Geometry   map[string]interface{} `json:"geometry"`
		Properties map[string]interface{} `json:"properties"`
	}
	type FC struct {
		Type     string    `json:"type"`
		Features []Feature `json:"features"`
	}
	fc := FC{Type: "FeatureCollection", Features: []Feature{}}

	rowGeo := map[string]interface{}{
		"type":        "LineString",
		"coordinates": [][]float64{{0, 0}, {layout.RowLengthM, 0}},
	}
	rowProps := map[string]interface{}{
		"path_type":  "row",
		"row_length": layout.RowLengthM,
		"spacing":    layout.RowSpacingM,
	}
	fc.Features = append(fc.Features, Feature{Type: "Feature", Geometry: rowGeo, Properties: rowProps})

	headlandGeo := map[string]interface{}{
		"type": "Polygon",
		"coordinates": [][][]float64{{
			{0, 0},
			{layout.HeadlandWidthM, 0},
			{layout.HeadlandWidthM, layout.RowLengthM},
			{0, layout.RowLengthM},
			{0, 0},
		}},
	}
	headlandProps := map[string]interface{}{
		"path_type": "headland",
		"width":     layout.HeadlandWidthM,
	}
	fc.Features = append(fc.Features, Feature{Type: "Feature", Geometry: headlandGeo, Properties: headlandProps})

	return json.Marshal(fc)
}

type CompactionRisk struct {
	ZoneID             string
	Equipment          EquipmentProfile
	PassCount          int
	GroundPressureKpa  float64
	SoilCompactionRisk string
	RiskLevel          string
}

func AssessCompactionRisk(soil SoilProfile, equipment []EquipmentProfile, usageCount int) []CompactionRisk {
	var results []CompactionRisk
	for i, eq := range equipment {
		risk := CompactionRisk{
			ZoneID:             fmt.Sprintf("zone_%d", i),
			Equipment:          eq,
			PassCount:          usageCount,
			GroundPressureKpa:  eq.GroundPressureKpa,
			SoilCompactionRisk: soil.CompactionRisk,
		}

		if soil.CompactionRisk == "very_high" && eq.GroundPressureKpa > 80 {
			risk.RiskLevel = "critical"
		} else if soil.CompactionRisk == "high" && eq.GroundPressureKpa > 100 {
			risk.RiskLevel = "high"
		} else if soil.CompactionRisk == "medium" && eq.GroundPressureKpa > 150 {
			risk.RiskLevel = "medium"
		} else if usageCount > 10 && eq.GroundPressureKpa > 100 {
			risk.RiskLevel = "medium"
		} else {
			risk.RiskLevel = "low"
		}
		results = append(results, risk)
	}
	return results
}
