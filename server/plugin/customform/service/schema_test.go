package service

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeDefinitionSanitizesExecutableAndUnknownProperties(t *testing.T) {
	schema := []byte(`[
		{
			"type":"input",
			"field":"subject",
			"title":"主题",
			"$required":true,
			"on":{"change":"dangerous"},
			"props":{"placeholder":"请输入","maxlength":20,"remoteMethod":"dangerous"},
			"unknown":"discard"
		}
	]`)
	options := []byte(`{"form":{"labelPosition":"top","unknown":"discard"},"onSubmit":"dangerous"}`)

	normalizedSchema, normalizedOptions, err := normalizeDefinition("测试表单", "test_form", schema, options)
	if err != nil {
		t.Fatalf("normalizeDefinition() error = %v", err)
	}
	for _, forbidden := range []string{"dangerous", "remoteMethod", "unknown", "onSubmit"} {
		if strings.Contains(string(normalizedSchema), forbidden) || strings.Contains(string(normalizedOptions), forbidden) {
			t.Fatalf("normalized schema/options still contain %q", forbidden)
		}
	}
	if !strings.Contains(string(normalizedSchema), `"placeholder":"请输入"`) {
		t.Fatalf("allowed property was removed: %s", normalizedSchema)
	}
	if !strings.Contains(string(normalizedOptions), `"submitBtn":false`) {
		t.Fatalf("runtime buttons were not normalized: %s", normalizedOptions)
	}
}

func TestValidateSubmissionChecksRequiredTypesOptionsAndUnknownFields(t *testing.T) {
	schema := []byte(`[
		{"type":"input","field":"subject","title":"主题","$required":true,"props":{"maxlength":5}},
		{"type":"select","field":"priority","title":"优先级","options":[{"label":"高","value":"high"},{"label":"低","value":"low"}]},
		{"type":"switch","field":"confirmed","title":"确认"}
	]`)

	tests := []struct {
		name string
		data map[string]any
		want string
	}{
		{name: "valid", data: map[string]any{"subject": "巡检", "priority": "high", "confirmed": true}},
		{name: "required", data: map[string]any{"subject": ""}, want: "主题不能为空"},
		{name: "length", data: map[string]any{"subject": "超过五个字符的主题"}, want: "不能超过5个字符"},
		{name: "option", data: map[string]any{"subject": "巡检", "priority": "urgent"}, want: "无效选项"},
		{name: "type", data: map[string]any{"subject": "巡检", "confirmed": "yes"}, want: "必须是布尔值"},
		{name: "unknown", data: map[string]any{"subject": "巡检", "extra": 1}, want: "未知字段"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload, err := json.Marshal(test.data)
			if err != nil {
				t.Fatal(err)
			}
			var decoded map[string]any
			if err = json.Unmarshal(payload, &decoded); err != nil {
				t.Fatal(err)
			}
			err = validateSubmission(schema, decoded)
			if test.want == "" && err != nil {
				t.Fatalf("validateSubmission() error = %v", err)
			}
			if test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Fatalf("validateSubmission() error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestNormalizeDefinitionRejectsUnsupportedComponentsAndDuplicateFields(t *testing.T) {
	tests := []struct {
		name   string
		schema string
		want   string
	}{
		{name: "unsupported", schema: `[{"type":"upload","field":"file"}]`, want: "不支持组件类型"},
		{name: "duplicate", schema: `[{"type":"input","field":"name"},{"type":"input","field":"name"}]`, want: "重复"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := normalizeDefinition("测试", "test_form", []byte(test.schema), []byte(`{}`))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("normalizeDefinition() error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestCSVCellPreventsSpreadsheetFormulaInjection(t *testing.T) {
	for _, value := range []string{"=SUM(1,1)", "+cmd", "-1+2", "@import", "  =hidden"} {
		if got := csvCell(value); !strings.HasPrefix(got, "'") {
			t.Fatalf("csvCell(%q) = %q, want apostrophe prefix", value, got)
		}
	}
	if got := csvCell("normal"); got != "normal" {
		t.Fatalf("csvCell(normal) = %q", got)
	}
}
