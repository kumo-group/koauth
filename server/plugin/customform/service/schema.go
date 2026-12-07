package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxSchemaBytes  = 256 * 1024
	maxOptionsBytes = 64 * 1024
	maxPayloadBytes = 512 * 1024
	maxFields       = 64
	maxDepth        = 8
	maxFieldOptions = 200
)

var (
	fieldKeyPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
	codePattern     = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,63}$`)
	allowedTypes    = map[string]struct{}{
		"row": {}, "col": {},
		"input": {}, "inputNumber": {}, "select": {}, "radio": {}, "checkbox": {},
		"switch": {}, "timePicker": {}, "datePicker": {}, "slider": {}, "rate": {},
		"colorPicker": {}, "cascader": {},
	}
	allowedProps = map[string]map[string]struct{}{
		"row":         stringSet("gutter", "justify", "align", "tag"),
		"col":         stringSet("span", "offset", "push", "pull", "xs", "sm", "md", "lg", "xl", "tag"),
		"input":       stringSet("type", "placeholder", "clearable", "disabled", "readonly", "maxlength", "minlength", "showWordLimit", "rows", "autosize"),
		"inputNumber": stringSet("placeholder", "disabled", "readonly", "min", "max", "step", "precision", "controls", "controlsPosition"),
		"select":      stringSet("placeholder", "clearable", "disabled", "multiple", "filterable", "collapseTags", "multipleLimit"),
		"radio":       stringSet("disabled", "border", "size"),
		"checkbox":    stringSet("disabled", "min", "max", "size"),
		"switch":      stringSet("disabled", "activeText", "inactiveText", "activeValue", "inactiveValue"),
		"timePicker":  stringSet("placeholder", "disabled", "readonly", "clearable", "format", "valueFormat", "isRange", "rangeSeparator", "startPlaceholder", "endPlaceholder"),
		"datePicker":  stringSet("type", "placeholder", "disabled", "readonly", "clearable", "format", "valueFormat", "rangeSeparator", "startPlaceholder", "endPlaceholder"),
		"slider":      stringSet("disabled", "min", "max", "step", "showStops", "range", "vertical", "height"),
		"rate":        stringSet("disabled", "max", "allowHalf", "showScore", "showText", "texts"),
		"colorPicker": stringSet("disabled", "showAlpha", "colorFormat", "predefine"),
		"cascader":    stringSet("placeholder", "clearable", "disabled", "filterable", "separator", "showAllLevels", "collapseTags"),
	}
)

type fieldSpec struct {
	Key      string
	Title    string
	Type     string
	Required bool
	Options  []any
	Min      *float64
	Max      *float64
	MinLen   int
	MaxLen   int
}

func normalizeDefinition(name, code string, schema, options []byte) ([]byte, []byte, error) {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 120 {
		return nil, nil, fmt.Errorf("表单名称不能为空且不能超过120个字符")
	}
	if !codePattern.MatchString(code) {
		return nil, nil, fmt.Errorf("表单编码需以小写字母开头，只能包含小写字母、数字、下划线和短横线，长度为2到64位")
	}
	if len(schema) == 0 {
		schema = []byte("[]")
	}
	if len(options) == 0 {
		options = []byte("{}")
	}
	if len(schema) > maxSchemaBytes {
		return nil, nil, fmt.Errorf("表单结构不能超过%dKB", maxSchemaBytes/1024)
	}
	if len(options) > maxOptionsBytes {
		return nil, nil, fmt.Errorf("表单配置不能超过%dKB", maxOptionsBytes/1024)
	}

	var rules []map[string]any
	if err := decodeJSON(schema, &rules); err != nil {
		return nil, nil, fmt.Errorf("表单结构无效: %w", err)
	}
	if _, err := collectFields(rules); err != nil {
		return nil, nil, err
	}
	var optionObject map[string]any
	if err := decodeJSON(options, &optionObject); err != nil {
		return nil, nil, fmt.Errorf("表单配置无效: %w", err)
	}

	sanitizedRules := make([]map[string]any, 0, len(rules))
	for _, rule := range rules {
		sanitizedRules = append(sanitizedRules, sanitizeRule(rule))
	}
	sanitizedOptions := sanitizeFormOptions(optionObject)
	normalizedSchema, err := json.Marshal(sanitizedRules)
	if err != nil {
		return nil, nil, fmt.Errorf("表单结构无法归一化: %w", err)
	}
	normalizedOptions, err := json.Marshal(sanitizedOptions)
	if err != nil {
		return nil, nil, fmt.Errorf("表单配置无法归一化: %w", err)
	}
	return normalizedSchema, normalizedOptions, nil
}

func decodeJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errorsIsEOF(err) {
		if err == nil {
			return fmt.Errorf("包含多余的JSON内容")
		}
		return err
	}
	return nil
}

func errorsIsEOF(err error) bool {
	return err == io.EOF
}

func stringSet(values ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		result[value] = struct{}{}
	}
	return result
}

func collectFields(rules []map[string]any) ([]fieldSpec, error) {
	fields := make([]fieldSpec, 0)
	seen := make(map[string]struct{})
	for _, rule := range rules {
		if err := walkRule(rule, 1, &fields, seen); err != nil {
			return nil, err
		}
	}
	return fields, nil
}

func walkRule(rule map[string]any, depth int, fields *[]fieldSpec, seen map[string]struct{}) error {
	if depth > maxDepth {
		return fmt.Errorf("表单布局嵌套不能超过%d层", maxDepth)
	}
	typeName, ok := rule["type"].(string)
	if !ok || typeName == "" {
		return fmt.Errorf("组件缺少type")
	}
	if _, ok = allowedTypes[typeName]; !ok {
		return fmt.Errorf("首版不支持组件类型 %q", typeName)
	}
	if len(optionList(rule)) > maxFieldOptions {
		return fmt.Errorf("字段选项不能超过%d个", maxFieldOptions)
	}

	if typeName != "row" && typeName != "col" {
		key, _ := rule["field"].(string)
		if !fieldKeyPattern.MatchString(key) {
			return fmt.Errorf("字段 %q 的field不合法", key)
		}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("字段 %q 重复", key)
		}
		seen[key] = struct{}{}
		if len(*fields) >= maxFields {
			return fmt.Errorf("字段数量不能超过%d个", maxFields)
		}
		*fields = append(*fields, makeFieldSpec(rule, key, typeName))
	}

	children, exists := rule["children"]
	if !exists || children == nil {
		return nil
	}
	childList, ok := children.([]any)
	if !ok {
		return fmt.Errorf("组件children必须是数组")
	}
	for _, child := range childList {
		childRule, ok := child.(map[string]any)
		if !ok {
			return fmt.Errorf("子组件结构无效")
		}
		if err := walkRule(childRule, depth+1, fields, seen); err != nil {
			return err
		}
	}
	return nil
}

func makeFieldSpec(rule map[string]any, key, typeName string) fieldSpec {
	spec := fieldSpec{Key: key, Type: typeName}
	spec.Title, _ = rule["title"].(string)
	spec.Required, _ = rule["$required"].(bool)
	if effect, ok := rule["effect"].(map[string]any); ok {
		if required, ok := effect["required"].(bool); ok {
			spec.Required = required
		}
	}
	spec.Options = optionList(rule)
	if props, ok := rule["props"].(map[string]any); ok {
		spec.Min = numericPointer(props["min"])
		spec.Max = numericPointer(props["max"])
		spec.MinLen = integerValue(props["minlength"])
		if spec.MinLen == 0 {
			spec.MinLen = integerValue(props["minLength"])
		}
		spec.MaxLen = integerValue(props["maxlength"])
		if spec.MaxLen == 0 {
			spec.MaxLen = integerValue(props["maxLength"])
		}
	}
	return spec
}

func optionList(rule map[string]any) []any {
	options, _ := rule["options"].([]any)
	if options == nil {
		if props, ok := rule["props"].(map[string]any); ok {
			options, _ = props["options"].([]any)
		}
	}
	return options
}

func sanitizeRule(rule map[string]any) map[string]any {
	typeName, _ := rule["type"].(string)
	result := map[string]any{"type": typeName}
	for _, key := range []string{"field", "title", "info", "value", "$required"} {
		if value, exists := rule[key]; exists && isJSONValue(value) {
			result[key] = value
		}
	}
	if effect, ok := rule["effect"].(map[string]any); ok {
		if required, ok := effect["required"].(bool); ok {
			result["$required"] = required
		}
	}
	if props, ok := rule["props"].(map[string]any); ok {
		filtered := make(map[string]any)
		for key := range allowedProps[typeName] {
			if value, exists := props[key]; exists && isJSONValue(value) {
				filtered[key] = value
			}
		}
		if len(filtered) > 0 {
			result["props"] = filtered
		}
	}
	if options := optionList(rule); len(options) > 0 {
		filtered := make([]any, 0, len(options))
		for _, option := range options {
			if item, ok := sanitizeOption(option); ok {
				filtered = append(filtered, item)
			}
		}
		result["options"] = filtered
	}
	if children, ok := rule["children"].([]any); ok {
		filtered := make([]any, 0, len(children))
		for _, child := range children {
			if childRule, ok := child.(map[string]any); ok {
				filtered = append(filtered, sanitizeRule(childRule))
			}
		}
		result["children"] = filtered
	}
	return result
}

func sanitizeOption(option any) (any, bool) {
	if isJSONScalar(option) {
		return option, true
	}
	object, ok := option.(map[string]any)
	if !ok {
		return nil, false
	}
	result := make(map[string]any)
	for _, key := range []string{"label", "value", "disabled"} {
		if value, exists := object[key]; exists && isJSONScalar(value) {
			result[key] = value
		}
	}
	if children, ok := object["children"].([]any); ok {
		filtered := make([]any, 0, len(children))
		for _, child := range children {
			if item, valid := sanitizeOption(child); valid {
				filtered = append(filtered, item)
			}
		}
		result["children"] = filtered
	}
	_, hasValue := result["value"]
	_, hasChildren := result["children"]
	return result, hasValue || hasChildren
}

func sanitizeFormOptions(options map[string]any) map[string]any {
	result := make(map[string]any)
	if form, ok := options["form"].(map[string]any); ok {
		filtered := make(map[string]any)
		for _, key := range []string{"labelPosition", "labelWidth", "size", "hideRequiredAsterisk", "showMessage", "inlineMessage"} {
			if value, exists := form[key]; exists && isJSONScalar(value) {
				filtered[key] = value
			}
		}
		result["form"] = filtered
	}
	result["submitBtn"] = false
	result["resetBtn"] = false
	return result
}

func isJSONValue(value any) bool {
	if isJSONScalar(value) {
		return true
	}
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			if !isJSONValue(item) {
				return false
			}
		}
		return true
	case map[string]any:
		for _, item := range typed {
			if !isJSONValue(item) {
				return false
			}
		}
		return true
	}
	return false
}

func isJSONScalar(value any) bool {
	switch value.(type) {
	case nil, bool, string, json.Number, float64:
		return true
	}
	return false
}

func numericPointer(value any) *float64 {
	switch typed := value.(type) {
	case json.Number:
		result, err := typed.Float64()
		if err == nil {
			return &result
		}
	case float64:
		return &typed
	case int:
		result := float64(typed)
		return &result
	}
	return nil
}

func integerValue(value any) int {
	number := numericPointer(value)
	if number == nil || *number < 0 {
		return 0
	}
	return int(*number)
}

func validateSubmission(schema []byte, data map[string]any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("提交内容无法编码: %w", err)
	}
	if len(payload) > maxPayloadBytes {
		return fmt.Errorf("提交内容不能超过%dKB", maxPayloadBytes/1024)
	}

	var rules []map[string]any
	if err = decodeJSON(schema, &rules); err != nil {
		return fmt.Errorf("已发布表单结构无效: %w", err)
	}
	fields, err := collectFields(rules)
	if err != nil {
		return err
	}
	fieldMap := make(map[string]fieldSpec, len(fields))
	for _, field := range fields {
		fieldMap[field.Key] = field
		value, exists := data[field.Key]
		if field.Required && (!exists || emptyValue(value)) {
			return fmt.Errorf("%s不能为空", fieldLabel(field))
		}
		if exists && !emptyValue(value) {
			if err = validateFieldValue(field, value); err != nil {
				return err
			}
		}
	}
	for key := range data {
		if _, exists := fieldMap[key]; !exists {
			return fmt.Errorf("提交内容包含未知字段 %q", key)
		}
	}
	return nil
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
	}
	return false
}

func fieldLabel(field fieldSpec) string {
	if strings.TrimSpace(field.Title) != "" {
		return field.Title
	}
	return field.Key
}

func validateFieldValue(field fieldSpec, value any) error {
	label := fieldLabel(field)
	switch field.Type {
	case "input", "datePicker", "timePicker", "colorPicker":
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s必须是文本", label)
		}
		length := utf8.RuneCountInString(text)
		if field.MinLen > 0 && length < field.MinLen {
			return fmt.Errorf("%s不能少于%d个字符", label, field.MinLen)
		}
		if field.MaxLen > 0 && length > field.MaxLen {
			return fmt.Errorf("%s不能超过%d个字符", label, field.MaxLen)
		}
	case "inputNumber", "slider", "rate":
		number := numericPointer(value)
		if number == nil {
			return fmt.Errorf("%s必须是数字", label)
		}
		if field.Min != nil && *number < *field.Min {
			return fmt.Errorf("%s不能小于%v", label, *field.Min)
		}
		if field.Max != nil && *number > *field.Max {
			return fmt.Errorf("%s不能大于%v", label, *field.Max)
		}
	case "switch":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s必须是布尔值", label)
		}
	case "checkbox", "cascader":
		values, ok := value.([]any)
		if !ok {
			return fmt.Errorf("%s必须是数组", label)
		}
		if field.Type == "checkbox" && len(field.Options) > 0 {
			for _, item := range values {
				if !optionContains(field.Options, item) {
					return fmt.Errorf("%s包含无效选项", label)
				}
			}
		}
	case "select", "radio":
		if len(field.Options) > 0 && !optionContains(field.Options, value) {
			return fmt.Errorf("%s包含无效选项", label)
		}
	}
	return nil
}

func optionContains(options []any, value any) bool {
	target := comparableJSON(value)
	for _, option := range options {
		candidate := option
		if object, ok := option.(map[string]any); ok {
			candidate = object["value"]
		}
		if comparableJSON(candidate) == target {
			return true
		}
	}
	return false
}

func comparableJSON(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}
