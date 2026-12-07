package service

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/dataset/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func executeTableDataset(ctx context.Context, db *gorm.DB, revision model.DatasetRevision, query model.ExecuteDataset) (model.DatasetResult, error) {
	parameterFilters, err := tableParameterFilters(revision.Parameters, query.Parameters)
	if err != nil {
		return model.DatasetResult{}, err
	}
	query.Filters = append(parameterFilters, query.Filters...)
	if query.Mode == model.QueryModeAggregate {
		return executeTableAggregate(ctx, db, revision, query)
	}
	fieldMap := make(map[string]model.DatasetField, len(revision.Fields))
	for _, field := range revision.Fields {
		fieldMap[field.Name] = field
	}
	selected, err := selectedFields(fieldMap, revision.Fields, query.Fields)
	if err != nil {
		return model.DatasetResult{}, err
	}
	sourceTables, err := tableSourceTables(revision)
	if err != nil {
		return model.DatasetResult{}, err
	}
	countBase, err := buildTableQuery(ctx, db, revision)
	if err != nil {
		return model.DatasetResult{}, err
	}
	countDB, err := applyTableFilters(countBase, fieldMap, sourceTables, query.Filters)
	if err != nil {
		return model.DatasetResult{}, err
	}
	var total int64
	if err = countDB.Count(&total).Error; err != nil {
		return model.DatasetResult{}, err
	}

	dataBase, err := buildTableQuery(ctx, db, revision)
	if err != nil {
		return model.DatasetResult{}, err
	}
	dataDB, err := applyTableFilters(dataBase, fieldMap, sourceTables, query.Filters)
	if err != nil {
		return model.DatasetResult{}, err
	}
	columns := make([]clause.Column, 0, len(selected))
	for _, name := range selected {
		column, columnErr := tableFieldColumn(fieldMap[name], sourceTables)
		if columnErr != nil {
			return model.DatasetResult{}, columnErr
		}
		column.Alias = name
		columns = append(columns, column)
	}
	dataDB = dataDB.Clauses(clause.Select{Columns: columns})
	if len(query.Sort) > 0 {
		orderColumns := make([]clause.OrderByColumn, 0, len(query.Sort))
		for _, sortItem := range query.Sort {
			field, exists := fieldMap[sortItem.Field]
			if !exists || !field.Sortable {
				return model.DatasetResult{}, fmt.Errorf("字段 %s 不允许排序", sortItem.Field)
			}
			column, columnErr := tableFieldColumn(field, sourceTables)
			if columnErr != nil {
				return model.DatasetResult{}, columnErr
			}
			direction := strings.ToLower(sortItem.Direction)
			if direction != "" && direction != "asc" && direction != "desc" {
				return model.DatasetResult{}, fmt.Errorf("排序方向 %s 不合法", sortItem.Direction)
			}
			orderColumns = append(orderColumns, clause.OrderByColumn{Column: column, Desc: direction == "desc"})
		}
		dataDB = dataDB.Clauses(clause.OrderBy{Columns: orderColumns})
	}

	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	pageSizeLimit := common.MaxPageSize
	if exportPageSize := exportPageSizeFromContext(ctx); exportPageSize > 0 {
		pageSizeLimit = exportPageSize
	}
	if pageSize > pageSizeLimit {
		pageSize = pageSizeLimit
	}
	if revision.MaxRows > 0 && pageSize > revision.MaxRows {
		pageSize = revision.MaxRows
	}
	var rows []map[string]any
	if err = dataDB.Limit(pageSize).Offset((page - 1) * pageSize).Find(&rows).Error; err != nil {
		return model.DatasetResult{}, err
	}
	normalizeRows(rows, fieldMap)
	return model.DatasetResult{
		Columns: resultColumns(revision.Fields, selected), Rows: rows, Total: total,
		Page: page, PageSize: pageSize, Revision: revision.Revision,
	}, nil
}

func selectedFields(fieldMap map[string]model.DatasetField, fields []model.DatasetField, requested []string) ([]string, error) {
	if len(requested) == 0 {
		selected := make([]string, 0, len(fields))
		for _, field := range fields {
			if field.Visible {
				selected = append(selected, field.Name)
			}
		}
		if len(selected) == 0 {
			return nil, fmt.Errorf("数据集没有可见字段")
		}
		return selected, nil
	}
	selected := make([]string, 0, len(requested))
	seen := make(map[string]struct{}, len(requested))
	for _, name := range requested {
		if _, exists := fieldMap[name]; !exists {
			return nil, fmt.Errorf("字段 %s 不在数据集白名单中", name)
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		selected = append(selected, name)
	}
	return selected, nil
}

func applyTableFilters(db *gorm.DB, fields map[string]model.DatasetField, sourceTables map[string]string, filters []model.QueryFilter) (*gorm.DB, error) {
	for _, filter := range filters {
		field, exists := fields[filter.Field]
		if !exists || !field.Filterable {
			return nil, fmt.Errorf("字段 %s 不允许过滤", filter.Field)
		}
		column, err := tableFieldColumn(field, sourceTables)
		if err != nil {
			return nil, err
		}
		switch strings.ToLower(filter.Operator) {
		case "eq":
			db = db.Where(clause.Eq{Column: column, Value: filter.Value})
		case "ne":
			db = db.Where(clause.Neq{Column: column, Value: filter.Value})
		case "gt":
			db = db.Where(clause.Gt{Column: column, Value: filter.Value})
		case "gte":
			db = db.Where(clause.Gte{Column: column, Value: filter.Value})
		case "lt":
			db = db.Where(clause.Lt{Column: column, Value: filter.Value})
		case "lte":
			db = db.Where(clause.Lte{Column: column, Value: filter.Value})
		case "like":
			db = db.Where(clause.Like{Column: column, Value: filter.Value})
		case "in":
			values, err := sliceValues(filter.Value)
			if err != nil {
				return nil, fmt.Errorf("字段 %s 的 in 参数必须是数组", filter.Field)
			}
			db = db.Where(clause.IN{Column: column, Values: values})
		case "between":
			values, err := sliceValues(filter.Value)
			if err != nil || len(values) != 2 {
				return nil, fmt.Errorf("字段 %s 的 between 参数必须包含两个值", filter.Field)
			}
			db = db.Where(clause.And(clause.Gte{Column: column, Value: values[0]}, clause.Lte{Column: column, Value: values[1]}))
		case "isnull":
			db = db.Where(clause.Eq{Column: column, Value: nil})
		case "notnull":
			db = db.Where(clause.Neq{Column: column, Value: nil})
		default:
			return nil, fmt.Errorf("不支持的过滤操作符 %s", filter.Operator)
		}
	}
	return db, nil
}

func tableParameterFilters(parameters []model.DatasetParameter, supplied map[string]any) ([]model.QueryFilter, error) {
	filters := make([]model.QueryFilter, 0, len(parameters))
	for _, parameter := range parameters {
		value, exists := supplied[parameter.Name]
		if !exists && parameter.DefaultValue != "" {
			value = parameter.DefaultValue
			if parameter.Type == "date_range" || parameter.Type == "multi_select" {
				var values []any
				if err := json.Unmarshal([]byte(parameter.DefaultValue), &values); err != nil {
					return nil, fmt.Errorf("参数 %s 的默认值不是有效数组", parameter.Name)
				}
				value = values
			}
			exists = true
		}
		if !exists || emptyTableParameterValue(value) {
			if parameter.Required {
				return nil, fmt.Errorf("缺少必填参数 %s", parameter.Name)
			}
			continue
		}
		converted, err := convertParameterValue(parameter.Type, value)
		if err != nil {
			return nil, fmt.Errorf("参数 %s: %w", parameter.Name, err)
		}
		field := parameter.Field
		if field == "" {
			field = parameter.Name
		}
		operator := strings.ToLower(parameter.Operator)
		if operator == "" {
			operator = defaultParameterOperator(parameter.Type)
		}
		if operator == "contains" {
			operator = "like"
			converted = "%" + fmt.Sprint(converted) + "%"
		}
		filters = append(filters, model.QueryFilter{Field: field, Operator: operator, Value: converted})
	}
	return filters, nil
}

func emptyTableParameterValue(value any) bool {
	if value == nil {
		return true
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text) == ""
	}
	current := reflect.ValueOf(value)
	return (current.Kind() == reflect.Slice || current.Kind() == reflect.Array) && current.Len() == 0
}

func tableSourceTables(revision model.DatasetRevision) (map[string]string, error) {
	sources := map[string]string{"base": revision.SourceTable}
	for _, join := range revision.Joins {
		if !isSafeQualifiedIdentifier(join.SourceTable) || !isSafeIdentifier(join.Alias) || join.Alias == "base" {
			return nil, fmt.Errorf("关联表配置不合法")
		}
		if _, exists := sources[join.Alias]; exists {
			return nil, fmt.Errorf("关联别名 %s 重复", join.Alias)
		}
		if _, exists := sources[join.LeftSource]; !exists {
			return nil, fmt.Errorf("关联 %s 的左侧来源 %s 不存在", join.Alias, join.LeftSource)
		}
		sources[join.Alias] = join.Alias
	}
	return sources, nil
}

func tableFieldColumn(field model.DatasetField, sourceTables map[string]string) (clause.Column, error) {
	sourceAlias := field.SourceAlias
	if sourceAlias == "" {
		sourceAlias = "base"
	}
	sourceField := field.SourceField
	if sourceField == "" {
		sourceField = field.Name
	}
	tableName, exists := sourceTables[sourceAlias]
	if !exists || !isSafeIdentifier(sourceField) {
		return clause.Column{}, fmt.Errorf("字段 %s 的来源配置不合法", field.Name)
	}
	return clause.Column{Table: tableName, Name: sourceField}, nil
}

func buildTableQuery(ctx context.Context, db *gorm.DB, revision model.DatasetRevision) (*gorm.DB, error) {
	modelValue, err := dynamicTableModel(db, revision.SourceTable)
	if err != nil {
		return nil, err
	}
	query := db.WithContext(ctx).Model(modelValue).Table(revision.SourceTable)
	sources := map[string]string{"base": revision.SourceTable}
	for _, join := range revision.Joins {
		joinType := strings.ToLower(join.Type)
		if joinType != "left" && joinType != "inner" {
			return nil, fmt.Errorf("关联 %s 的类型 %s 不受支持", join.Alias, join.Type)
		}
		leftTable, exists := sources[join.LeftSource]
		if !exists || !isSafeQualifiedIdentifier(join.SourceTable) || !isSafeIdentifier(join.Alias) ||
			!isSafeIdentifier(join.LeftField) || !isSafeIdentifier(join.RightField) {
			return nil, fmt.Errorf("关联 %s 的配置不合法", join.Alias)
		}
		joinModel, modelErr := dynamicTableModel(db, join.SourceTable)
		if modelErr != nil {
			return nil, modelErr
		}
		joinSubquery := db.WithContext(ctx).Model(joinModel).Table(join.SourceTable)
		joinSQL := strings.ToUpper(joinType) + " JOIN (?) AS " + quoteIdentifier(db, join.Alias) +
			" ON " + quoteTableColumn(db, leftTable, join.LeftField) +
			" = " + quoteTableColumn(db, join.Alias, join.RightField)
		query = query.Joins(joinSQL, joinSubquery)
		sources[join.Alias] = join.Alias
	}
	return query, nil
}

func sliceValues(value any) ([]any, error) {
	ref := reflect.ValueOf(value)
	if !ref.IsValid() || (ref.Kind() != reflect.Slice && ref.Kind() != reflect.Array) {
		return nil, fmt.Errorf("not a slice")
	}
	values := make([]any, ref.Len())
	for i := 0; i < ref.Len(); i++ {
		values[i] = ref.Index(i).Interface()
	}
	return values, nil
}

func dynamicTableModel(db *gorm.DB, tableName string) (any, error) {
	if !db.Migrator().HasTable(tableName) {
		return nil, fmt.Errorf("数据表 %s 不存在", tableName)
	}
	columns, err := db.Migrator().ColumnTypes(tableName)
	if err != nil {
		return nil, err
	}
	if len(columns) == 0 {
		return nil, fmt.Errorf("数据表 %s 没有可读取字段", tableName)
	}
	structFields := make([]reflect.StructField, 0, len(columns))
	for i, column := range columns {
		name := column.Name()
		if !isSafeIdentifier(name) {
			return nil, fmt.Errorf("数据表包含暂不支持的字段名 %s", name)
		}
		structFields = append(structFields, reflect.StructField{
			Name: fmt.Sprintf("Field%04d", i),
			Type: reflect.TypeOf(""),
			Tag:  reflect.StructTag(fmt.Sprintf(`gorm:"column:%s"`, name)),
		})
	}
	return reflect.New(reflect.StructOf(structFields)).Interface(), nil
}

func normalizeRows(rows []map[string]any, fields map[string]model.DatasetField) {
	for _, row := range rows {
		for key, value := range row {
			if bytes, ok := value.([]byte); ok {
				value = string(bytes)
			}
			text, isString := value.(string)
			if !isString {
				row[key] = value
				continue
			}
			switch strings.ToLower(fields[key].Type) {
			case "integer":
				if parsed, err := strconv.ParseInt(text, 10, 64); err == nil {
					value = parsed
				}
			case "number":
				if parsed, err := strconv.ParseFloat(text, 64); err == nil {
					value = parsed
				}
			case "boolean":
				if parsed, err := strconv.ParseBool(text); err == nil {
					value = parsed
				}
			}
			row[key] = value
		}
	}
}

func executeTableAggregate(ctx context.Context, db *gorm.DB, revision model.DatasetRevision, query model.ExecuteDataset) (model.DatasetResult, error) {
	if len(query.Measures) == 0 {
		return model.DatasetResult{}, fmt.Errorf("聚合查询至少需要一个指标")
	}
	fieldMap := make(map[string]model.DatasetField, len(revision.Fields))
	for _, field := range revision.Fields {
		fieldMap[field.Name] = field
	}
	sourceTables, err := tableSourceTables(revision)
	if err != nil {
		return model.DatasetResult{}, err
	}
	base, err := buildTableQuery(ctx, db, revision)
	if err != nil {
		return model.DatasetResult{}, err
	}
	base, err = applyTableFilters(base, fieldMap, sourceTables, query.Filters)
	if err != nil {
		return model.DatasetResult{}, err
	}

	selectParts := make([]string, 0, len(query.Dimensions)+len(query.Measures))
	groupParts := make([]string, 0, len(query.Dimensions))
	resultFields := make(map[string]model.DatasetField, len(query.Dimensions)+len(query.Measures))
	columns := make([]model.Column, 0, len(query.Dimensions)+len(query.Measures))
	for _, name := range query.Dimensions {
		field, exists := fieldMap[name]
		if !exists || (field.Role != "dimension" && field.Role != "time") {
			return model.DatasetResult{}, fmt.Errorf("字段 %s 不能作为维度", name)
		}
		column, columnErr := tableFieldColumn(field, sourceTables)
		if columnErr != nil {
			return model.DatasetResult{}, columnErr
		}
		quoted := quoteTableColumn(db, column.Table, column.Name)
		selectParts = append(selectParts, quoted+" AS "+quoteIdentifier(db, name))
		groupParts = append(groupParts, quoted)
		resultFields[name] = field
		columns = append(columns, model.Column{
			Name: name, Label: field.Label, Type: field.Type, Role: field.Role,
			Format: field.Format, Unit: field.Unit, Precision: field.Precision,
		})
	}

	measureAliases := make(map[string]struct{}, len(query.Measures))
	for _, measure := range query.Measures {
		field, exists := fieldMap[measure.Field]
		if !exists || !field.Aggregatable {
			return model.DatasetResult{}, fmt.Errorf("字段 %s 不允许聚合", measure.Field)
		}
		aggregation := strings.ToLower(measure.Aggregation)
		if aggregation == "" {
			aggregation = strings.ToLower(field.DefaultAggregation)
		}
		function, ok := map[string]string{
			"sum": "SUM", "count": "COUNT", "countdistinct": "COUNT",
			"avg": "AVG", "min": "MIN", "max": "MAX",
		}[aggregation]
		if !ok {
			return model.DatasetResult{}, fmt.Errorf("不支持的聚合函数 %s", measure.Aggregation)
		}
		alias := strings.TrimSpace(measure.Alias)
		if alias == "" {
			alias = measure.Field + "_" + aggregation
		}
		if !isSafeIdentifier(alias) {
			return model.DatasetResult{}, fmt.Errorf("指标别名 %s 不合法", alias)
		}
		if _, exists := measureAliases[alias]; exists {
			return model.DatasetResult{}, fmt.Errorf("指标别名 %s 重复", alias)
		}
		if _, exists := resultFields[alias]; exists {
			return model.DatasetResult{}, fmt.Errorf("指标别名 %s 不能与维度名重复", alias)
		}
		label := strings.TrimSpace(measure.Label)
		if utf8.RuneCountInString(label) > 128 {
			return model.DatasetResult{}, fmt.Errorf("指标显示名称不能超过 128 个字符")
		}
		if label == "" {
			label = alias
		}
		measureAliases[alias] = struct{}{}
		column, columnErr := tableFieldColumn(field, sourceTables)
		if columnErr != nil {
			return model.DatasetResult{}, columnErr
		}
		columnExpr := quoteTableColumn(db, column.Table, column.Name)
		if aggregation == "countdistinct" {
			columnExpr = "DISTINCT " + columnExpr
		}
		selectParts = append(selectParts, function+"("+columnExpr+") AS "+quoteIdentifier(db, alias))
		resultField := field
		resultField.Name = alias
		resultField.Label = label
		resultField.Type = "number"
		resultField.Role = "measure"
		resultFields[alias] = resultField
		columns = append(columns, model.Column{
			Name: alias, Label: label, Type: "number", Role: "measure",
			DefaultAggregation: aggregation, Unit: field.Unit, Precision: field.Precision, Format: field.Format,
		})
	}

	dataDB := base.Select(strings.Join(selectParts, ", "))
	if len(groupParts) > 0 {
		dataDB = dataDB.Group(strings.Join(groupParts, ", "))
	}
	for _, sortItem := range query.Sort {
		if _, isDimension := resultFields[sortItem.Field]; !isDimension {
			return model.DatasetResult{}, fmt.Errorf("字段 %s 不允许排序", sortItem.Field)
		}
		direction := strings.ToLower(sortItem.Direction)
		if direction != "" && direction != "asc" && direction != "desc" {
			return model.DatasetResult{}, fmt.Errorf("排序方向 %s 不合法", sortItem.Direction)
		}
		dataDB = dataDB.Order(clause.OrderByColumn{Column: clause.Column{Name: sortItem.Field}, Desc: direction == "desc"})
	}
	maxRows := revision.MaxRows
	if maxRows <= 0 {
		maxRows = 1000
	}
	var rows []map[string]any
	if err = dataDB.Limit(maxRows + 1).Scan(&rows).Error; err != nil {
		return model.DatasetResult{}, err
	}
	truncated := len(rows) > maxRows
	if truncated {
		rows = rows[:maxRows]
	}
	normalizeRows(rows, resultFields)
	return model.DatasetResult{
		Columns: columns, Rows: rows, Total: int64(len(rows)), Page: 1, PageSize: len(rows),
		Revision: revision.Revision, Truncated: truncated,
	}, nil
}

func quoteIdentifier(db *gorm.DB, identifier string) string {
	var builder strings.Builder
	db.Dialector.QuoteTo(&builder, identifier)
	return builder.String()
}

func quoteTableColumn(db *gorm.DB, tableName, columnName string) string {
	parts := strings.Split(tableName, ".")
	quoted := make([]string, 0, len(parts))
	for _, part := range parts {
		quoted = append(quoted, quoteIdentifier(db, part))
	}
	return strings.Join(quoted, ".") + "." + quoteIdentifier(db, columnName)
}
