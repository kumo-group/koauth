package service

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kumo-group/koauth/plugin/dataset/model"
	"gorm.io/gorm"
)

func executeSQLDataset(ctx context.Context, db *gorm.DB, revision model.DatasetRevision, query model.ExecuteDataset) (model.DatasetResult, error) {
	if query.Mode == model.QueryModeAggregate {
		return model.DatasetResult{}, fmt.Errorf("SQL Dataset 第一阶段请在 SQL 内完成聚合")
	}
	parameters, err := prepareSQLParameters(revision.Parameters, query.Parameters)
	if err != nil {
		return model.DatasetResult{}, err
	}
	rendered, err := renderDatasetSQL(revision.SQL, parameters)
	if err != nil {
		return model.DatasetResult{}, err
	}
	if _, err = ValidateReadOnlySQL(rendered); err != nil {
		return model.DatasetResult{}, err
	}
	compiled, args, err := CompileNamedSQL(rendered, parameters)
	if err != nil {
		return model.DatasetResult{}, err
	}

	tx := db.WithContext(ctx).Begin(&sql.TxOptions{ReadOnly: true})
	if tx.Error != nil {
		return model.DatasetResult{}, fmt.Errorf("无法开启只读事务: %w", tx.Error)
	}
	defer tx.Rollback()
	rows, err := tx.Raw(compiled, args...).Rows()
	if err != nil {
		return model.DatasetResult{}, err
	}
	defer rows.Close()
	columnNames, err := rows.Columns()
	if err != nil {
		return model.DatasetResult{}, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return model.DatasetResult{}, err
	}
	maxRows := revision.MaxRows
	if maxRows <= 0 {
		maxRows = 1000
	}
	resultRows := make([]map[string]any, 0)
	truncated := false
	for rows.Next() {
		if len(resultRows) >= maxRows {
			truncated = true
			break
		}
		values := make([]any, len(columnNames))
		pointers := make([]any, len(columnNames))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err = rows.Scan(pointers...); err != nil {
			return model.DatasetResult{}, err
		}
		row := make(map[string]any, len(columnNames))
		for i, name := range columnNames {
			if bytes, ok := values[i].([]byte); ok {
				row[name] = string(bytes)
			} else {
				row[name] = values[i]
			}
		}
		resultRows = append(resultRows, row)
	}
	if err = rows.Err(); err != nil {
		return model.DatasetResult{}, err
	}
	return model.DatasetResult{
		Columns: sqlResultColumns(revision.Fields, columnNames, columnTypes, resultRows), Rows: resultRows,
		Total: int64(len(resultRows)), Page: 1, PageSize: len(resultRows),
		Revision: revision.Revision, Truncated: truncated,
	}, nil
}

func sqlResultColumns(fields []model.DatasetField, names []string, columnTypes []*sql.ColumnType, rows []map[string]any) []model.Column {
	if len(fields) > 0 {
		return resultColumns(fields, names)
	}
	columns := make([]model.Column, 0, len(names))
	for index, name := range names {
		databaseType := ""
		if index < len(columnTypes) && columnTypes[index] != nil {
			databaseType = columnTypes[index].DatabaseTypeName()
		}
		semanticType, role, aggregation := inferSQLColumnType(databaseType, sampleColumnValue(rows, name))
		columns = append(columns, model.Column{
			Name: name, Label: name, Type: semanticType, Role: role, DefaultAggregation: aggregation,
		})
	}
	return columns
}

func inferSQLColumnType(databaseType string, sample any) (semanticType, role, aggregation string) {
	normalized := strings.ToLower(strings.TrimSpace(databaseType))
	base := strings.FieldsFunc(normalized, func(r rune) bool { return r == '(' || r == ' ' })
	if len(base) > 0 {
		switch base[0] {
		case "tinyint", "smallint", "mediumint", "int", "integer", "bigint", "serial":
			return "integer", "measure", "sum"
		case "decimal", "numeric", "number", "float", "double", "real", "money":
			return "number", "measure", "sum"
		case "bool", "boolean", "bit":
			return "boolean", "dimension", ""
		case "date":
			return "date", "time", ""
		case "datetime", "timestamp", "timestamptz", "smalldatetime":
			return "datetime", "time", ""
		case "json", "jsonb":
			return "json", "dimension", ""
		}
	}
	switch sample.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return "integer", "measure", "sum"
	case float32, float64:
		return "number", "measure", "sum"
	case bool:
		return "boolean", "dimension", ""
	case time.Time:
		return "datetime", "time", ""
	default:
		return "string", "dimension", ""
	}
}

func sampleColumnValue(rows []map[string]any, name string) any {
	for _, row := range rows {
		if value := row[name]; value != nil {
			return value
		}
	}
	return nil
}

func prepareSQLParameters(configured []model.DatasetParameter, supplied map[string]any) (map[string]any, error) {
	result := make(map[string]any, len(configured))
	for _, parameter := range configured {
		value, exists := supplied[parameter.Name]
		if !exists && parameter.DefaultValue != "" {
			value = parameter.DefaultValue
			exists = true
		}
		if !exists {
			if parameter.Required {
				return nil, fmt.Errorf("缺少必填参数 %s", parameter.Name)
			}
			value = nil
		}
		if emptyTableParameterValue(value) {
			if parameter.Required {
				return nil, fmt.Errorf("缺少必填参数 %s", parameter.Name)
			}
			value = nil
		}
		converted, err := convertParameterValue(parameter.Type, value)
		if err != nil {
			return nil, fmt.Errorf("参数 %s: %w", parameter.Name, err)
		}
		result[parameter.Name] = converted
	}
	return result, nil
}

func convertParameterValue(parameterType string, value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	switch strings.ToLower(parameterType) {
	case "", "string", "date", "datetime", "select":
		if text, ok := value.(string); ok {
			return text, nil
		}
		return fmt.Sprint(value), nil
	case "integer":
		switch current := value.(type) {
		case int:
			return current, nil
		case int64:
			return current, nil
		case float64:
			if current != float64(int64(current)) {
				return nil, fmt.Errorf("必须是整数")
			}
			return int64(current), nil
		case string:
			parsed, err := strconv.ParseInt(current, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("必须是整数")
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("必须是整数")
		}
	case "number":
		switch current := value.(type) {
		case float64, float32, int, int64:
			return current, nil
		case string:
			parsed, err := strconv.ParseFloat(current, 64)
			if err != nil {
				return nil, fmt.Errorf("必须是数字")
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("必须是数字")
		}
	case "boolean":
		switch current := value.(type) {
		case bool:
			return current, nil
		case string:
			parsed, err := strconv.ParseBool(current)
			if err != nil {
				return nil, fmt.Errorf("必须是布尔值")
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("必须是布尔值")
		}
	case "date_range", "multi_select":
		if _, err := sliceValues(value); err != nil {
			return nil, fmt.Errorf("必须是数组")
		}
		return value, nil
	default:
		return nil, fmt.Errorf("不支持的参数类型 %s", parameterType)
	}
}
