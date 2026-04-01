# FAO Irrigation Standards Reference

Agrowater uses FAO (Food and Agriculture Organization of the United Nations) standards as the default calculation basis for irrigation design.

## Key FAO Documents

- **FAO-56**: Crop evapotranspiration guidelines
- **FAO-24**: Crop water requirements
- **FAO-33**: Irrigation water needs
- **FAO-24**: Yield response to water

## ET₀ Calculation (Penman-Monteith)

The FAO Penman-Monteith equation is used to calculate reference evapotranspiration (ET₀):

```
ET₀ = [0.408 Δ(Rn - G) + γ (900/(T+273)) u₂ (eₛ - eₐ)] / [Δ + γ (1 + 0.34 u₂)]
```

Where:
- `Rn` = Net radiation at crop surface (MJ m⁻² day⁻¹)
- `G` = Soil heat flux density (MJ m⁻² day⁻¹)
- `T` = Mean daily air temperature (°C)
- `u₂` = Wind speed at 2m height (m s⁻¹)
- `eₛ` = Saturation vapor pressure (kPa)
- `eₐ` = Actual vapor pressure (kPa)
- `Δ` = Slope of saturation vapor pressure curve (kPa °C⁻¹)
- `γ` = Psychrometric constant (kPa °C⁻¹)

## Crop Coefficients (Kc)

FAO provides Kc values for growth stages:

| Stage | Kc Value | Description |
|-------|----------|-------------|
| Initial | 0.15-0.30 | Crop germination/establishment |
| Development | 0.30-0.85 | Vegetative growth |
| Mid-season | 0.85-1.20 | Peak growth/flowering |
| Late season | 0.70-0.90 | Maturation |
| Harvest | 0.30-0.60 | Post-harvest |

## Crop Water Requirement

```
ETc = Kc × ET₀
```

Where ETc is the crop evapotranspiration (mm/day)

## Irrigation Efficiency

| System Type | Efficiency Range |
|------------|------------------|
| Drip | 85-95% |
| Micro-sprinkler | 80-90% |
| Surface/Flood | 50-70% |
| Impact Sprinkler | 70-85% |
| Center Pivot | 75-90% |

## Allowable Depletion (MAD)

- **Vegetables**: 20-30% of available water
- **Tree fruits**: 40-50% of available water
- **Grapes/Vines**: 40-55% of available water
- **Grains**: 40-60% of available water

## Root Depth Guidelines

| Crop Type | Typical Root Depth (cm) |
|-----------|------------------------|
| Vegetables (shallow) | 30-60 |
| Vegetables (deep) | 60-90 |
| Small fruits | 40-60 |
| Tree fruits | 90-150 |
| Grapes | 100-200 |
| Alfalfa | 150-300 |

## Available Water Holding

Soil available water (mm/m):

| Texture | Available Water (mm/m) |
|---------|----------------------|
| Sand | 40-80 |
| Sandy loam | 80-150 |
| Loam | 150-200 |
| Silt loam | 200-250 |
| Clay loam | 150-200 |
| Clay | 180-250 |

## Infiltration Rates

| Soil Type | Infiltration Rate (mm/h) |
|-----------|-------------------------|
| Sand | 20-50 |
| Sandy loam | 10-20 |
| Loam | 5-10 |
| Silt loam | 3-8 |
| Clay loam | 1-5 |
| Clay | 0.5-2 |

## References

1. Allen, R.G., et al. (1998). Crop Evapotranspiration: Guidelines for Computing Crop Water Requirements. FAO Irrigation and Drainage Paper 56.
2. Doorenbos, J. & Pruitt, W.O. (1977). Guidelines for Predicting Crop Water Requirements. FAO Irrigation and Drainage Paper 24.
3. Steduto, P., et al. (2012). Crop Yield Response to Water. FAO Irrigation and Drainage Paper 66.
