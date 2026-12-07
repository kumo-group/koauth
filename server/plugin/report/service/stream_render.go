package service

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	datasetRes "github.com/kumo-group/koauth/plugin/dataset/model"
	datasetService "github.com/kumo-group/koauth/plugin/dataset/service"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/xuri/excelize/v2"
)

type exportRenderer interface {
	Static(model.BlockConfig) error
	BeginBlock(model.BlockConfig, []datasetRes.Column) error
	Rows([]map[string]any) error
	EndBlock() error
	Finish(context.Context) (string, string, error)
	Abort()
}

func streamExportFile(ctx context.Context, run model.Run, report model.Report, definition model.Definition, parameters map[string]any) (string, string, string, int64, error) {
	renderer, contentType, err := newExportRenderer(run.Format, report, definition)
	if err != nil {
		return "", "", "", 0, err
	}
	finished := false
	defer func() {
		if !finished {
			renderer.Abort()
		}
	}()
	limits := plugin.GetConfig()
	rowLimit := limits.MaxExportRows
	if run.Format == model.ExportFormatPDF {
		rowLimit = limits.MaxPDFRows
	}
	remaining := rowLimit
	var total int64
	for _, block := range definition.Blocks {
		if block.Type == "text" || block.Type == "image" {
			if err = renderer.Static(block); err != nil {
				return "", "", "", total, err
			}
			continue
		}
		if remaining <= 0 {
			return "", "", "", total, fmt.Errorf("%w: 当前格式最多导出 %d 行", ErrReportLimit, rowLimit)
		}
		query, bindErr := bindBlockQuery(block, definition.Parameters, parameters)
		if bindErr != nil {
			return "", "", "", total, bindErr
		}
		if block.Type == "pivot" {
			var source datasetRes.DatasetResult
			count, streamErr := datasetService.Service.Dataset.StreamExport(ctx, query, exportChunkSize, remaining, func(columns []datasetRes.Column, rows []map[string]any) error {
				if source.Columns == nil {
					source.Columns = columns
				}
				source.Rows = append(source.Rows, rows...)
				return nil
			})
			if streamErr != nil {
				if errors.Is(streamErr, datasetService.ErrDatasetExportLimit) {
					return "", "", "", total, fmt.Errorf("%w: 当前格式最多导出 %d 行", ErrReportLimit, rowLimit)
				}
				return "", "", "", total, streamErr
			}
			pivoted, pivotErr := pivotDatasetResult(block, source)
			if pivotErr != nil {
				return "", "", "", total, pivotErr
			}
			if err = renderer.BeginBlock(block, pivoted.Columns); err != nil {
				return "", "", "", total, err
			}
			if err = renderer.Rows(pivoted.Rows); err != nil {
				return "", "", "", total, err
			}
			if err = renderer.EndBlock(); err != nil {
				return "", "", "", total, err
			}
			remaining -= int(count)
			total += count
			continue
		}
		begun := false
		count, streamErr := datasetService.Service.Dataset.StreamExport(ctx, query, exportChunkSize, remaining, func(columns []datasetRes.Column, rows []map[string]any) error {
			if !begun {
				if err := renderer.BeginBlock(block, columns); err != nil {
					return err
				}
				begun = true
			}
			return renderer.Rows(rows)
		})
		if streamErr != nil {
			if errors.Is(streamErr, datasetService.ErrDatasetExportLimit) {
				return "", "", "", total, fmt.Errorf("%w: 当前格式最多导出 %d 行", ErrReportLimit, rowLimit)
			}
			return "", "", "", total, streamErr
		}
		if !begun {
			if err = renderer.BeginBlock(block, nil); err != nil {
				return "", "", "", total, err
			}
		}
		if err = renderer.EndBlock(); err != nil {
			return "", "", "", total, err
		}
		remaining -= int(count)
		total += count
	}
	path, extension, err := renderer.Finish(ctx)
	if err != nil {
		return "", "", "", total, err
	}
	finished = true
	fileName := safeFileName(report.Name) + "_" + time.Now().Format("20060102_150405") + extension
	return path, fileName, contentType, total, nil
}

func newExportRenderer(format string, report model.Report, definition model.Definition) (exportRenderer, string, error) {
	switch format {
	case model.ExportFormatCSV:
		renderer, err := newCSVRenderer(report)
		return renderer, "text/csv; charset=utf-8", err
	case model.ExportFormatXLSX:
		return newXLSXRenderer(report), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	case model.ExportFormatXLSXSheets:
		return newXLSXRendererMode(report, true), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	case model.ExportFormatPDF:
		renderer, err := newPDFRenderer(report, definition)
		return renderer, "application/pdf", err
	default:
		return nil, "", validationError("导出格式不受支持")
	}
}

type csvRenderer struct {
	file    *os.File
	writer  *csv.Writer
	columns []model.ColumnConfig
	path    string
}

func newCSVRenderer(report model.Report) (*csvRenderer, error) {
	file, err := os.CreateTemp("", "kma-report-stream-*.csv")
	if err != nil {
		return nil, err
	}
	if _, err = file.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		file.Close()
		os.Remove(file.Name())
		return nil, err
	}
	r := &csvRenderer{file: file, writer: csv.NewWriter(file), path: file.Name()}
	if err = r.writer.Write([]string{safeSpreadsheetString(report.Name)}); err != nil {
		r.Abort()
		return nil, err
	}
	return r, nil
}

func (r *csvRenderer) Static(block model.BlockConfig) error {
	if err := r.writer.Write(nil); err != nil {
		return err
	}
	if err := r.writer.Write([]string{safeSpreadsheetString(block.Title)}); err != nil {
		return err
	}
	if block.Type == "text" {
		return r.writer.Write([]string{safeSpreadsheetString(block.Content)})
	}
	return nil
}
func (r *csvRenderer) BeginBlock(block model.BlockConfig, columns []datasetRes.Column) error {
	r.columns = resolvedExportColumns(block, columns)
	if err := r.writer.Write(nil); err != nil {
		return err
	}
	if err := r.writer.Write([]string{safeSpreadsheetString(block.Title)}); err != nil {
		return err
	}
	headers := make([]string, len(r.columns))
	for i, column := range r.columns {
		headers[i] = safeSpreadsheetString(column.Label)
	}
	return r.writer.Write(headers)
}
func (r *csvRenderer) Rows(rows []map[string]any) error {
	for _, row := range rows {
		values := make([]string, len(r.columns))
		for i, column := range r.columns {
			values[i] = safeSpreadsheetString(fmt.Sprint(row[column.Field]))
		}
		if err := r.writer.Write(values); err != nil {
			return err
		}
	}
	return nil
}
func (r *csvRenderer) EndBlock() error { return nil }
func (r *csvRenderer) Finish(context.Context) (string, string, error) {
	r.writer.Flush()
	if err := r.writer.Error(); err != nil {
		r.Abort()
		return "", "", err
	}
	if err := r.file.Close(); err != nil {
		r.Abort()
		return "", "", err
	}
	return r.path, ".csv", nil
}
func (r *csvRenderer) Abort() {
	if r.file != nil {
		r.file.Close()
	}
	if r.path != "" {
		os.Remove(r.path)
	}
}

type xlsxRenderer struct {
	file         *excelize.File
	stream       *excelize.StreamWriter
	columns      []model.ColumnConfig
	sheet        string
	sheetIndex   int
	splitSheets  bool
	row          int
	headerRow    int
	dataStartRow int
	dataEndRow   int
	block        model.BlockConfig
	blockOpen    bool
	headerStyle  int
	styleReady   bool
	columnWidths map[string]float64
	charts       []xlsxChartSpec
	path         string
	report       model.Report
}

type xlsxChartSpec struct {
	block        model.BlockConfig
	columns      []model.ColumnConfig
	sheet        string
	headerRow    int
	dataStartRow int
	dataEndRow   int
}

func newXLSXRenderer(report model.Report) *xlsxRenderer {
	return newXLSXRendererMode(report, false)
}

func newXLSXRendererMode(report model.Report, splitSheets bool) *xlsxRenderer {
	file := excelize.NewFile()
	sheet := uniqueSheetName(file, report.Name, 0)
	if !splitSheets && sheet != "Sheet1" {
		_ = file.SetSheetName("Sheet1", sheet)
	} else if splitSheets {
		sheet = "Sheet1"
	}
	return &xlsxRenderer{file: file, report: report, sheet: sheet, splitSheets: splitSheets, columnWidths: make(map[string]float64)}
}
func (r *xlsxRenderer) Static(block model.BlockConfig) error {
	if block.Type != "text" {
		return nil
	}
	if err := r.BeginBlock(block, []datasetRes.Column{{Name: "content", Label: "内容"}}); err != nil {
		return err
	}
	if err := r.Rows([]map[string]any{{"content": block.Content}}); err != nil {
		return err
	}
	return r.EndBlock()
}
func (r *xlsxRenderer) BeginBlock(block model.BlockConfig, columns []datasetRes.Column) error {
	if r.blockOpen {
		return fmt.Errorf("上一个 Excel 数据块尚未结束")
	}
	r.columns = resolvedExportColumns(block, columns)
	r.block = block
	if r.splitSheets {
		r.sheet = uniqueSheetName(r.file, block.Title, r.sheetIndex)
		if r.sheetIndex == 0 {
			if r.sheet != "Sheet1" {
				_ = r.file.SetSheetName("Sheet1", r.sheet)
			}
		} else {
			if _, err := r.file.NewSheet(r.sheet); err != nil {
				return err
			}
		}
		r.sheetIndex++
		r.row = 0
		r.columnWidths = make(map[string]float64)
	}
	r.headerRow = r.row + 1
	if r.row > 0 {
		// Keep blocks readable while retaining the first block's historical A1 header.
		r.headerRow = r.row + 2
	}
	r.dataStartRow = r.headerRow + 1
	r.dataEndRow = r.headerRow
	r.row = r.headerRow
	for i, column := range r.columns {
		name, _ := excelize.ColumnNumberToName(i + 1)
		width := float64(column.Width) / 7
		if width > r.columnWidths[name] {
			r.columnWidths[name] = width
		}
	}
	if r.stream == nil {
		if !r.styleReady {
			r.headerStyle, _ = r.file.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}, Fill: excelize.Fill{Type: "pattern", Color: []string{"DCE6F1"}, Pattern: 1}})
			r.styleReady = true
		}
		stream, err := r.file.NewStreamWriter(r.sheet)
		if err != nil {
			return err
		}
		r.stream = stream
	}
	headers := make([]any, len(r.columns))
	for i, column := range r.columns {
		headers[i] = excelize.Cell{StyleID: r.headerStyle, Value: safeSpreadsheetString(column.Label)}
	}
	if r.headerRow > 1 {
		titleCell, err := excelize.CoordinatesToCellName(1, r.headerRow-1)
		if err != nil {
			return err
		}
		if err := r.stream.SetRow(titleCell, []any{safeSpreadsheetString(block.Title)}); err != nil {
			return err
		}
	}
	cell, err := excelize.CoordinatesToCellName(1, r.headerRow)
	if err != nil {
		return err
	}
	if err := r.stream.SetRow(cell, headers); err != nil {
		return err
	}
	r.blockOpen = true
	return nil
}
func (r *xlsxRenderer) Rows(rows []map[string]any) error {
	for _, row := range rows {
		r.row++
		r.dataEndRow = r.row
		values := make([]any, len(r.columns))
		for i, column := range r.columns {
			values[i] = spreadsheetValue(row[column.Field])
		}
		cell, _ := excelize.CoordinatesToCellName(1, r.row)
		if err := r.stream.SetRow(cell, values); err != nil {
			return err
		}
	}
	return nil
}
func (r *xlsxRenderer) EndBlock() error {
	if !r.blockOpen {
		return nil
	}
	r.blockOpen = false
	if r.block.Type == "chart" && r.dataEndRow >= r.dataStartRow {
		r.charts = append(r.charts, xlsxChartSpec{
			block:        r.block,
			columns:      append([]model.ColumnConfig(nil), r.columns...),
			sheet:        r.sheet,
			headerRow:    r.headerRow,
			dataStartRow: r.dataStartRow,
			dataEndRow:   r.dataEndRow,
		})
	}
	if r.splitSheets && r.stream != nil {
		if err := r.stream.Flush(); err != nil {
			return err
		}
		r.stream = nil
		for name, width := range r.columnWidths {
			if err := r.file.SetColWidth(r.sheet, name, name, width); err != nil {
				return err
			}
		}
	}
	return nil
}
func (r *xlsxRenderer) Finish(context.Context) (string, string, error) {
	if r.blockOpen {
		if err := r.EndBlock(); err != nil {
			r.Abort()
			return "", "", err
		}
	}
	if r.stream != nil {
		if err := r.stream.Flush(); err != nil {
			r.Abort()
			return "", "", err
		}
		r.stream = nil
	}
	for name, width := range r.columnWidths {
		if err := r.file.SetColWidth(r.sheet, name, name, width); err != nil {
			r.Abort()
			return "", "", err
		}
	}
	file, err := os.CreateTemp("", "kma-report-stream-*.xlsx")
	if err != nil {
		r.Abort()
		return "", "", err
	}
	r.path = file.Name()
	_ = file.Close()
	for _, chart := range r.charts {
		if err := r.addChart(chart); err != nil {
			r.Abort()
			return "", "", err
		}
	}
	if err = r.file.SaveAs(r.path); err != nil {
		r.Abort()
		return "", "", err
	}
	_ = r.file.Close()
	return r.path, ".xlsx", nil
}

func (r *xlsxRenderer) addChart(spec xlsxChartSpec) error {
	chartType, ok := xlsxChartType(spec.block.ChartType)
	if !ok {
		return nil
	}
	categoryField := spec.block.Chart.CategoryField
	categoryIndex := xlsxColumnIndex(spec.columns, categoryField)
	if categoryIndex < 0 && len(spec.columns) > 0 {
		categoryIndex = 0
	}
	if categoryIndex < 0 || spec.dataEndRow < spec.dataStartRow {
		return nil
	}
	valueFields := append([]string(nil), spec.block.Chart.ValueFields...)
	if len(valueFields) == 0 {
		for index, column := range spec.columns {
			if index != categoryIndex {
				valueFields = append(valueFields, column.Field)
			}
		}
	}
	series := make([]excelize.ChartSeries, 0, len(valueFields))
	categoryColumn, err := excelize.ColumnNumberToName(categoryIndex + 1)
	if err != nil {
		return err
	}
	for _, field := range valueFields {
		valueIndex := xlsxColumnIndex(spec.columns, field)
		if valueIndex < 0 {
			continue
		}
		valueColumn, err := excelize.ColumnNumberToName(valueIndex + 1)
		if err != nil {
			return err
		}
		series = append(series, excelize.ChartSeries{
			Name:       fmt.Sprintf("%s!$%s$%d", xlsxSheetReference(r.sheet), valueColumn, spec.headerRow),
			Categories: fmt.Sprintf("%s!$%s$%d:$%s$%d", xlsxSheetReference(r.sheet), categoryColumn, spec.dataStartRow, categoryColumn, spec.dataEndRow),
			Values:     fmt.Sprintf("%s!$%s$%d:$%s$%d", xlsxSheetReference(r.sheet), valueColumn, spec.dataStartRow, valueColumn, spec.dataEndRow),
		})
	}
	if len(series) == 0 {
		return nil
	}
	legend := excelize.ChartLegend{Position: "none"}
	if spec.block.Chart.ShowLegend {
		legend.Position = "right"
	}
	chart := &excelize.Chart{
		Type:         chartType,
		Series:       series,
		Title:        []excelize.RichTextRun{{Text: spec.block.Title}},
		Legend:       legend,
		Dimension:    excelize.ChartDimension{Width: 640, Height: 360},
		PlotArea:     excelize.ChartPlotArea{ShowCatName: false, ShowSerName: true, ShowVal: true},
		ShowBlanksAs: "gap",
	}
	anchorColumn, err := excelize.ColumnNumberToName(len(spec.columns) + 3)
	if err != nil {
		return err
	}
	return r.file.AddChart(spec.sheet, fmt.Sprintf("%s%d", anchorColumn, spec.headerRow), chart)
}

func xlsxChartType(value string) (excelize.ChartType, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "bar":
		return excelize.Col, true
	case "line":
		return excelize.Line, true
	case "area":
		return excelize.Area, true
	case "pie":
		return excelize.Pie, true
	case "donut":
		return excelize.Doughnut, true
	case "scatter":
		return excelize.Scatter, true
	default:
		return 0, false
	}
}

func xlsxColumnIndex(columns []model.ColumnConfig, field string) int {
	for index, column := range columns {
		if column.Field == field {
			return index
		}
	}
	return -1
}

func xlsxSheetReference(sheet string) string {
	return "'" + strings.ReplaceAll(sheet, "'", "''") + "'"
}

func (r *xlsxRenderer) Abort() {
	if r.file != nil {
		r.file.Close()
	}
	if r.path != "" {
		os.Remove(r.path)
	}
}

type pdfRenderer struct {
	file      *os.File
	path      string
	columns   []model.ColumnConfig
	blockOpen bool
	block     model.BlockConfig
	chartRows []map[string]any
	chartMode bool
	footer    string
}

func newPDFRenderer(report model.Report, definition model.Definition) (*pdfRenderer, error) {
	file, err := os.CreateTemp("", "kma-report-stream-*.html")
	if err != nil {
		return nil, err
	}
	r := &pdfRenderer{file: file, path: file.Name(), footer: definition.Footer}
	fmt.Fprintf(file, `<!doctype html><html><head><meta charset="utf-8"><style>@page{size:%s %s;margin:%dmm %dmm %dmm %dmm}body{font-family:-apple-system,BlinkMacSystemFont,"PingFang SC","Microsoft YaHei",sans-serif;color:#1f2937;font-size:12px}h1{text-align:center;font-size:22px;margin:0 0 20px}.block{margin:0 0 18px;break-inside:auto}.title{font-size:15px;font-weight:700;margin-bottom:8px}.text{white-space:pre-wrap}.stat{display:flex;flex-direction:column;align-items:center;justify-content:center;min-height:110px;border:1px solid #d1d5db}.stat-value{font-size:30px;font-weight:700}.stat-label{margin-top:6px;color:#64748b}.chart{width:100%%;height:auto;min-height:260px}.chart-note{font-size:10px;color:#64748b;text-align:right}table{width:100%%;border-collapse:collapse;table-layout:fixed}th,td{border:1px solid #cbd5e1;padding:5px 7px;overflow-wrap:anywhere}th{background:#eef2f7;text-align:left}.page-break{break-after:page}.footer{position:fixed;bottom:0;font-size:10px;color:#6b7280}</style></head><body>`, html.EscapeString(definition.Page.Size), html.EscapeString(definition.Page.Orientation), definition.Page.MarginTop, definition.Page.MarginRight, definition.Page.MarginBottom, definition.Page.MarginLeft)
	fmt.Fprintf(file, "<h1>%s</h1>", html.EscapeString(report.Name))
	if definition.Header != "" {
		fmt.Fprintf(file, "<div>%s</div>", html.EscapeString(definition.Header))
	}
	return r, nil
}
func (r *pdfRenderer) Static(block model.BlockConfig) error {
	class := "block"
	if block.PageBreak {
		class += " page-break"
	}
	_, err := fmt.Fprintf(r.file, `<section class="%s"><div class="title">%s</div><div class="text">%s</div></section>`, class, html.EscapeString(block.Title), html.EscapeString(block.Content))
	return err
}
func (r *pdfRenderer) BeginBlock(block model.BlockConfig, columns []datasetRes.Column) error {
	r.columns = resolvedExportColumns(block, columns)
	r.block = block
	r.chartMode = block.Type == "stat" || block.Type == "chart"
	r.chartRows = nil
	class := "block"
	if block.PageBreak {
		class += " page-break"
	}
	if _, err := fmt.Fprintf(r.file, `<section class="%s"><div class="title">%s</div>`, class, html.EscapeString(block.Title)); err != nil {
		return err
	}
	r.blockOpen = true
	if r.chartMode {
		return nil
	}
	if _, err := io.WriteString(r.file, "<table><thead><tr>"); err != nil {
		return err
	}
	for _, column := range r.columns {
		if _, err := fmt.Fprintf(r.file, "<th>%s</th>", html.EscapeString(column.Label)); err != nil {
			return err
		}
	}
	_, err := io.WriteString(r.file, "</tr></thead><tbody>")
	return err
}
func (r *pdfRenderer) Rows(rows []map[string]any) error {
	if r.chartMode {
		remaining := maxPDFChartPoints - len(r.chartRows)
		if remaining > len(rows) {
			remaining = len(rows)
		}
		if remaining > 0 {
			r.chartRows = append(r.chartRows, rows[:remaining]...)
		}
		return nil
	}
	for _, row := range rows {
		if _, err := io.WriteString(r.file, "<tr>"); err != nil {
			return err
		}
		for _, column := range r.columns {
			if _, err := fmt.Fprintf(r.file, "<td>%s</td>", html.EscapeString(fmt.Sprint(row[column.Field]))); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(r.file, "</tr>"); err != nil {
			return err
		}
	}
	return nil
}
func (r *pdfRenderer) EndBlock() error {
	if !r.blockOpen {
		return nil
	}
	r.blockOpen = false
	if r.chartMode {
		if err := writePDFVisualization(r.file, r.block, r.columns, r.chartRows); err != nil {
			return err
		}
		r.chartMode = false
		_, err := io.WriteString(r.file, "</section>")
		return err
	}
	_, err := io.WriteString(r.file, "</tbody></table></section>")
	return err
}
func (r *pdfRenderer) Finish(ctx context.Context) (string, string, error) {
	if r.blockOpen {
		if err := r.EndBlock(); err != nil {
			r.Abort()
			return "", "", err
		}
	}
	if r.footer != "" {
		if _, err := fmt.Fprintf(r.file, `<div class="footer">%s</div>`, html.EscapeString(r.footer)); err != nil {
			r.Abort()
			return "", "", err
		}
	}
	if _, err := io.WriteString(r.file, "</body></html>"); err != nil {
		r.Abort()
		return "", "", err
	}
	if err := r.file.Close(); err != nil {
		r.Abort()
		return "", "", err
	}
	chromium, err := findChromium()
	if err != nil {
		r.Abort()
		return "", "", err
	}
	outputFile, err := os.CreateTemp("", "kma-report-stream-*.pdf")
	if err != nil {
		r.Abort()
		return "", "", err
	}
	pdfPath := outputFile.Name()
	_ = outputFile.Close()
	_ = os.Remove(pdfPath)
	userDataDir, err := os.MkdirTemp("", "kma-report-chromium-*")
	if err != nil {
		r.Abort()
		return "", "", err
	}
	defer os.RemoveAll(userDataDir)
	args := []string{
		"--headless=new",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--no-pdf-header-footer",
		"--user-data-dir=" + userDataDir,
		"--print-to-pdf=" + pdfPath,
		localFileURL(r.path),
	}
	if os.Geteuid() == 0 {
		args = append([]string{"--no-sandbox"}, args...)
	}
	output, err := exec.CommandContext(ctx, chromium, args...).CombinedOutput()
	os.Remove(r.path)
	r.path = ""
	if err != nil {
		os.Remove(pdfPath)
		return "", "", fmt.Errorf("PDF 渲染失败: %w: %s", err, truncateString(string(output), 500))
	}
	return pdfPath, ".pdf", nil
}
func (r *pdfRenderer) Abort() {
	if r.file != nil {
		r.file.Close()
	}
	if r.path != "" {
		os.Remove(r.path)
	}
}

func resolvedExportColumns(block model.BlockConfig, columns []datasetRes.Column) []model.ColumnConfig {
	if block.Type != "pivot" && len(block.Columns) > 0 {
		return block.Columns
	}
	result := make([]model.ColumnConfig, 0, len(columns))
	for _, column := range columns {
		result = append(result, model.ColumnConfig{Field: column.Name, Label: column.Label, Width: 140, Align: defaultColumnAlign(column.Type)})
	}
	return result
}
