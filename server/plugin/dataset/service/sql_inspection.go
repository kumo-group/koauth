package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/kumo-group/koauth/plugin/dataset/model"
)

const sqlInspectionTimeout = 10 * time.Second

// InspectSQL validates a Dataset SQL query against its configured database and
// returns result metadata without reading result rows.
func (s DatasetService) InspectSQL(ctx context.Context, alias, query string) ([]model.ColumnInfo, error) {
	parameters, optionalParameters, err := analyzeDatasetSQL(query)
	if err != nil {
		return nil, err
	}
	values := make(map[string]any, len(parameters))
	for _, name := range parameters {
		values[name] = nil
	}
	for _, name := range optionalParameters {
		values[name] = true
	}
	rendered, err := renderDatasetSQL(query, values)
	if err != nil {
		return nil, err
	}
	compiled, args, err := CompileNamedSQL(rendered, values)
	if err != nil {
		return nil, err
	}
	compiled = strings.TrimSpace(compiled)
	compiled = strings.TrimSpace(strings.TrimSuffix(compiled, ";"))
	inspectionQuery := "SELECT * FROM (" + compiled + ") AS dataset_sql_fields LIMIT 0"

	db, err := resolveDatasetDB(alias)
	if err != nil {
		return nil, err
	}
	inspectionCtx, cancel := context.WithTimeout(ctx, sqlInspectionTimeout)
	defer cancel()
	tx := db.WithContext(inspectionCtx).Begin(&sql.TxOptions{ReadOnly: true})
	if tx.Error != nil {
		return nil, fmt.Errorf("无法开启只读 SQL 检查: %w", tx.Error)
	}
	defer tx.Rollback()

	rows, err := tx.Raw(inspectionQuery, args...).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	columns := make([]model.ColumnInfo, 0, len(columnTypes))
	seen := make(map[string]struct{}, len(columnTypes))
	for _, column := range columnTypes {
		name := column.Name()
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("SQL 返回字段名 %s 重复，请使用 AS 设置唯一别名", name)
		}
		seen[name] = struct{}{}
		nullable, _ := column.Nullable()
		columns = append(columns, model.ColumnInfo{
			Name:         name,
			DatabaseType: column.DatabaseTypeName(),
			Nullable:     nullable,
		})
	}
	return columns, nil
}
