package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	customFormService "github.com/kumo-group/koauth/plugin/customform/service"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/datatypes"
)

const customFormSource = "customform"
const inlineFormSource = "inline"

type formReference struct {
	Source    string `json:"source"`
	FormID    uint   `json:"formID"`
	VersionID uint   `json:"versionID"`
	Version   uint   `json:"version"`
}

type inlineFormSchema struct {
	Fields []inlineFormField `json:"fields"`
}

type inlineFormField struct {
	Key         string `json:"key"`
	Field       string `json:"field"`
	Label       string `json:"label"`
	Title       string `json:"title"`
	Required    bool   `json:"required"`
	RequiredAlt bool   `json:"$required"`
}

func parseFormReference(raw datatypes.JSON) (*formReference, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("{}")) {
		return nil, nil
	}
	var ref formReference
	if err := json.Unmarshal(trimmed, &ref); err != nil {
		return nil, fmt.Errorf("formRef必须是JSON对象: %w", err)
	}
	ref.Source = strings.ToLower(strings.TrimSpace(ref.Source))
	if ref.Source != customFormSource {
		return nil, fmt.Errorf("不支持的表单来源[%s]", ref.Source)
	}
	if ref.FormID == 0 || ref.VersionID == 0 {
		return nil, fmt.Errorf("formRef缺少formID或versionID")
	}
	return &ref, nil
}

func (flowService *FlowService) validateFormReferences(ctx context.Context, graph model.Graph) error {
	for _, node := range graph.Nodes {
		ref, err := parseFormReference(node.Data.FormRef)
		if err != nil {
			return fmt.Errorf("节点[%s]表单引用不合法: %w", node.ID, err)
		}
		if ref == nil {
			fields, schemaErr := parseInlineFormSchema(node.Data.FormSchema)
			if schemaErr != nil {
				return fmt.Errorf("节点[%s]内联表单不合法: %w", node.ID, schemaErr)
			}
			if len(fields) > 0 && node.Shape != model.EVENT_NODE {
				return fmt.Errorf("节点[%s]不是业务办理节点，不能绑定内联表单", node.ID)
			}
			continue
		}
		if node.Shape != model.EVENT_NODE {
			return fmt.Errorf("节点[%s]不是业务办理节点，不能绑定自定义表单", node.ID)
		}
		version, validateErr := customFormService.Service.Form.ValidateFlowVersion(ctx, ref.FormID, ref.VersionID)
		if validateErr != nil {
			return fmt.Errorf("节点[%s]引用的自定义表单不可用: %w", node.ID, validateErr)
		}
		if ref.Version != 0 && ref.Version != version.Version {
			return fmt.Errorf("节点[%s]表单版本号与versionID不匹配", node.ID)
		}
	}
	return nil
}

func (flowService *FlowService) validateStepFormSubmission(ctx context.Context, step model.TransitionExampleStep, payload datatypes.JSON) error {
	return validateRuntimeFormSubmission(ctx, step.FormSchema, step.FormRef, payload)
}

func validateNodeFormSubmission(ctx context.Context, node model.Node, payload datatypes.JSON) error {
	return validateRuntimeFormSubmission(ctx, node.Data.FormSchema, node.Data.FormRef, payload)
}

func validateRuntimeFormSubmission(ctx context.Context, schema, rawRef, payload datatypes.JSON) error {
	ref, err := parseFormReference(rawRef)
	if err != nil {
		return err
	}
	if ref != nil {
		return customFormService.Service.Form.ValidateFlowSubmission(
			datascope.WithSystem(ctx), ref.FormID, ref.VersionID, payload,
		)
	}
	return validateInlineFormSubmission(schema, payload)
}

func parseInlineFormSchema(raw datatypes.JSON) ([]inlineFormField, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("{}")) {
		return nil, nil
	}
	var fields []inlineFormField
	if bytes.HasPrefix(trimmed, []byte("[")) {
		if err := json.Unmarshal(trimmed, &fields); err != nil {
			return nil, fmt.Errorf("Schema必须是字段数组或包含fields数组的对象: %w", err)
		}
	} else {
		var schema inlineFormSchema
		if err := json.Unmarshal(trimmed, &schema); err != nil {
			return nil, fmt.Errorf("Schema必须是字段数组或包含fields数组的对象: %w", err)
		}
		var rawObject map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &rawObject); err != nil {
			return nil, fmt.Errorf("Schema必须是JSON对象: %w", err)
		}
		if rawFields, exists := rawObject["fields"]; exists && !bytes.HasPrefix(bytes.TrimSpace(rawFields), []byte("[")) {
			return nil, errors.New("fields必须是数组")
		}
		fields = schema.Fields
	}
	for index := range fields {
		fields[index].Key = strings.TrimSpace(fields[index].Key)
		if fields[index].Key == "" {
			fields[index].Key = strings.TrimSpace(fields[index].Field)
		}
		if fields[index].Key == "" {
			return nil, fmt.Errorf("第%d个字段缺少key", index+1)
		}
	}
	return fields, nil
}

func validateInlineFormSubmission(schema, payload datatypes.JSON) error {
	fields, err := parseInlineFormSchema(schema)
	if err != nil {
		return err
	}
	if len(fields) == 0 {
		return nil
	}
	values := make(map[string]any)
	trimmed := bytes.TrimSpace(payload)
	if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		if err := json.Unmarshal(trimmed, &values); err != nil {
			return fmt.Errorf("表单数据必须是JSON对象: %w", err)
		}
	}
	for _, field := range fields {
		if !field.Required && !field.RequiredAlt {
			continue
		}
		value, exists := values[field.Key]
		if !exists || isEmptyFormValue(value) {
			label := strings.TrimSpace(field.Label)
			if label == "" {
				label = strings.TrimSpace(field.Title)
			}
			if label == "" {
				label = field.Key
			}
			return fmt.Errorf("%s不能为空", label)
		}
	}
	return nil
}

func isEmptyFormValue(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(typed) == ""
	case []any:
		return len(typed) == 0
	case map[string]any:
		return len(typed) == 0
	default:
		return false
	}
}

func resolveNodeRuntimeForm(ctx context.Context, data model.NodeData) (model.RuntimeForm, error) {
	return resolveRuntimeForm(ctx, data.FormSchema, data.FormRef)
}

func resolveStepRuntimeForm(ctx context.Context, step model.TransitionExampleStep) (model.RuntimeForm, error) {
	return resolveRuntimeForm(ctx, step.FormSchema, step.FormRef)
}

func resolveRuntimeForm(ctx context.Context, schema, rawRef datatypes.JSON) (model.RuntimeForm, error) {
	ref, err := parseFormReference(rawRef)
	if err != nil {
		return model.RuntimeForm{}, err
	}
	if ref == nil {
		return model.RuntimeForm{
			Source:  inlineFormSource,
			Schema:  normalizeJSON(schema, "{}"),
			Options: datatypes.JSON(`{}`),
		}, nil
	}
	runtime, err := customFormService.Service.Form.GetRuntimeForm(
		datascope.WithSystem(ctx), ref.FormID, ref.VersionID,
	)
	if err != nil {
		return model.RuntimeForm{}, err
	}
	return model.RuntimeForm{
		Source: customFormSource, FormID: ref.FormID, VersionID: runtime.Version.ID,
		Version: runtime.Version.Version, Name: runtime.Name, Description: runtime.Description,
		Schema:  normalizeJSON(runtime.Version.Schema, "[]"),
		Options: normalizeJSON(runtime.Version.Options, "{}"),
	}, nil
}

// startFormNode 返回发起页“申请信息”对应的表单节点：开始节点的唯一后继人工节点。
//
// 发起时展示该节点表单，把发起人填写的内容作为初始 attr 传给引擎；人工节点被激活时
// attr 会写入该步骤，办理人处理时可在同一份数据上继续补充。办理人模式为 initiator 时，
// 该节点由发起人自动提交（见 directInitiatorSubmissionNode）；其他模式仍保留为待办任务。
func startFormNode(graph *runtimeGraph) (model.Node, bool) {
	if graph == nil {
		return model.Node{}, false
	}
	edges := graph.Outgoing[graph.StartNodeID]
	if len(edges) != 1 {
		return model.Node{}, false
	}
	node, exists := graph.Nodes[edges[0].TargetID]
	if !exists || node.Shape != model.EVENT_NODE {
		return model.Node{}, false
	}
	return node, true
}

func resolveStartFormNode(graph model.Graph) (model.Node, bool, error) {
	runtimeGraph, err := (&FlowService{}).buildRuntimeGraph(graph)
	if err != nil {
		return model.Node{}, false, err
	}
	node, exists := startFormNode(runtimeGraph)
	return node, exists, nil
}
