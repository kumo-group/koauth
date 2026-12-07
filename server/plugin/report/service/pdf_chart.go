package service

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/kumo-group/koauth/plugin/report/model"
)

const maxPDFChartPoints = 500

var pdfChartColors = []string{"#2563eb", "#16a34a", "#ea580c", "#0891b2", "#dc2626", "#7c3aed", "#ca8a04", "#475569"}

func writePDFVisualization(w io.Writer, block model.BlockConfig, columns []model.ColumnConfig, rows []map[string]any) error {
	if block.Type == "stat" {
		field := ""
		if len(block.Chart.ValueFields) > 0 {
			field = block.Chart.ValueFields[0]
		}
		label := exportColumnLabel(columns, field)
		value := "-"
		if len(rows) > 0 {
			value = fmt.Sprint(rows[0][field])
		}
		_, err := fmt.Fprintf(w, `<div class="stat"><div class="stat-value">%s</div><div class="stat-label">%s</div></div>`, html.EscapeString(value), html.EscapeString(label))
		return err
	}
	if len(rows) == 0 {
		_, err := io.WriteString(w, `<div class="stat"><div class="stat-label">暂无数据</div></div>`)
		return err
	}
	if block.ChartType == "pie" || block.ChartType == "donut" {
		return writePDFPieChart(w, block, rows)
	}
	return writePDFCartesianChart(w, block, rows)
}

func writePDFCartesianChart(w io.Writer, block model.BlockConfig, rows []map[string]any) error {
	const width, height = 800.0, 320.0
	const left, right, top, bottom = 58.0, 20.0, 25.0, 58.0
	plotWidth, plotHeight := width-left-right, height-top-bottom
	categoryField := block.Chart.CategoryField
	valueFields := block.Chart.ValueFields
	if len(valueFields) == 0 {
		return io.ErrUnexpectedEOF
	}
	if len(rows) > 80 {
		rows = rows[:80]
	}
	minValue, maxValue := 0.0, 0.0
	for _, row := range rows {
		for _, field := range valueFields {
			value, _ := numericValue(row[field])
			if value < minValue {
				minValue = value
			}
			if value > maxValue {
				maxValue = value
			}
		}
	}
	if maxValue == minValue {
		maxValue = minValue + 1
	}
	y := func(value float64) float64 { return top + (maxValue-value)/(maxValue-minValue)*plotHeight }
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="chart" viewBox="0 0 %.0f %.0f" xmlns="http://www.w3.org/2000/svg" role="img">`, width, height)
	for index := 0; index <= 4; index++ {
		lineY := top + float64(index)*plotHeight/4
		label := maxValue - float64(index)*(maxValue-minValue)/4
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#e2e8f0"/><text x="%.1f" y="%.1f" text-anchor="end" font-size="10" fill="#64748b">%s</text>`, left, lineY, width-right, lineY, left-7, lineY+3, html.EscapeString(formatChartNumber(label)))
	}
	categoryWidth := plotWidth / float64(maxInt(1, len(rows)))
	labelStep := maxInt(1, int(math.Ceil(float64(len(rows))/10)))
	for index, row := range rows {
		if index%labelStep == 0 {
			x := left + (float64(index)+0.5)*categoryWidth
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-size="10" fill="#64748b">%s</text>`, x, height-bottom+18, html.EscapeString(truncateChartLabel(fmt.Sprint(row[categoryField]), 12)))
		}
	}
	if block.ChartType == "bar" {
		barWidth := math.Max(1, categoryWidth*0.72/float64(len(valueFields)))
		for rowIndex, row := range rows {
			for fieldIndex, field := range valueFields {
				value, _ := numericValue(row[field])
				x := left + float64(rowIndex)*categoryWidth + categoryWidth*0.14 + float64(fieldIndex)*barWidth
				barY, zeroY := y(value), y(0)
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`, x, math.Min(barY, zeroY), barWidth*0.88, math.Max(1, math.Abs(zeroY-barY)), pdfChartColors[fieldIndex%len(pdfChartColors)])
			}
		}
	} else {
		for fieldIndex, field := range valueFields {
			points := make([]string, 0, len(rows))
			for rowIndex, row := range rows {
				value, _ := numericValue(row[field])
				x := left + (float64(rowIndex)+0.5)*categoryWidth
				points = append(points, fmt.Sprintf("%.1f,%.1f", x, y(value)))
			}
			color := pdfChartColors[fieldIndex%len(pdfChartColors)]
			if block.ChartType == "area" {
				area := append([]string{fmt.Sprintf("%.1f,%.1f", left+categoryWidth/2, y(0))}, points...)
				area = append(area, fmt.Sprintf("%.1f,%.1f", left+(float64(len(rows))-0.5)*categoryWidth, y(0)))
				fmt.Fprintf(&b, `<polygon points="%s" fill="%s" fill-opacity="0.18"/>`, strings.Join(area, " "), color)
			}
			if block.ChartType == "scatter" {
				for _, point := range points {
					parts := strings.Split(point, ",")
					fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="3" fill="%s"/>`, parts[0], parts[1], color)
				}
			} else {
				fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="2"/>`, strings.Join(points, " "), color)
			}
		}
	}
	writePDFLegend(&b, valueFields)
	b.WriteString("</svg>")
	_, err := io.WriteString(w, b.String())
	return err
}

func writePDFPieChart(w io.Writer, block model.BlockConfig, rows []map[string]any) error {
	const width, height, cx, cy, radius = 800.0, 320.0, 275.0, 155.0, 105.0
	if len(rows) > 12 {
		rows = rows[:12]
	}
	field := block.Chart.ValueFields[0]
	values, total := make([]float64, len(rows)), 0.0
	for index, row := range rows {
		values[index], _ = numericValue(row[field])
		if values[index] > 0 {
			total += values[index]
		}
	}
	if total <= 0 {
		_, err := io.WriteString(w, `<div class="stat"><div class="stat-label">暂无可绘制数据</div></div>`)
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="chart" viewBox="0 0 %.0f %.0f" xmlns="http://www.w3.org/2000/svg" role="img">`, width, height)
	angle := -math.Pi / 2
	for index, value := range values {
		if value <= 0 {
			continue
		}
		next := angle + value/total*2*math.Pi
		x1, y1 := cx+radius*math.Cos(angle), cy+radius*math.Sin(angle)
		x2, y2 := cx+radius*math.Cos(next), cy+radius*math.Sin(next)
		large := 0
		if next-angle > math.Pi {
			large = 1
		}
		fmt.Fprintf(&b, `<path d="M %.1f %.1f L %.1f %.1f A %.1f %.1f 0 %d 1 %.1f %.1f Z" fill="%s"/>`, cx, cy, x1, y1, radius, radius, large, x2, y2, pdfChartColors[index%len(pdfChartColors)])
		angle = next
	}
	if block.ChartType == "donut" {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="white"/>`, cx, cy, radius*0.52)
	}
	for index, row := range rows {
		label := fmt.Sprintf("%s  %s%%", truncateChartLabel(fmt.Sprint(row[block.Chart.CategoryField]), 16), strconv.FormatFloat(values[index]/total*100, 'f', 1, 64))
		y := 45 + float64(index)*21
		fmt.Fprintf(&b, `<rect x="520" y="%.1f" width="11" height="11" fill="%s"/><text x="539" y="%.1f" font-size="11" fill="#334155">%s</text>`, y-9, pdfChartColors[index%len(pdfChartColors)], y, html.EscapeString(label))
	}
	b.WriteString("</svg>")
	_, err := io.WriteString(w, b.String())
	return err
}

func writePDFLegend(b *strings.Builder, fields []string) {
	for index, field := range fields {
		x := 58 + index*145
		fmt.Fprintf(b, `<rect x="%d" y="303" width="10" height="10" fill="%s"/><text x="%d" y="312" font-size="10" fill="#475569">%s</text>`, x, pdfChartColors[index%len(pdfChartColors)], x+16, html.EscapeString(truncateChartLabel(field, 18)))
	}
}

func exportColumnLabel(columns []model.ColumnConfig, field string) string {
	for _, column := range columns {
		if column.Field == field {
			return column.Label
		}
	}
	return field
}

func numericValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case uint:
		return float64(typed), true
	case uint64:
		return float64(typed), true
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil
	default:
		parsed, err := strconv.ParseFloat(fmt.Sprint(value), 64)
		return parsed, err == nil
	}
}

func formatChartNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func truncateChartLabel(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "..."
}
