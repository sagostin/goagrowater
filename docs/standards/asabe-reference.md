# ASABE Irrigation Standards Reference

Agrowater supports ASABE (American Society of Agricultural and Biological Engineers) standards for irrigation system design in North America.

## Key ASABE Standards

- **ASABE S-523**: Agricultural irrigation equipment — drip tape
- **ASABE S-261**: Design and installation of microirrigation systems
- **ASABE EP-405**: Design and installation of microirrigation systems
- **ASABE S-584**: Method for evaluating water application uniformity of irrigation systems

## Pipe Sizing — Hazen-Williams

ASABE uses the Hazen-Williams equation for water transmission:

```
V = k × C × R^0.63 × S^0.54
```

Where:
- `V` = Velocity (m/s)
- `C` = Hazen-Williams roughness coefficient
- `R` = Hydraulic radius (m)
- `S` = Slope of energy grade line (m/m)
- `k` = Conversion factor (0.849 for SI units)

### C-Factor Values (Hazen-Williams)

| Pipe Material | C Factor |
|--------------|----------|
| PVC (new) | 150 |
| PE (new) | 140 |
| PVC (used) | 130 |
| PE (used) | 120 |
| Galvanized steel | 120 |
| Concrete | 120 |
| Cast iron | 100 |

## Friction Loss — Darcy-Weisbach

For more precise calculations, ASABE also supports Darcy-Weisbach:

```
hf = f × (L/D) × (v²/2g)
```

Where:
- `hf` = Head loss (m)
- `f` = Friction factor (Darcy)
- `L` = Pipe length (m)
- `D` = Pipe diameter (m)
- `v` = Velocity (m/s)
- `g` = Gravitational acceleration (9.81 m/s²)

### Friction Factor (Turbulent Flow)

```
1/√f = -2.0 × log10(ε/D/3.7 + 2.51/(Re×√f))
```

Where:
- `ε` = Pipe roughness (mm)
- `Re` = Reynolds number

## Emitter Standards

### Emitter Flow Equations

Pressure compensating emitters:
```
Q = K × P^x
```

Where:
- `Q` = Flow rate (L/h)
- `K` = Discharge coefficient
- `P` = Inlet pressure (kPa)
- `x` = Pressure exponent (typically 0.5 for pressure-compensating)

### Standard Emitter Flow Rates

| Type | Flow Rate (L/h) |
|------|-----------------|
| Drip (low flow) | 0.5-1.0 |
| Drip (standard) | 2.0-4.0 |
| Drip (high flow) | 6.0-12.0 |
| Micro-sprinkler | 20-60 |
| Impact sprinkler | 100-400 |

## Row Spacing Guidelines

Based on ASABE engineering practices:

### Equipment-Based Spacing

```
Row_Spacing = Equipment_Width + 2 × (Row_Headland_Width)
```

### Headland Width

Minimum headland width based on equipment turning radius:

| Equipment Type | Min Headland (m) |
|---------------|------------------|
| Tractor (standard) | 5.0-7.0 |
| Orchard tractor | 4.0-5.0 |
| Narrow orchard | 3.0-4.0 |
| Harvester | 6.0-9.0 |

## Pump Power Calculation

```
P = (Q × H × ρ × g) / (η × 1000)
```

Where:
- `P` = Power (kW)
- `Q` = Flow rate (m³/s)
- `H` = Total head (m)
- `ρ` = Water density (1000 kg/m³)
- `g` = Gravitational acceleration (9.81 m/s²)
- `η` = Pump efficiency (decimal)

### NPSH (Net Positive Suction Head)

```
NPSHA = Ha - Hp - Hv + Hs
```

Where:
- `Ha` = Atmospheric pressure head (m)
- `Hp` = Pressure head at pump inlet (m)
- `Hv` = Vapor pressure head (m)
- `Hs` = Static suction head (m)

## Pipe Standards

### Standard PE Pipe Sizes (ISO 8779)

| Nominal Diameter (mm) | OD (mm) | ID (mm) @ SDR 11 |
|----------------------|---------|------------------|
| 16 | 16.0 | 13.0 |
| 20 | 20.0 | 16.2 |
| 25 | 25.0 | 20.4 |
| 32 | 32.0 | 26.0 |
| 40 | 40.0 | 32.6 |
| 50 | 50.0 | 40.8 |
| 63 | 63.0 | 51.4 |

### Maximum Recommended Velocities

| Application | Max Velocity (m/s) |
|------------|-------------------|
| Suction lines | 1.5 |
| Mainline | 2.0 |
| Submain | 2.5 |
| Lateral | 3.0 |

## System Uniformity

### Christiansen's Uniformity (CU)

```
CU = 100 × (1 - Σ|qᵢ - q| / (n × q))
```

Where:
- `qᵢ` = Individual emitter flow
- `q` = Mean flow
- `n` = Number of emitters

### Distribution Uniformity (DU)

```
DU = 100 × (q_lq / q_avg)
```

Where:
- `q_lq` = Mean of lowest quarter of emitters
- `q_avg` = Average flow

### Target Values

| System Type | Minimum CU | Minimum DU |
|------------|-----------|------------|
| Drip | 90% | 85% |
| Micro-sprinkler | 85% | 80% |
| Impact sprinkler | 80% | 75% |

## References

1. ASABE Standards S523.1: Agricultural Irrigation Equipment — Drip Tape
2. ASABE EP405.1: Design and Installation of Microirrigation Systems
3. ASABE S584: Method for Evaluating Water Application Uniformity
4. Brater, E.F. & King, H.W. (1976). Handbook of Hydraulics
5. Keller, J. & Bliesner, R.D. (1990). Sprinkle and Trickle Irrigation
