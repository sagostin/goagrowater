package standards

type Standard interface {
	ID() string
	HazenWilliamsCFactor(pipeMaterial string, isNew bool) float64
	MaxVelocityMs(application string) float64
	ApplicationEfficiency(systemType string) float64
	EmitterPressureKpa(systemType string) float64
	AllowableDepletionMad(cropCategory string) float64
	RootDepthGuidelines(category string) (minCm, maxCm float64)
	AvailableWaterMmM(soilTexture string) float64
	InfiltrationRateMmH(soilTexture string) float64
	FittingLossKV(fittingType string) float64
	ChristiansenUniformity(systemType string) float64
	DistributionUniformity(systemType string) float64
}

var registry = map[string]Standard{
	"FAO":   FAOData,
	"ASABE": ASABEData,
	"ISO":   ISOData,
}

func Get(s string) Standard {
	if std, ok := registry[s]; ok {
		return std
	}
	return FAOData
}

func All() []Standard {
	return []Standard{FAOData, ASABEData, ISOData}
}

func IDs() []string {
	return []string{"FAO", "ASABE", "ISO"}
}
