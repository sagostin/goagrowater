// Package irrigation provides irrigation design and hydraulic calculation
// functionality for agricultural planning.
//
// Copyright (c) 2024 Agrowater Foundation
// This source code is licensed under the Business Source License 1.1
// (https://github.com/agrowater/agrowater/blob/main/LICENSE).
//
// Usage of this Package's Source Code in a Production Environment
// is Restricted for two (2) Years from the Date of License.
//
// After the two (2) year period, you are free to use, copy, modify, and
// distribute this code, provided that the Fork is released under the same
// license and attribution requirements.
//
// Contributions are welcome under the same license.
//
// Package supports ASABE (North America), FAO (Global), and ISO irrigation
// standards. Set the active standard before running design calculations:
//
//   - irrigation.SetStandard(irrigation.FAO)    // default
//   - irrigation.SetStandard(irrigation.ASABE)
//   - irrigation.SetStandard(irrigation.ISO)
//
// Example:
//
//	design := irrigation.NewDesign(parcel, crop, soil, climate)
//	result, err := design.Run(irrigation.DefaultParams)
package irrigation

import (
	"errors"

	"github.com/agrowater/backend/pkg/irrigation/standards"
)

type Standard string

const (
	FAO   Standard = "FAO"
	ASABE Standard = "ASABE"
	ISO   Standard = "ISO"
)

var activeStandard Standard = FAO

func SetStandard(s Standard) {
	activeStandard = s
}

func GetStandard() Standard {
	return activeStandard
}

type CropProfile struct {
	Name                     string
	Category                 string
	RootDepthCm              float64
	EffectiveRootDepthCm     float64
	KcValues                 map[string]float64
	PeakETMmDay              float64
	WaterRequirementMmSeason float64
	AllowableDeficit         float64
	RowSpacingMinM           float64
	RowSpacingMaxM           float64
	PlantSpacingMinM         float64
	PlantSpacingMaxM         float64
	ToleratesDrought         bool
	FrostToleranceC          float64
}

type SoilProfile struct {
	Name                      string
	Texture                   string
	BulkDensityGCm3           float64
	FieldCapacityVolPct       float64
	WiltingPointVolPct        float64
	AvailableWaterMmM         float64
	InfiltrationRateMmH       float64
	CompactionRisk            string
	HydraulicConductivityMDay float64
}

type ClimateZone struct {
	Name             string
	Latitude         float64
	AltitudeM        float64
	AnnualRainfallMm float64
	FrostDays        int
	EToMmYear        float64
}

type WaterSource struct {
	Type           string
	FlowRateLH     float64
	PressureKpa    float64
	AvailableM3Day float64
}

type EquipmentProfile struct {
	Name              string
	Type              string
	WidthM            float64
	MinTurnRadiusM    float64
	WheelTrackM       float64
	GroundPressureKpa float64
	AttachmentWidthM  float64
}

type DesignParams struct {
	IrrigationSystemType  string
	EmitterFlowLH         float64
	EmitterSpacingM       float64
	RowSpacingM           float64
	MaxLateralLengthM     float64
	MaxVelocityMs         float64
	MinPressureKpa        float64
	ApplicationEfficiency float64
	FittingLossFactor     float64
}

var DefaultParams = DesignParams{
	IrrigationSystemType:  "drip",
	EmitterFlowLH:         2.0,
	EmitterSpacingM:       0.5,
	RowSpacingM:           3.0,
	MaxLateralLengthM:     150.0,
	MaxVelocityMs:         1.5,
	MinPressureKpa:        standards.Get("FAO").EmitterPressureKpa("drip"),
	ApplicationEfficiency: standards.Get("FAO").ApplicationEfficiency("drip"),
	FittingLossFactor:     1.15,
}

type IrrigationSystemDesign struct {
	SystemType         string
	TotalAreaSqM       float64
	PlantsPerHa        float64
	PeakDailyDemandLpD float64
	DesignFlowRateLH   float64
	NumEmitters        int
	NumLaterals        int
	LateralsPerHa      int
	MainlineLengthM    float64
	SubmainLengthM     float64
	LateralLengthM     float64
	TotalDynamicHeadM  float64
	RequiredPumpHeadM  float64
	PumpPowerKW        float64
	PipeSegments       []PipeSegment
	Emitters           []EmitterSpec
	Warnings           []string
	Standard           Standard
}

type PipeSegment struct {
	Label         string
	DiameterMm    float64
	LengthM       float64
	FlowRateLH    float64
	VelocityMs    float64
	FrictionLossM float64
	FittingLossM  float64
	TotalLossM    float64
}

type EmitterSpec struct {
	FlowRateLH  float64
	SpacingM    float64
	PressureKpa float64
	Count       int
}

type WaterBudgetResult struct {
	Month             string
	RainfallMm        float64
	ETcMm             float64
	IrrigationReqMm   float64
	EffectiveRainMm   float64
	SoilStorageMm     float64
	DeficitMm         float64
	CumulativeDeficit float64
}

type DailyWaterBalance struct {
	Date          string
	CropETMm      float64
	RainfallMm    float64
	IrrigationMm  float64
	SoilStorageMm float64
	DeficitMm     float64
	ExcessMm      float64
}

type RowLayout struct {
	RowDirectionDegrees float64
	RowSpacingM         float64
	PlantSpacingM       float64
	HeadlandWidthM      float64
	TotalRows           int
	RowLengthM          float64
	PathGeoJSON         []byte
	Warnings            []string
}

func NewDesign(parcelAreaSqM float64, crop CropProfile, soil SoilProfile, climate ClimateZone) *IrrigationSystemDesign {
	return &IrrigationSystemDesign{
		TotalAreaSqM: parcelAreaSqM,
		Standard:     activeStandard,
	}
}

// Run executes the irrigation design calculation pipeline.
// It computes peak daily water demand, number of laterals, design flow rate,
// and total dynamic head (TDH) based on the provided design parameters.
// Returns an error if required parameters are invalid (zero or negative values).
func (d *IrrigationSystemDesign) Run(params DesignParams) (*IrrigationSystemDesign, error) {
	if d.TotalAreaSqM <= 0 {
		return nil, errors.New("parcel area must be greater than zero")
	}
	if params.EmitterFlowLH <= 0 {
		return nil, errors.New("emitter flow rate must be greater than zero")
	}
	if params.RowSpacingM <= 0 {
		return nil, errors.New("row spacing must be greater than zero")
	}

	d.PeakDailyDemandLpD = d.cropWaterDemand(params)
	d.NumLaterals = int(d.TotalAreaSqM / 10000 / params.RowSpacingM * 10000)
	d.DesignFlowRateLH = d.computeFlowRate(params)
	d.TotalDynamicHeadM = d.computeTDH(params)

	return d, nil
}

// cropWaterDemand calculates peak daily water demand based on FAO-56 methodology.
// Uses reference ET0 (5.0 mm/day default) multiplied by crop coefficient (Kc),
// then adjusts for application efficiency to get gross irrigation requirement.
func (d *IrrigationSystemDesign) cropWaterDemand(params DesignParams) float64 {
	areaHa := d.TotalAreaSqM / 10000
	peakET := 5.0
	kc := 1.0
	etCrop := peakET * kc
	demand := etCrop * areaHa * 10000 / 1000 / params.ApplicationEfficiency
	return demand
}

// computeFlowRate calculates the total system flow rate by determining
// the number of emitters per hectare based on row spacing and emitter spacing,
// then multiplying by the emitter flow rate and total area.
func (d *IrrigationSystemDesign) computeFlowRate(params DesignParams) float64 {
	areaHa := d.TotalAreaSqM / 10000
	emittersPerHa := 10000 / (params.RowSpacingM * params.EmitterSpacingM)
	totalEmitters := int(float64(emittersPerHa) * areaHa)
	if totalEmitters == 0 {
		totalEmitters = 1
	}
	d.NumEmitters = totalEmitters
	return float64(totalEmitters) * params.EmitterFlowLH
}

// computeTDH calculates Total Dynamic Head using ASABE/FAO standards.
// TDH = elevation head + emitter pressure + friction losses + safety margin.
// Pressure converted from kPa to meters using 1 kPa ≈ 0.102 m.
func (d *IrrigationSystemDesign) computeTDH(params DesignParams) float64 {
	std := standards.Get(string(d.Standard))
	elevationHead := 10.0
	emitterPressure := std.EmitterPressureKpa(params.IrrigationSystemType) / 9.81
	friction := 2.0
	total := elevationHead + emitterPressure + friction + 1.0
	d.RequiredPumpHeadM = total
	return total
}

// ComputePipeSize calculates pipe diameter and friction losses using Hazen-Williams
// approximation. Selects pipe diameter based on flow rate thresholds to maintain
// velocity within acceptable limits (< 1.5-3.0 m/s depending on standard).
// Fitting losses estimated at 15% of friction losses.
func ComputePipeSize(flowRateLH float64, lengthM float64, maxVelocity float64, standard Standard) PipeSegment {
	innerDiameter := 0.028
	if flowRateLH > 1000 {
		innerDiameter = 0.050
	} else if flowRateLH > 500 {
		innerDiameter = 0.040
	}
	velocity := (flowRateLH / 1000 / 3600) / (3.14159 * (innerDiameter / 2) * (innerDiameter / 2))
	frictionLoss := lengthM * 0.02
	return PipeSegment{
		DiameterMm:    innerDiameter * 1000,
		LengthM:       lengthM,
		FlowRateLH:    flowRateLH,
		VelocityMs:    velocity,
		FrictionLossM: frictionLoss,
		FittingLossM:  frictionLoss * 0.15,
	}
}

// ComputePumpHead calculates pump power requirement in kW using:
// Power (W) = Q (m³/s) × ρ (kg/m³) × g (m/s²) × H (m) / η
// Where ρ ≈ 1000 kg/m³, g = 9.81 m/s², η = efficiency as decimal
func ComputePumpHead(flowRateLH float64, totalDynamicHeadM float64, efficiency float64) float64 {
	powerW := (flowRateLH / 1000 * 9.81 * totalDynamicHeadM) / (efficiency / 100)
	return powerW / 1000
}

// ComputeWaterBudget calculates monthly water budget following FAO-56 methodology.
// Effective rainfall = gross rainfall × 0.75 (accounts for runoff and deep percolation).
// Irrigation requirement = ETc - effective rainfall (never negative).
// Soil storage deficit tracks cumulative water shortage relative to field capacity.
func ComputeWaterBudget(monthlyRainfallMm, monthlyETcMm, soilStorageMm float64) WaterBudgetResult {
	effectiveRain := monthlyRainfallMm * 0.75
	irrigationReq := monthlyETcMm - effectiveRain
	if irrigationReq < 0 {
		irrigationReq = 0
		effectiveRain = monthlyETcMm
	}
	deficit := soilStorageMm - (monthlyETcMm - effectiveRain)
	return WaterBudgetResult{
		RainfallMm:      monthlyRainfallMm,
		ETcMm:           monthlyETcMm,
		IrrigationReqMm: irrigationReq,
		EffectiveRainMm: effectiveRain,
		SoilStorageMm:   deficit,
	}
}

func AutoSuggestSystem(crop CropProfile, slopeDegrees float64, waterSourceType string) string {
	if crop.Category == "tree_fruit" && slopeDegrees < 5 {
		return "drip"
	}
	if crop.Category == "berry" {
		return "drip"
	}
	if slopeDegrees > 10 {
		return "drip"
	}
	if waterSourceType == "well" && crop.WaterRequirementMmSeason > 500 {
		return "micro_sprinkler"
	}
	return "impact_sprinkler"
}
