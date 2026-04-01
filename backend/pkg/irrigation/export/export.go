package export

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"time"

	"github.com/agrowater/backend/pkg/irrigation"
)

type MaterialItem struct {
	Category         string
	Name             string
	Specification    string
	Quantity         float64
	Unit             string
	EstimatedCostUSD float64
}

func GenerateCSV(design *irrigation.IrrigationSystemDesign, layout *irrigation.LayoutOutput) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	writer.Write([]string{"Irrigation Design Material List"})
	writer.Write([]string{"Generated", time.Now().Format("2006-01-02 15:04:05")})
	writer.Write([]string{})

	writer.Write([]string{"SYSTEM SUMMARY"})
	writer.Write([]string{"System Type", design.SystemType})
	writer.Write([]string{"Total Area (sqm)", fmt.Sprintf("%.2f", design.TotalAreaSqM)})
	writer.Write([]string{"Peak Daily Demand (LpD)", fmt.Sprintf("%.2f", design.PeakDailyDemandLpD)})
	writer.Write([]string{"Design Flow Rate (L/h)", fmt.Sprintf("%.2f", design.DesignFlowRateLH)})
	writer.Write([]string{"Total Dynamic Head (m)", fmt.Sprintf("%.2f", design.TotalDynamicHeadM)})
	writer.Write([]string{"Required Pump Head (m)", fmt.Sprintf("%.2f", design.RequiredPumpHeadM)})
	writer.Write([]string{"Pump Power (kW)", fmt.Sprintf("%.2f", design.PumpPowerKW)})

	if layout != nil {
		writer.Write([]string{})
		writer.Write([]string{"LAYOUT SUMMARY"})
		writer.Write([]string{"Row Spacing (m)", fmt.Sprintf("%.2f", layout.RowSpacingM)})
		writer.Write([]string{"Plant Spacing (m)", fmt.Sprintf("%.2f", layout.PlantSpacingM)})
		writer.Write([]string{"Headland Width (m)", fmt.Sprintf("%.2f", layout.HeadlandWidthM)})
		writer.Write([]string{"Total Rows", fmt.Sprintf("%d", layout.TotalRows)})
		writer.Write([]string{"Row Length (m)", fmt.Sprintf("%.2f", layout.RowLengthM)})
		writer.Write([]string{"Total Row Length (m)", fmt.Sprintf("%.2f", layout.TotalRowLengthM)})
		writer.Write([]string{"Total Plants", fmt.Sprintf("%d", layout.PlantsTotal)})

		if len(layout.Warnings) > 0 {
			writer.Write([]string{})
			writer.Write([]string{"WARNINGS"})
			for _, w := range layout.Warnings {
				writer.Write([]string{w})
			}
		}
	}

	writer.Write([]string{})
	writer.Write([]string{"PIPELINE COMPONENTS"})
	writer.Write([]string{"Label", "Diameter (mm)", "Length (m)", "Flow Rate (L/h)", "Velocity (m/s)", "Friction Loss (m)", "Fitting Loss (m)", "Total Loss (m)"})
	for _, seg := range design.PipeSegments {
		writer.Write([]string{
			seg.Label,
			fmt.Sprintf("%.1f", seg.DiameterMm),
			fmt.Sprintf("%.2f", seg.LengthM),
			fmt.Sprintf("%.2f", seg.FlowRateLH),
			fmt.Sprintf("%.2f", seg.VelocityMs),
			fmt.Sprintf("%.4f", seg.FrictionLossM),
			fmt.Sprintf("%.4f", seg.FittingLossM),
			fmt.Sprintf("%.4f", seg.TotalLossM),
		})
	}

	writer.Write([]string{})
	writer.Write([]string{"EMITTERS"})
	writer.Write([]string{"Flow Rate (L/h)", "Spacing (m)", "Pressure (kPa)", "Count"})
	for _, em := range design.Emitters {
		writer.Write([]string{
			fmt.Sprintf("%.2f", em.FlowRateLH),
			fmt.Sprintf("%.2f", em.SpacingM),
			fmt.Sprintf("%.1f", em.PressureKpa),
			fmt.Sprintf("%d", em.Count),
		})
	}

	writer.Write([]string{})
	writer.Write([]string{"ESTIMATED MATERIALS"})
	writer.Write([]string{"Category", "Item", "Specification", "Quantity", "Unit", "Est. Cost (USD)"})

	materials := EstimateMaterials(design, layout)
	var totalCost float64
	for _, m := range materials {
		writer.Write([]string{m.Category, m.Name, m.Specification, fmt.Sprintf("%.2f", m.Quantity), m.Unit, fmt.Sprintf("%.2f", m.EstimatedCostUSD)})
		totalCost += m.EstimatedCostUSD
	}
	writer.Write([]string{})
	writer.Write([]string{"TOTAL ESTIMATED COST", "", "", "", "", fmt.Sprintf("%.2f", totalCost)})

	writer.Flush()
	return buf.Bytes(), writer.Error()
}

func EstimateMaterials(design *irrigation.IrrigationSystemDesign, layout *irrigation.LayoutOutput) []MaterialItem {
	var items []MaterialItem

	areaHa := design.TotalAreaSqM / 10000
	_ = areaHa

	mainlineLength := design.MainlineLengthM
	if mainlineLength < 50 {
		mainlineLength = 50
	}
	diamMm := 50.0
	if len(design.PipeSegments) > 0 {
		diamMm = design.PipeSegments[0].DiameterMm
	}
	items = append(items, MaterialItem{
		Category:         "Mainline",
		Name:             "PVC Pipe",
		Specification:    fmt.Sprintf("%.0fmm Class 125", diamMm),
		Quantity:         mainlineLength,
		Unit:             "m",
		EstimatedCostUSD: mainlineLength * 2.5,
	})

	submainLength := design.SubmainLengthM
	if submainLength < 30 {
		submainLength = 30
	}
	items = append(items, MaterialItem{
		Category:         "Submain",
		Name:             "PVC Pipe",
		Specification:    fmt.Sprintf("%.0fmm Class 125", diamMm),
		Quantity:         submainLength,
		Unit:             "m",
		EstimatedCostUSD: submainLength * 1.8,
	})

	if layout != nil {
		lateralLength := layout.TotalRowLengthM
		lateralCount := float64(layout.TotalRows)
		items = append(items, MaterialItem{
			Category:         "Laterals",
			Name:             "PE Drip Tubing",
			Specification:    "16mm LDPE",
			Quantity:         lateralLength * lateralCount,
			Unit:             "m",
			EstimatedCostUSD: lateralLength * lateralCount * 0.30,
		})

		items = append(items, MaterialItem{
			Category:         "Emitters",
			Name:             "Drippers",
			Specification:    "2.0 L/h",
			Quantity:         float64(design.NumEmitters),
			Unit:             "pcs",
			EstimatedCostUSD: float64(design.NumEmitters) * 0.15,
		})
	}

	if design.PumpPowerKW > 0 {
		items = append(items, MaterialItem{
			Category:         "Pump Station",
			Name:             "Irrigation Pump",
			Specification:    fmt.Sprintf("%.1f kW", design.PumpPowerKW),
			Quantity:         1,
			Unit:             "unit",
			EstimatedCostUSD: design.PumpPowerKW * 500,
		})
	}

	items = append(items, MaterialItem{
		Category:         "Fittings",
		Name:             "Valves, Couplings, Fittings",
		Specification:    "Assorted",
		Quantity:         1,
		Unit:             "lot",
		EstimatedCostUSD: (mainlineLength + submainLength) * 0.5,
	})

	items = append(items, MaterialItem{
		Category:         "Filtration",
		Name:             "Disc Filter",
		Specification:    "120 mesh",
		Quantity:         1,
		Unit:             "unit",
		EstimatedCostUSD: 150,
	})

	items = append(items, MaterialItem{
		Category:         "Automation",
		Name:             "Timer/Controller",
		Specification:    "Digital irrigation timer",
		Quantity:         1,
		Unit:             "unit",
		EstimatedCostUSD: 200,
	})

	return items
}

func GeneratePDFHTML(design *irrigation.IrrigationSystemDesign, layout *irrigation.LayoutOutput) string {
	var buf bytes.Buffer

	buf.WriteString(`<!DOCTYPE html>
<html>
<head>
<style>
body { font-family: Arial, sans-serif; margin: 40px; color: #333; }
h1 { color: #2c5f2f; border-bottom: 2px solid #2c5f2f; padding-bottom: 10px; }
h2 { color: #4a8c4a; margin-top: 30px; border-left: 4px solid #2c5f2f; padding-left: 10px; }
table { width: 100%; border-collapse: collapse; margin: 15px 0; }
th, td { border: 1px solid #ddd; padding: 10px; text-align: left; }
th { background-color: #2c5f2f; color: white; }
tr:nth-child(even) { background-color: #f9f9f9; }
.summary-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 15px; margin: 20px 0; }
.summary-item { background: #f5f5f5; padding: 15px; border-radius: 5px; }
.summary-item label { display: block; color: #666; font-size: 12px; }
.summary-item value { display: block; font-size: 18px; font-weight: bold; color: #2c5f2f; }
.warnings { background: #fff3cd; border: 1px solid #ffc107; padding: 15px; border-radius: 5px; margin: 15px 0; }
.warnings li { color: #856404; margin: 5px 0; }
.footer { margin-top: 40px; text-align: center; color: #666; font-size: 12px; border-top: 1px solid #ddd; padding-top: 20px; }
</style>
</head>
<body>
<h1>Irrigation Design Report</h1>
<p>Generated: ` + time.Now().Format("January 2, 2006 at 3:04 PM") + `</p>

<h2>System Summary</h2>
<div class="summary-grid">
<div class="summary-item"><label>System Type</label><value>` + design.SystemType + `</value></div>
<div class="summary-item"><label>Total Area</label><value>` + fmt.Sprintf("%.2f sqm (%.2f ha)", design.TotalAreaSqM, design.TotalAreaSqM/10000) + `</value></div>
<div class="summary-item"><label>Peak Daily Demand</label><value>` + fmt.Sprintf("%.2f L/day", design.PeakDailyDemandLpD) + `</value></div>
<div class="summary-item"><label>Design Flow Rate</label><value>` + fmt.Sprintf("%.2f L/h", design.DesignFlowRateLH) + `</value></div>
<div class="summary-item"><label>Total Dynamic Head</label><value>` + fmt.Sprintf("%.2f m", design.TotalDynamicHeadM) + `</value></div>
<div class="summary-item"><label>Required Pump Head</label><value>` + fmt.Sprintf("%.2f m", design.RequiredPumpHeadM) + `</value></div>
</div>
`)

	if layout != nil {
		buf.WriteString(fmt.Sprintf(`
<h2>Row Layout</h2>
<table>
<tr><th>Parameter</th><th>Value</th></tr>
<tr><td>Row Direction</td><td>%.1f°</td></tr>
<tr><td>Row Spacing</td><td>%.2f m</td></tr>
<tr><td>Plant Spacing</td><td>%.2f m</td></tr>
<tr><td>Headland Width</td><td>%.2f m</td></tr>
<tr><td>Total Rows</td><td>%d</td></tr>
<tr><td>Row Length</td><td>%.2f m</td></tr>
<tr><td>Total Row Length</td><td>%.2f m</td></tr>
<tr><td>Total Plants</td><td>%d</td></tr>
<tr><td>Net Plantable Area</td><td>%.2f sqm</td></tr>
</table>
`, layout.RowDirectionDegrees, layout.RowSpacingM, layout.PlantSpacingM,
			layout.HeadlandWidthM, layout.TotalRows, layout.RowLengthM,
			layout.TotalRowLengthM, layout.PlantsTotal, layout.NetPlantableAreaSqM))

		if len(layout.Warnings) > 0 {
			buf.WriteString(`<div class="warnings"><strong>Warnings:</strong><ul>`)
			for _, w := range layout.Warnings {
				buf.WriteString("<li>" + w + "</li>")
			}
			buf.WriteString(`</ul></div>`)
		}
	}

	if len(design.PipeSegments) > 0 {
		buf.WriteString(`
<h2>Pipeline Design</h2>
<table>
<tr><th>Segment</th><th>Diameter (mm)</th><th>Length (m)</th><th>Flow (L/h)</th><th>Velocity (m/s)</th><th>Total Loss (m)</th></tr>
`)
		for _, seg := range design.PipeSegments {
			buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%.1f</td><td>%.2f</td><td>%.2f</td><td>%.2f</td><td>%.4f</td></tr>",
				seg.Label, seg.DiameterMm, seg.LengthM, seg.FlowRateLH, seg.VelocityMs, seg.TotalLossM))
		}
		buf.WriteString(`</table>`)
	}

	if len(design.Emitters) > 0 {
		buf.WriteString(`
<h2>Emitter Specification</h2>
<table>
<tr><th>Flow Rate (L/h)</th><th>Spacing (m)</th><th>Pressure (kPa)</th><th>Count</th></tr>
`)
		for _, em := range design.Emitters {
			buf.WriteString(fmt.Sprintf("<tr><td>%.2f</td><td>%.2f</td><td>%.1f</td><td>%d</td></tr>",
				em.FlowRateLH, em.SpacingM, em.PressureKpa, em.Count))
		}
		buf.WriteString(`</table>`)
	}

	materials := EstimateMaterials(design, layout)
	var totalCost float64
	buf.WriteString(`
<h2>Estimated Materials</h2>
<table>
<tr><th>Category</th><th>Item</th><th>Specification</th><th>Quantity</th><th>Unit</th><th>Est. Cost (USD)</th></tr>
`)
	for _, m := range materials {
		buf.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%.2f</td><td>%s</td><td>$%.2f</td></tr>",
			m.Category, m.Name, m.Specification, m.Quantity, m.Unit, m.EstimatedCostUSD))
		totalCost += m.EstimatedCostUSD
	}
	buf.WriteString(fmt.Sprintf(`<tr><td colspan="5"><strong>TOTAL ESTIMATED COST</strong></td><td><strong>$%.2f</strong></td></tr>`, totalCost))
	buf.WriteString(`</table>`)

	if len(design.Warnings) > 0 {
		buf.WriteString(`<div class="warnings"><strong>Design Warnings:</strong><ul>`)
		for _, w := range design.Warnings {
			buf.WriteString("<li>" + w + "</li>")
		}
		buf.WriteString(`</ul></div>`)
	}

	buf.WriteString(fmt.Sprintf(`
<div class="footer">
<p>Agrowater Irrigation Design System | Standard: %s</p>
<p>This report is for planning purposes only. Final installation should be verified by a licensed irrigation professional.</p>
</div>
</body>
</html>`, design.Standard))

	return buf.String()
}
