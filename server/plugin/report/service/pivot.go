package service

import (
	"encoding/json"
	"fmt"
	"sort"

	datasetRes "github.com/kumo-group/koauth/plugin/dataset/model"
	reportReq "github.com/kumo-group/koauth/plugin/report/model"
)

const maxPivotColumns = 100

func pivotDatasetResult(block reportReq.BlockConfig, input datasetRes.DatasetResult) (datasetRes.DatasetResult, error) {
	sourceRowCount := len(input.Rows)
	columnByName := make(map[string]datasetRes.Column, len(input.Columns))
	for _, column := range input.Columns {
		columnByName[column.Name] = column
	}
	for _, field := range append(append([]string{}, block.Pivot.RowFields...), block.Pivot.ColumnField, block.Pivot.ValueField) {
		if _, exists := columnByName[field]; !exists {
			return datasetRes.DatasetResult{}, validationError(fmt.Sprintf("交叉表字段 %s 不在查询结果中", field))
		}
	}

	columnLabels := make(map[string]struct{})
	for _, row := range input.Rows {
		columnLabels[pivotLabel(row[block.Pivot.ColumnField])] = struct{}{}
	}
	if len(columnLabels) > maxPivotColumns {
		return datasetRes.DatasetResult{}, fmt.Errorf("%w: 交叉表动态列最多 %d 个", ErrReportLimit, maxPivotColumns)
	}
	labels := make([]string, 0, len(columnLabels))
	for label := range columnLabels {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	dynamicField := make(map[string]string, len(labels))
	columns := make([]datasetRes.Column, 0, len(block.Pivot.RowFields)+len(labels))
	for _, field := range block.Pivot.RowFields {
		columns = append(columns, columnByName[field])
	}
	valueColumn := columnByName[block.Pivot.ValueField]
	for index, label := range labels {
		field := fmt.Sprintf("pivot_%d", index+1)
		dynamicField[label] = field
		columns = append(columns, datasetRes.Column{Name: field, Label: label, Type: valueColumn.Type, Role: "measure", Format: valueColumn.Format, Unit: valueColumn.Unit, Precision: valueColumn.Precision})
	}

	groupRows := make(map[string]map[string]any)
	order := make([]string, 0)
	for _, source := range input.Rows {
		values := make([]any, len(block.Pivot.RowFields))
		for index, field := range block.Pivot.RowFields {
			values[index] = source[field]
		}
		encoded, err := json.Marshal(values)
		if err != nil {
			return datasetRes.DatasetResult{}, fmt.Errorf("交叉表行维度序列化失败: %w", err)
		}
		key := string(encoded)
		row, exists := groupRows[key]
		if !exists {
			row = make(map[string]any, len(columns))
			for index, field := range block.Pivot.RowFields {
				row[field] = values[index]
			}
			groupRows[key] = row
			order = append(order, key)
		}
		row[dynamicField[pivotLabel(source[block.Pivot.ColumnField])]] = source[block.Pivot.ValueField]
	}
	rows := make([]map[string]any, 0, len(order))
	for _, key := range order {
		rows = append(rows, groupRows[key])
	}
	input.Columns, input.Rows, input.Total, input.Page, input.PageSize = columns, rows, int64(len(rows)), 1, len(rows)
	input.Metadata = map[string]any{"pivot": true, "sourceRows": sourceRowCount}
	return input, nil
}

func pivotLabel(value any) string {
	if value == nil || fmt.Sprint(value) == "" {
		return "未分类"
	}
	return fmt.Sprint(value)
}
