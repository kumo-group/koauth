package model

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/model/common"
)

// FlowCreate 新建流程定义的请求参数。
// uuid 允许留空（由服务端生成），因此这里用字符串接收，避免 uuid.UUID
// 在反序列化空字符串时直接返回 "invalid UUID length: 0"。
type FlowCreate struct {
	Name     string `json:"name" form:"name" binding:"required"`
	Code     string `json:"code" form:"code"`
	Category string `json:"category" form:"category"`
	Desc     string `json:"desc" form:"desc"`
	UUID     string `json:"uuid" form:"uuid"`
}

// Model 转换为流程定义模型；uuid 为空时保持 uuid.Nil，由服务层生成。
func (r FlowCreate) Model() (Flow, error) {
	flow := Flow{
		Name:     r.Name,
		Code:     r.Code,
		Category: r.Category,
		Desc:     r.Desc,
	}
	raw := strings.TrimSpace(r.UUID)
	if raw == "" {
		return flow, nil
	}
	value, err := uuid.Parse(raw)
	if err != nil {
		return Flow{}, errors.New("流程 UUID 格式不正确")
	}
	flow.UUID = value
	return flow, nil
}

type FlowSearch struct {
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	StartUpdatedAt *time.Time `json:"startUpdatedAt" form:"startUpdatedAt"`
	EndUpdatedAt   *time.Time `json:"endUpdatedAt" form:"endUpdatedAt"`

	Name          string `json:"name" form:"name" `
	UUID          string `json:"uuid" form:"uuid" `
	PublishStatus string `json:"publishStatus" form:"publishStatus"`
	Enabled       *bool  `json:"enabled" form:"enabled"`
	AuthorityID   uint   `json:"authorityID" form:"authorityID"`
	common.PageInfo
}
