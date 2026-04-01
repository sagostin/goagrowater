package hydraulic

type EmitterType string

const (
	EmitterTypeDrip            EmitterType = "drip"
	EmitterTypeMicroSprinkler              = "micro_sprinkler"
	EmitterTypeImpactSprinkler             = "impact_sprinkler"
)

type EmitterSpec struct {
	Type                   EmitterType
	FlowRateLH             float64
	OperatingPressureKpa   float64
	SpacingM               float64
	WettedRadiusM          float64
	IsPressureCompensating bool
}

func ComputeEmitterCount(lateralLengthM, emitterSpacingM float64) int {
	if emitterSpacingM <= 0 || lateralLengthM <= 0 {
		return 0
	}
	return int(lateralLengthM/emitterSpacingM) + 1
}

func ValidateEmitterSpacing(cropSpacingM, emitterSpacingM float64) bool {
	return emitterSpacingM <= cropSpacingM*1.5
}

func SelectEmitterSpec(systemType string) EmitterSpec {
	switch systemType {
	case "drip", "subsurface_drip":
		return EmitterSpec{
			Type:                   EmitterTypeDrip,
			FlowRateLH:             2.0,
			OperatingPressureKpa:   100,
			WettedRadiusM:          0.3,
			IsPressureCompensating: true,
		}
	case "micro_sprinkler":
		return EmitterSpec{
			Type:                   EmitterTypeMicroSprinkler,
			FlowRateLH:             45.0,
			OperatingPressureKpa:   200,
			WettedRadiusM:          1.5,
			IsPressureCompensating: false,
		}
	case "impact_sprinkler":
		return EmitterSpec{
			Type:                   EmitterTypeImpactSprinkler,
			FlowRateLH:             340.0,
			OperatingPressureKpa:   350,
			WettedRadiusM:          6.0,
			IsPressureCompensating: false,
		}
	default:
		return EmitterSpec{
			Type:                   EmitterTypeDrip,
			FlowRateLH:             2.0,
			OperatingPressureKpa:   100,
			WettedRadiusM:          0.3,
			IsPressureCompensating: true,
		}
	}
}
