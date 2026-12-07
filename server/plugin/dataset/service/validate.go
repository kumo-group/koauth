package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/kumo-group/koauth/plugin/dataset/model"
)

var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

var (
	fieldTypes = map[string]struct{}{
		"string": {}, "integer": {}, "number": {}, "boolean": {}, "date": {}, "datetime": {}, "json": {},
	}
	fieldRoles   = map[string]struct{}{"dimension": {}, "measure": {}, "time": {}}
	aggregations = map[string]struct{}{
		"": {}, "sum": {}, "count": {}, "countdistinct": {}, "avg": {}, "min": {}, "max": {},
	}
	timeGrains = map[string]struct{}{
		"": {}, "minute": {}, "hour": {}, "day": {}, "week": {}, "month": {}, "quarter": {}, "year": {},
	}
	parameterTypes = map[string]struct{}{
		"string": {}, "integer": {}, "number": {}, "boolean": {}, "date": {}, "datetime": {},
		"date_range": {}, "select": {}, "multi_select": {},
	}
	parameterOperators = map[string]map[string]struct{}{
		"string":       {"eq": {}, "ne": {}, "contains": {}},
		"select":       {"eq": {}, "ne": {}},
		"integer":      {"eq": {}, "ne": {}, "gt": {}, "gte": {}, "lt": {}, "lte": {}},
		"number":       {"eq": {}, "ne": {}, "gt": {}, "gte": {}, "lt": {}, "lte": {}},
		"boolean":      {"eq": {}, "ne": {}},
		"date":         {"eq": {}, "ne": {}, "gt": {}, "gte": {}, "lt": {}, "lte": {}},
		"datetime":     {"eq": {}, "ne": {}, "gt": {}, "gte": {}, "lt": {}, "lte": {}},
		"date_range":   {"between": {}},
		"multi_select": {"in": {}},
	}
)

func normalizeAndValidateSave(req model.SaveDataset) (model.SaveDataset, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Code = strings.TrimSpace(strings.ToLower(req.Code))
	req.Type = strings.TrimSpace(strings.ToLower(req.Type))
	req.Source.TableName = strings.TrimSpace(req.Source.TableName)
	req.Source.SQL = strings.TrimSpace(req.Source.SQL)
	if req.Name == "" {
		return req, fmt.Errorf("数据集名称不能为空")
	}
	if !codePattern.MatchString(req.Code) {
		return req, fmt.Errorf("Code 必须以小写字母开头且只能包含小写字母、数字和下划线")
	}
	if req.Type != model.DatasetTypeTable && req.Type != model.DatasetTypeSQL {
		return req, fmt.Errorf("不支持的数据集类型 %s", req.Type)
	}
	if req.Status == "" {
		req.Status = model.DatasetStatusEnabled
	}
	if req.Status != model.DatasetStatusEnabled && req.Status != model.DatasetStatusDisabled {
		return req, fmt.Errorf("不支持的数据集状态 %s", req.Status)
	}
	if req.Source.Timeout <= 0 {
		req.Source.Timeout = 30
	}
	if req.Source.Timeout > 120 {
		return req, fmt.Errorf("查询超时不能超过 120 秒")
	}
	if req.Source.MaxRows <= 0 {
		req.Source.MaxRows = 1000
	}
	if req.Source.MaxRows > 10000 {
		return req, fmt.Errorf("最大结果行数不能超过 10000")
	}
	if req.Source.CacheTTL < 0 || req.Source.CacheTTL > 86400 {
		return req, fmt.Errorf("缓存时间必须在 0 到 86400 秒之间")
	}

	if req.Type == model.DatasetTypeTable {
		if req.Source.TableName == "" {
			return req, fmt.Errorf("数据表名称不能为空")
		}
		if !isSafeQualifiedIdentifier(req.Source.TableName) {
			return req, fmt.Errorf("数据表名称不合法")
		}
		req.Source.SQL = ""
		var validationErr error
		req.Source.Joins, validationErr = normalizeJoinConfigs(req.Source.Joins)
		if validationErr != nil {
			return req, validationErr
		}
	} else {
		req.Source.TableName = ""
		req.Source.Joins = nil
	}

	var validationErr error
	req.Fields, validationErr = normalizeFieldConfigs(req.Fields, req.Type, joinAliases(req.Source.Joins))
	if validationErr != nil {
		return req, validationErr
	}
	req.Parameters, validationErr = normalizeParameterConfigs(req.Parameters, req.Type, req.Fields)
	if validationErr != nil {
		return req, validationErr
	}
	if req.Type == model.DatasetTypeSQL {
		if err := validateSQLParameterSet(req.Source.SQL, req.Parameters); err != nil {
			return req, err
		}
	}
	return req, nil
}

func normalizeJoinConfigs(joins []model.JoinConfig) ([]model.JoinConfig, error) {
	if len(joins) > 8 {
		return nil, fmt.Errorf("关联表不能超过 8 个")
	}
	availableSources := map[string]struct{}{"base": {}}
	for i := range joins {
		join := &joins[i]
		join.Type = strings.ToLower(strings.TrimSpace(join.Type))
		join.TableName = strings.TrimSpace(join.TableName)
		join.Alias = strings.ToLower(strings.TrimSpace(join.Alias))
		join.LeftSource = strings.ToLower(strings.TrimSpace(join.LeftSource))
		join.LeftField = strings.TrimSpace(join.LeftField)
		join.RightField = strings.TrimSpace(join.RightField)
		if join.Type == "" {
			join.Type = "left"
		}
		if join.Type != "left" && join.Type != "inner" {
			return nil, fmt.Errorf("关联 %d 的类型 %s 不受支持", i+1, join.Type)
		}
		if !isSafeQualifiedIdentifier(join.TableName) {
			return nil, fmt.Errorf("关联 %d 的数据表名称不合法", i+1)
		}
		if !isSafeIdentifier(join.Alias) || join.Alias == "base" {
			return nil, fmt.Errorf("关联 %d 的别名 %q 不合法", i+1, join.Alias)
		}
		if _, exists := availableSources[join.Alias]; exists {
			return nil, fmt.Errorf("关联别名 %s 重复", join.Alias)
		}
		if _, exists := availableSources[join.LeftSource]; !exists {
			return nil, fmt.Errorf("关联 %s 的左侧来源 %s 必须是主表或前面的关联表", join.Alias, join.LeftSource)
		}
		if !isSafeIdentifier(join.LeftField) || !isSafeIdentifier(join.RightField) {
			return nil, fmt.Errorf("关联 %s 的关联字段不合法", join.Alias)
		}
		availableSources[join.Alias] = struct{}{}
	}
	return joins, nil
}

func joinAliases(joins []model.JoinConfig) map[string]struct{} {
	aliases := map[string]struct{}{"base": {}}
	for _, join := range joins {
		aliases[join.Alias] = struct{}{}
	}
	return aliases
}

func modelJoinAliases(joins []model.DatasetJoin) map[string]struct{} {
	aliases := map[string]struct{}{"base": {}}
	for _, join := range joins {
		aliases[join.Alias] = struct{}{}
	}
	return aliases
}

func normalizeFieldConfigs(fields []model.FieldConfig, datasetType string, sourceAliases map[string]struct{}) ([]model.FieldConfig, error) {
	seen := make(map[string]struct{}, len(fields))
	for i := range fields {
		field := &fields[i]
		field.Name = strings.TrimSpace(field.Name)
		field.Type = strings.ToLower(strings.TrimSpace(field.Type))
		field.Role = strings.ToLower(strings.TrimSpace(field.Role))
		field.DefaultAggregation = strings.ToLower(strings.TrimSpace(field.DefaultAggregation))
		field.TimeGrain = strings.ToLower(strings.TrimSpace(field.TimeGrain))
		field.SourceAlias = strings.ToLower(strings.TrimSpace(field.SourceAlias))
		field.SourceField = strings.TrimSpace(field.SourceField)
		if !isSafeIdentifier(field.Name) {
			return nil, fmt.Errorf("字段名 %q 不合法", field.Name)
		}
		if _, exists := seen[field.Name]; exists {
			return nil, fmt.Errorf("字段名 %s 重复", field.Name)
		}
		seen[field.Name] = struct{}{}
		if datasetType == model.DatasetTypeTable {
			if field.SourceAlias == "" {
				field.SourceAlias = "base"
			}
			if field.SourceField == "" {
				field.SourceField = field.Name
			}
			if _, exists := sourceAliases[field.SourceAlias]; !exists {
				return nil, fmt.Errorf("字段 %s 的来源 %s 不存在", field.Name, field.SourceAlias)
			}
			if !isSafeIdentifier(field.SourceField) {
				return nil, fmt.Errorf("字段 %s 的来源字段 %q 不合法", field.Name, field.SourceField)
			}
		} else {
			field.SourceAlias = ""
			field.SourceField = ""
		}
		if field.Label == "" {
			field.Label = field.Name
		}
		if field.Type == "" {
			field.Type = "string"
		}
		if _, exists := fieldTypes[field.Type]; !exists {
			return nil, fmt.Errorf("字段 %s 的类型 %s 不受支持", field.Name, field.Type)
		}
		if field.Role == "" {
			field.Role = "dimension"
		}
		if _, exists := fieldRoles[field.Role]; !exists {
			return nil, fmt.Errorf("字段 %s 的角色 %s 不受支持", field.Name, field.Role)
		}
		if _, exists := aggregations[field.DefaultAggregation]; !exists {
			return nil, fmt.Errorf("字段 %s 的默认聚合 %s 不受支持", field.Name, field.DefaultAggregation)
		}
		if field.DefaultAggregation != "" && !field.Aggregatable {
			return nil, fmt.Errorf("字段 %s 未启用聚合", field.Name)
		}
		if _, exists := timeGrains[field.TimeGrain]; !exists {
			return nil, fmt.Errorf("字段 %s 的时间粒度 %s 不受支持", field.Name, field.TimeGrain)
		}
	}
	return fields, nil
}

func normalizeParameterConfigs(parameters []model.ParameterConfig, datasetType string, fields []model.FieldConfig) ([]model.ParameterConfig, error) {
	seen := make(map[string]struct{}, len(parameters))
	fieldMap := make(map[string]model.FieldConfig, len(fields))
	for _, field := range fields {
		fieldMap[field.Name] = field
	}
	for i := range parameters {
		parameter := &parameters[i]
		parameter.Name = strings.TrimSpace(parameter.Name)
		parameter.Type = strings.ToLower(strings.TrimSpace(parameter.Type))
		parameter.Field = strings.TrimSpace(parameter.Field)
		parameter.Operator = strings.ToLower(strings.TrimSpace(parameter.Operator))
		if !isSafeIdentifier(parameter.Name) {
			return nil, fmt.Errorf("参数名 %q 不合法", parameter.Name)
		}
		if _, exists := seen[parameter.Name]; exists {
			return nil, fmt.Errorf("参数名 %s 重复", parameter.Name)
		}
		seen[parameter.Name] = struct{}{}
		if parameter.Label == "" {
			parameter.Label = parameter.Name
		}
		if parameter.Type == "" {
			parameter.Type = "string"
		}
		if _, exists := parameterTypes[parameter.Type]; !exists {
			return nil, fmt.Errorf("参数 %s 的类型 %s 不受支持", parameter.Name, parameter.Type)
		}
		if datasetType == model.DatasetTypeTable {
			if parameter.Field == "" {
				parameter.Field = parameter.Name
			}
			field, exists := fieldMap[parameter.Field]
			if !exists {
				return nil, fmt.Errorf("参数 %s 绑定的字段 %s 不存在", parameter.Name, parameter.Field)
			}
			if !field.Filterable {
				return nil, fmt.Errorf("参数 %s 绑定的字段 %s 未开启过滤", parameter.Name, parameter.Field)
			}
			if parameter.Operator == "" {
				parameter.Operator = defaultParameterOperator(parameter.Type)
			}
			if _, exists = parameterOperators[parameter.Type][parameter.Operator]; !exists {
				return nil, fmt.Errorf("参数 %s 的过滤方式 %s 不适用于 %s 类型", parameter.Name, parameter.Operator, parameter.Type)
			}
		} else {
			parameter.Field = ""
			parameter.Operator = ""
		}
		if parameter.OptionsJSON != "" {
			var options []any
			if err := json.Unmarshal([]byte(parameter.OptionsJSON), &options); err != nil {
				return nil, fmt.Errorf("参数 %s 的选项必须是 JSON 数组", parameter.Name)
			}
		}
		if (parameter.Type == "date_range" || parameter.Type == "multi_select") && parameter.DefaultValue != "" {
			var values []any
			if err := json.Unmarshal([]byte(parameter.DefaultValue), &values); err != nil {
				return nil, fmt.Errorf("参数 %s 的默认值必须是 JSON 数组", parameter.Name)
			}
		}
	}
	return parameters, nil
}

func defaultParameterOperator(parameterType string) string {
	switch parameterType {
	case "date_range":
		return "between"
	case "multi_select":
		return "in"
	default:
		return "eq"
	}
}

func validateSQLParameterSet(sql string, parameters []model.ParameterConfig) error {
	parsed, optional, err := analyzeDatasetSQL(sql)
	if err != nil {
		return err
	}
	optionalSet := make(map[string]struct{}, len(optional))
	for _, name := range optional {
		optionalSet[name] = struct{}{}
	}
	configured := make(map[string]struct{}, len(parameters))
	for _, parameter := range parameters {
		name := strings.TrimSpace(parameter.Name)
		if !isSafeIdentifier(name) {
			return fmt.Errorf("参数名 %q 不合法", name)
		}
		if _, exists := configured[name]; exists {
			return fmt.Errorf("参数名 %s 重复", name)
		}
		if _, dynamic := optionalSet[name]; dynamic && parameter.Required {
			return fmt.Errorf("动态条件参数 %s 必须设为非必填", name)
		}
		configured[name] = struct{}{}
	}
	for _, name := range parsed {
		if _, exists := configured[name]; !exists {
			return fmt.Errorf("SQL 参数 %s 尚未配置", name)
		}
	}
	parsedSet := make(map[string]struct{}, len(parsed))
	for _, name := range parsed {
		parsedSet[name] = struct{}{}
	}
	for name := range configured {
		if _, exists := parsedSet[name]; !exists {
			return fmt.Errorf("参数 %s 未在 SQL 中使用", name)
		}
	}
	return nil
}

func isSafeIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for i, r := range value {
		if i == 0 {
			if !isWordStart(r) {
				return false
			}
			continue
		}
		if !isWordPart(r) {
			return false
		}
	}
	return true
}

func isSafeQualifiedIdentifier(value string) bool {
	parts := strings.Split(value, ".")
	if len(parts) == 0 || len(parts) > 2 {
		return false
	}
	for _, part := range parts {
		if !isSafeIdentifier(part) {
			return false
		}
	}
	return true
}
