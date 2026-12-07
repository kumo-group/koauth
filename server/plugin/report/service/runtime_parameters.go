package service

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/kumo-group/koauth/plugin/report/model"
)

func validateRuntimeParameters(definition model.Definition, values map[string]any) error {
	configured := make(map[string]model.ParameterConfig, len(definition.Parameters))
	for _, parameter := range definition.Parameters {
		configured[parameter.Name] = parameter
	}
	for name := range values {
		if _, exists := configured[name]; !exists {
			return validationError(fmt.Sprintf("报表参数 %s 不存在", name))
		}
	}
	for _, parameter := range definition.Parameters {
		value, supplied := values[parameter.Name]
		if !supplied || emptyValue(value) {
			value = parameter.DefaultValue
		}
		if emptyValue(value) {
			if parameter.Required {
				return validationError(fmt.Sprintf("缺少必填报表参数 %s", parameter.Label))
			}
			continue
		}
		if err := validateRuntimeParameterType(parameter.Type, value); err != nil {
			return validationError(fmt.Sprintf("报表参数 %s %s", parameter.Label, err.Error()))
		}
	}
	return nil
}

func validateRuntimeParameterType(parameterType string, value any) error {
	switch parameterType {
	case "string", "date", "datetime", "select":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("必须是文本")
		}
	case "integer":
		number, ok := runtimeNumber(value)
		if !ok || math.Trunc(number) != number {
			return fmt.Errorf("必须是整数")
		}
	case "number":
		if _, ok := runtimeNumber(value); !ok {
			return fmt.Errorf("必须是数字")
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			if text, textOK := value.(string); !textOK {
				return fmt.Errorf("必须是布尔值")
			} else if _, err := strconv.ParseBool(text); err != nil {
				return fmt.Errorf("必须是布尔值")
			}
		}
	case "date_range", "multi_select":
		current := reflect.ValueOf(value)
		if !current.IsValid() || (current.Kind() != reflect.Array && current.Kind() != reflect.Slice) || current.Len() == 0 {
			return fmt.Errorf("必须是非空数组")
		}
	default:
		return fmt.Errorf("类型不受支持")
	}
	return nil
}

func runtimeNumber(value any) (float64, bool) {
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
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}
