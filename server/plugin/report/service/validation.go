package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	datasetModel "github.com/kumo-group/koauth/plugin/dataset/model"
	datasetService "github.com/kumo-group/koauth/plugin/dataset/service"
	reportModel "github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
)

var reportCodePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{1,63}$`)
var reportKeyPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
var reportAliasPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)

var reportBlockTypes = map[string]bool{
	"text": true, "table": true, "group_table": true,
	"pivot": true, "stat": true, "chart": true,
}

var reportChartTypes = map[string]bool{"line": true, "area": true, "bar": true, "pie": true, "donut": true, "scatter": true}

var reportParameterTypes = map[string]bool{
	"string": true, "integer": true, "number": true, "boolean": true,
	"date": true, "datetime": true, "date_range": true, "select": true, "multi_select": true,
}

func normalizeAndValidate(input *reportModel.SaveReport) error {
	limits := plugin.GetConfig()
	input.Name, input.Code = strings.TrimSpace(input.Name), strings.TrimSpace(input.Code)
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 128 {
		return validationError("报表名称不能为空且不能超过 128 个字符")
	}
	if !reportCodePattern.MatchString(input.Code) {
		return validationError("报表 Code 必须以字母开头，只能包含字母、数字、下划线和连字符")
	}
	if utf8.RuneCountInString(input.Description) > 1024 {
		return validationError("报表描述不能超过 1024 个字符")
	}
	if len(input.Definition.Blocks) == 0 || len(input.Definition.Blocks) > limits.MaxBlocks {
		return fmt.Errorf("%w: 报表需要 1 到 %d 个内容块", ErrReportLimit, limits.MaxBlocks)
	}
	if len(input.Definition.Parameters) > limits.MaxParameters {
		return fmt.Errorf("%w: 报表参数最多 %d 个", ErrReportLimit, limits.MaxParameters)
	}
	input.Definition.SchemaVersion = 1
	normalizePage(&input.Definition.Page)
	if utf8.RuneCountInString(input.Definition.Header) > 1000 || utf8.RuneCountInString(input.Definition.Footer) > 1000 {
		return validationError("报表页眉或页脚不能超过 1000 个字符")
	}

	blockKeys := make(map[string]struct{}, len(input.Definition.Blocks))
	for i := range input.Definition.Blocks {
		block := &input.Definition.Blocks[i]
		block.Key, block.Type, block.Title = strings.TrimSpace(block.Key), strings.ToLower(strings.TrimSpace(block.Type)), strings.TrimSpace(block.Title)
		if !reportKeyPattern.MatchString(block.Key) {
			return validationError(fmt.Sprintf("第 %d 个内容块 Key 不合法", i+1))
		}
		if _, exists := blockKeys[block.Key]; exists {
			return validationError(fmt.Sprintf("内容块 Key %s 重复", block.Key))
		}
		blockKeys[block.Key] = struct{}{}
		if !reportBlockTypes[block.Type] {
			return validationError(fmt.Sprintf("内容块 %s 类型不受支持", block.Key))
		}
		block.ChartType = strings.ToLower(strings.TrimSpace(block.ChartType))
		if block.Type == "chart" && !reportChartTypes[block.ChartType] {
			return validationError(fmt.Sprintf("内容块 %s 图表类型不受支持", block.Key))
		}
		if block.Title == "" || utf8.RuneCountInString(block.Title) > 128 || utf8.RuneCountInString(block.Content) > 4000 {
			return validationError(fmt.Sprintf("内容块 %s 的标题不能为空，标题或内容不能超过长度限制", block.Key))
		}
		if block.Type == "text" || block.Type == "image" {
			continue
		}
		block.DatasetCode = strings.TrimSpace(block.DatasetCode)
		if block.DatasetCode == "" {
			return validationError(fmt.Sprintf("内容块 %s 未选择数据集", block.Key))
		}
		if block.Span <= 0 || block.Span > 24 {
			block.Span = 24
		}
		if block.Height < 120 || block.Height > 1200 {
			block.Height = 360
		}
		if block.Query.Mode == "" {
			block.Query.Mode = datasetModel.QueryModeDetail
		}
		if block.Query.Mode != datasetModel.QueryModeDetail && block.Query.Mode != datasetModel.QueryModeAggregate {
			return validationError(fmt.Sprintf("内容块 %s 查询模式不合法", block.Key))
		}
		if len(block.Query.Fields) > 100 || len(block.Query.Filters) > 50 || len(block.Query.Sort) > 10 ||
			len(block.Query.Dimensions) > 20 || len(block.Query.Measures) > 20 || len(block.Query.Parameters) > 50 || len(block.Columns) > 100 {
			return fmt.Errorf("%w: 内容块 %s 查询配置过大", ErrReportLimit, block.Key)
		}
		if len(block.Pivot.RowFields) > 20 {
			return fmt.Errorf("%w: 内容块 %s 交叉表行维度过多", ErrReportLimit, block.Key)
		}
		block.Query.DatasetCode, block.Query.Revision = block.DatasetCode, block.Revision
		block.Chart.CategoryField = strings.TrimSpace(block.Chart.CategoryField)
		block.Chart.SeriesField = strings.TrimSpace(block.Chart.SeriesField)
		for j := range block.Chart.ValueFields {
			block.Chart.ValueFields[j] = strings.TrimSpace(block.Chart.ValueFields[j])
		}
		for j := range block.GroupBy {
			block.GroupBy[j] = strings.TrimSpace(block.GroupBy[j])
		}
		for j := range block.Pivot.RowFields {
			block.Pivot.RowFields[j] = strings.TrimSpace(block.Pivot.RowFields[j])
		}
		block.Pivot.ColumnField, block.Pivot.ValueField = strings.TrimSpace(block.Pivot.ColumnField), strings.TrimSpace(block.Pivot.ValueField)
		for j := range block.Columns {
			column := &block.Columns[j]
			column.Field, column.Label = strings.TrimSpace(column.Field), strings.TrimSpace(column.Label)
			if column.Label == "" {
				column.Label = column.Field
			}
			column.Align = strings.ToLower(strings.TrimSpace(column.Align))
			column.Format = strings.ToLower(strings.TrimSpace(column.Format))
			column.Aggregate = strings.ToLower(strings.TrimSpace(column.Aggregate))
			if column.Align == "" {
				column.Align = "left"
			}
			if column.Align != "left" && column.Align != "center" && column.Align != "right" {
				return validationError(fmt.Sprintf("内容块 %s 的列对齐方式不合法", block.Key))
			}
			if column.Format != "" && column.Format != "number" && column.Format != "currency" && column.Format != "percent" {
				return validationError(fmt.Sprintf("内容块 %s 的列格式不合法", block.Key))
			}
			if column.Aggregate != "" && column.Aggregate != "sum" && column.Aggregate != "avg" && column.Aggregate != "count" {
				return validationError(fmt.Sprintf("内容块 %s 的小计方式不合法", block.Key))
			}
			if column.Width < 60 || column.Width > 800 {
				column.Width = 140
			}
		}
	}

	parameterNames := make(map[string]struct{}, len(input.Definition.Parameters))
	bindings := make(map[string]struct{})
	for i := range input.Definition.Parameters {
		parameter := &input.Definition.Parameters[i]
		parameter.Name, parameter.Label, parameter.Type = strings.TrimSpace(parameter.Name), strings.TrimSpace(parameter.Label), strings.ToLower(strings.TrimSpace(parameter.Type))
		if !reportKeyPattern.MatchString(parameter.Name) || parameter.Label == "" || utf8.RuneCountInString(parameter.Label) > 128 || !reportParameterTypes[parameter.Type] {
			return validationError(fmt.Sprintf("第 %d 个报表参数配置不合法", i+1))
		}
		if _, exists := parameterNames[parameter.Name]; exists {
			return validationError(fmt.Sprintf("报表参数 %s 重复", parameter.Name))
		}
		parameterNames[parameter.Name] = struct{}{}
		if len(parameter.Options) > 200 || len(parameter.Bindings) == 0 {
			return validationError(fmt.Sprintf("报表参数 %s 必须绑定数据集参数且选项不能超过 200 个", parameter.Name))
		}
		for j := range parameter.Bindings {
			binding := &parameter.Bindings[j]
			binding.BlockKey, binding.Parameter = strings.TrimSpace(binding.BlockKey), strings.TrimSpace(binding.Parameter)
			if _, exists := blockKeys[binding.BlockKey]; !exists || binding.Parameter == "" {
				return validationError(fmt.Sprintf("报表参数 %s 的绑定目标不合法", parameter.Name))
			}
			key := binding.BlockKey + "\x00" + binding.Parameter
			if _, exists := bindings[key]; exists {
				return validationError(fmt.Sprintf("数据块参数 %s.%s 被重复绑定", binding.BlockKey, binding.Parameter))
			}
			bindings[key] = struct{}{}
		}
	}
	return nil
}

func normalizePage(page *reportModel.PageConfig) {
	page.Size, page.Orientation = strings.ToUpper(strings.TrimSpace(page.Size)), strings.ToLower(strings.TrimSpace(page.Orientation))
	if page.Size != "A3" && page.Size != "A4" {
		page.Size = "A4"
	}
	if page.Orientation != "landscape" && page.Orientation != "portrait" {
		page.Orientation = "portrait"
	}
	if page.MarginTop < 0 || page.MarginTop > 50 {
		page.MarginTop = 12
	}
	if page.MarginRight < 0 || page.MarginRight > 50 {
		page.MarginRight = 12
	}
	if page.MarginBottom < 0 || page.MarginBottom > 50 {
		page.MarginBottom = 12
	}
	if page.MarginLeft < 0 || page.MarginLeft > 50 {
		page.MarginLeft = 12
	}
}

func validateContracts(ctx context.Context, definition *reportModel.Definition) error {
	descriptions := make(map[string]datasetModel.DatasetDescription)
	outputs := make(map[string]map[string]datasetModel.Column)
	for i := range definition.Blocks {
		block := &definition.Blocks[i]
		if block.Type == "text" || block.Type == "image" {
			continue
		}
		description, err := datasetService.Service.Dataset.Describe(ctx, block.DatasetCode, block.Revision)
		if err != nil {
			return validationError(fmt.Sprintf("内容块 %s 的数据集不可用", block.Key))
		}
		output, err := validateBlockContract(block, description)
		if err != nil {
			return fmt.Errorf("内容块 %s: %w", block.Key, err)
		}
		block.Revision, block.Query.Revision = description.Revision, description.Revision
		descriptions[block.Key], outputs[block.Key] = description, output
		if len(block.Columns) == 0 && (block.Type == "table" || block.Type == "group_table") {
			for _, column := range orderedOutputColumns(*block, description, output) {
				block.Columns = append(block.Columns, reportModel.ColumnConfig{Field: column.Name, Label: column.Label, Width: 140, Align: defaultColumnAlign(column.Type)})
			}
		}
		for _, column := range block.Columns {
			if _, exists := output[column.Field]; !exists {
				return validationError(fmt.Sprintf("列 %s 不在内容块查询结果中", column.Field))
			}
		}
		if block.Type == "pivot" {
			block.Columns = nil
		}
	}

	bound := make(map[string]struct{})
	for i := range definition.Parameters {
		parameter := &definition.Parameters[i]
		for _, binding := range parameter.Bindings {
			description, exists := descriptions[binding.BlockKey]
			if !exists {
				return validationError(fmt.Sprintf("报表参数 %s 不能绑定静态内容块", parameter.Name))
			}
			datasetParameter, exists := datasetParameterByName(description.Parameters, binding.Parameter)
			if !exists {
				return validationError(fmt.Sprintf("数据块 %s 不存在参数 %s", binding.BlockKey, binding.Parameter))
			}
			if datasetParameter.Type != parameter.Type {
				return validationError(fmt.Sprintf("报表参数 %s 与 Dataset 参数类型不一致", parameter.Name))
			}
			if datasetParameter.Required {
				parameter.Required = true
			}
			bound[binding.BlockKey+"\x00"+binding.Parameter] = struct{}{}
		}
	}
	for _, block := range definition.Blocks {
		description, exists := descriptions[block.Key]
		if !exists {
			continue
		}
		for _, parameter := range description.Parameters {
			if !parameter.Required {
				continue
			}
			if value, exists := block.Query.Parameters[parameter.Name]; exists && !emptyValue(value) {
				continue
			}
			if _, exists := bound[block.Key+"\x00"+parameter.Name]; !exists {
				return validationError(fmt.Sprintf("内容块 %s 缺少必填参数 %s 的固定值或报表参数绑定", block.Key, parameter.Label))
			}
		}
	}
	return nil
}

func orderedOutputColumns(block reportModel.BlockConfig, description datasetModel.DatasetDescription, output map[string]datasetModel.Column) []datasetModel.Column {
	names := make([]string, 0, len(output))
	if block.Query.Mode == datasetModel.QueryModeAggregate {
		names = append(names, block.Query.Dimensions...)
		for _, measure := range block.Query.Measures {
			names = append(names, measure.Alias)
		}
	} else if len(block.Query.Fields) > 0 {
		names = append(names, block.Query.Fields...)
	} else {
		for _, column := range description.Columns {
			names = append(names, column.Name)
		}
	}
	columns := make([]datasetModel.Column, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if _, exists := seen[name]; exists {
			continue
		}
		if column, exists := output[name]; exists {
			columns = append(columns, column)
			seen[name] = struct{}{}
		}
	}
	return columns
}

func validateBlockContract(block *reportModel.BlockConfig, description datasetModel.DatasetDescription) (map[string]datasetModel.Column, error) {
	columns := make(map[string]datasetModel.Column, len(description.Columns))
	for _, column := range description.Columns {
		columns[column.Name] = column
	}
	parameters := make(map[string]struct{}, len(description.Parameters))
	for _, parameter := range description.Parameters {
		parameters[parameter.Name] = struct{}{}
	}
	for name := range block.Query.Parameters {
		if _, exists := parameters[name]; !exists {
			return nil, validationError(fmt.Sprintf("Dataset 参数 %s 不存在", name))
		}
	}
	for _, name := range block.Query.Fields {
		if _, exists := columns[name]; !exists {
			return nil, validationError(fmt.Sprintf("字段 %s 不存在", name))
		}
	}
	output := make(map[string]datasetModel.Column)
	if block.Query.Mode == datasetModel.QueryModeAggregate {
		if !description.Capabilities.Aggregate {
			return nil, validationError("当前 Dataset 不支持聚合")
		}
		for _, name := range block.Query.Dimensions {
			column, exists := columns[name]
			if !exists || (column.Role != "dimension" && column.Role != "time") {
				return nil, validationError(fmt.Sprintf("维度 %s 不可用", name))
			}
			output[name] = column
		}
		for _, measure := range block.Query.Measures {
			column, exists := columns[measure.Field]
			if !exists || !column.Aggregatable || !reportAliasPattern.MatchString(measure.Alias) {
				return nil, validationError(fmt.Sprintf("指标 %s 或别名不合法", measure.Field))
			}
			column.Name, column.Label, column.Type, column.Role = measure.Alias, measure.Alias, "number", "measure"
			output[measure.Alias] = column
		}
	} else if len(block.Query.Fields) > 0 {
		for _, name := range block.Query.Fields {
			output[name] = columns[name]
		}
	} else {
		for _, column := range description.Columns {
			if column.Name != "" {
				output[column.Name] = column
			}
		}
	}
	for _, filter := range block.Query.Filters {
		column, exists := columns[filter.Field]
		if !exists || !column.Filterable {
			return nil, validationError(fmt.Sprintf("过滤字段 %s 不可用", filter.Field))
		}
	}
	if block.Type == "group_table" {
		if len(block.GroupBy) > 20 {
			return nil, fmt.Errorf("%w: 分组字段最多 20 个", ErrReportLimit)
		}
		seen := make(map[string]struct{}, len(block.GroupBy))
		for _, field := range block.GroupBy {
			if _, exists := output[field]; !exists {
				return nil, validationError(fmt.Sprintf("分组字段 %s 不在内容块结果中", field))
			}
			if _, exists := seen[field]; exists {
				return nil, validationError(fmt.Sprintf("分组字段 %s 重复", field))
			}
			seen[field] = struct{}{}
		}
	}
	for _, sort := range block.Query.Sort {
		if block.Query.Mode == datasetModel.QueryModeAggregate {
			if _, exists := output[sort.Field]; !exists {
				return nil, validationError(fmt.Sprintf("排序字段 %s 不在结果中", sort.Field))
			}
		} else if column, exists := columns[sort.Field]; !exists || !column.Sortable {
			return nil, validationError(fmt.Sprintf("排序字段 %s 不可用", sort.Field))
		}
	}
	if block.Type == "stat" || block.Type == "chart" {
		if len(block.Chart.ValueFields) == 0 {
			return nil, validationError("图表或统计值至少需要一个数值字段")
		}
		for _, field := range block.Chart.ValueFields {
			column, exists := output[field]
			if !exists || !numericColumn(column) {
				return nil, validationError(fmt.Sprintf("图表字段 %s 不在结果中", field))
			}
		}
		if block.Type == "chart" {
			if _, exists := output[block.Chart.CategoryField]; !exists {
				return nil, validationError("图表分类字段不在结果中")
			}
			if block.Chart.SeriesField != "" {
				if _, exists := output[block.Chart.SeriesField]; !exists {
					return nil, validationError("图表系列字段不在结果中")
				}
			}
		}
	}
	if block.Type == "pivot" {
		if block.Query.Mode != datasetModel.QueryModeAggregate {
			return nil, validationError("交叉表必须使用聚合查询")
		}
		if len(block.Pivot.RowFields) == 0 || block.Pivot.ColumnField == "" || block.Pivot.ValueField == "" {
			return nil, validationError("交叉表必须配置行维度、列维度和数值指标")
		}
		dimensions := make(map[string]struct{}, len(block.Query.Dimensions))
		for _, field := range block.Query.Dimensions {
			dimensions[field] = struct{}{}
		}
		used := make(map[string]struct{}, len(block.Pivot.RowFields)+1)
		for _, field := range block.Pivot.RowFields {
			if _, exists := dimensions[field]; !exists || field == block.Pivot.ColumnField {
				return nil, validationError(fmt.Sprintf("交叉表行维度 %s 不可用", field))
			}
			if _, exists := used[field]; exists {
				return nil, validationError(fmt.Sprintf("交叉表行维度 %s 重复", field))
			}
			used[field] = struct{}{}
		}
		if _, exists := dimensions[block.Pivot.ColumnField]; !exists {
			return nil, validationError("交叉表列维度不在查询维度中")
		}
		used[block.Pivot.ColumnField] = struct{}{}
		if len(used) != len(dimensions) {
			return nil, validationError("交叉表查询维度只能包含已配置的行维度和列维度")
		}
		valueColumn, exists := output[block.Pivot.ValueField]
		if !exists || valueColumn.Role != "measure" {
			return nil, validationError("交叉表数值指标不在聚合查询结果中")
		}
	}
	return output, nil
}

func datasetParameterByName(parameters []datasetModel.Parameter, name string) (datasetModel.Parameter, bool) {
	for _, parameter := range parameters {
		if parameter.Name == name {
			return parameter, true
		}
	}
	return datasetModel.Parameter{}, false
}

func definitionPayload(definition reportModel.Definition) ([]byte, string, error) {
	payload, err := json.Marshal(definition)
	if err != nil {
		return nil, "", fmt.Errorf("报表定义序列化失败: %w", err)
	}
	hash := sha256.Sum256(payload)
	return payload, hex.EncodeToString(hash[:]), nil
}

func validateStoredRevisionContracts(ctx context.Context, revision reportModel.Revision) error {
	var definition reportModel.Definition
	if err := json.Unmarshal(revision.DefinitionJSON, &definition); err != nil {
		return validationError("报表版本定义已损坏")
	}
	if err := validateContracts(datascope.WithSystem(ctx), &definition); err != nil {
		return err
	}
	_, hash, err := definitionPayload(definition)
	if err != nil {
		return err
	}
	if hash != revision.ContractHash {
		return validationError("报表版本合约校验不一致")
	}
	return nil
}

func defaultColumnAlign(columnType string) string {
	if columnType == "number" || columnType == "integer" {
		return "right"
	}
	return "left"
}

func numericColumn(column datasetModel.Column) bool {
	return column.Role == "measure" || column.Type == "number" || column.Type == "integer"
}

func emptyValue(value any) bool {
	if value == nil {
		return true
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed) == ""
	case []any:
		return len(typed) == 0
	case []string:
		return len(typed) == 0
	default:
		return false
	}
}
