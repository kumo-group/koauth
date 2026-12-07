package model

import (
	"time"

	"github.com/kumo-group/koauth/model/common"
	"gorm.io/datatypes"
)

type TaskSearch struct {
	common.PageInfo
	FlowUUID    string     `json:"flowUUID" form:"flowUUID"`
	Keyword     string     `json:"keyword" form:"keyword"`
	StarterID   uint       `json:"starterID" form:"starterID"`
	Urgency     string     `json:"urgency" form:"urgency"`
	Status      string     `json:"status" form:"status"`
	OnlyOverdue bool       `json:"onlyOverdue" form:"onlyOverdue"`
	StartAt     *time.Time `json:"startAt" form:"startAt"`
	EndAt       *time.Time `json:"endAt" form:"endAt"`
}

type CompleteTask struct {
	TaskID  uint           `json:"taskID" form:"taskID" binding:"required"`
	Action  string         `json:"action" form:"action" binding:"required"`
	Comment string         `json:"comment" form:"comment"`
	Logic   string         `json:"logic" form:"logic"`
	Attr    datatypes.JSON `json:"attr" form:"attr" swaggertype:"object"`
}

type ClaimTask struct {
	TaskID uint `json:"taskID" form:"taskID" binding:"required"`
}

type TransferTask struct {
	TaskID       uint   `json:"taskID" form:"taskID" binding:"required"`
	AssigneeID   uint   `json:"assigneeID" form:"assigneeID" binding:"required"`
	OperationKey string `json:"operationKey" form:"operationKey" binding:"required"`
	Comment      string `json:"comment" form:"comment"`
}

type AddSignTask struct {
	TaskID       uint   `json:"taskID" form:"taskID" binding:"required"`
	AssigneeIDs  []uint `json:"assigneeIDs" form:"assigneeIDs" binding:"required"`
	Position     string `json:"position" form:"position" binding:"required"`
	OperationKey string `json:"operationKey" form:"operationKey" binding:"required"`
	Comment      string `json:"comment" form:"comment"`
}

type TaskID struct {
	TaskID uint `json:"taskID" form:"taskID" binding:"required"`
}

type CommentCC struct {
	TaskID  uint   `json:"taskID" form:"taskID" binding:"required"`
	Comment string `json:"comment" form:"comment" binding:"required"`
}
