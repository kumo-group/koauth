package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/model/common"
	"gorm.io/datatypes"
)

type StartWork struct {
	FlowUUID      uuid.UUID      `json:"flowUUID" form:"flowUUID" binding:"required"`
	VersionID     uint           `json:"versionID" form:"versionID"`
	Title         string         `json:"title" form:"title" binding:"required"`
	WorkType      string         `json:"workType" form:"workType"`
	Urgency       string         `json:"urgency" form:"urgency"`
	BizType       string         `json:"bizType" form:"bizType"`
	BizID         string         `json:"bizID" form:"bizID"`
	OperationKey  string         `json:"operationKey" form:"operationKey" binding:"required"`
	Attr          datatypes.JSON `json:"attr" form:"attr" swaggertype:"object"`
	NodeOperators datatypes.JSON `json:"nodeOperators" form:"nodeOperators" swaggertype:"object"`
}

type WorkSearch struct {
	common.PageInfo
	FlowUUID      uuid.UUID  `json:"flowUUID" form:"-"`
	Keyword       string     `json:"keyword" form:"keyword"`
	StarterID     uint       `json:"starterID" form:"starterID"`
	DeptID        uint       `json:"deptID" form:"deptID"`
	Status        string     `json:"status" form:"status"`
	Urgency       string     `json:"urgency" form:"urgency"`
	CurrentNodeID string     `json:"currentNodeID" form:"currentNodeID"`
	OnlyOverdue   bool       `json:"onlyOverdue" form:"onlyOverdue"`
	StartAt       *time.Time `json:"startAt" form:"startAt"`
	EndAt         *time.Time `json:"endAt" form:"endAt"`
	View          string     `json:"view" form:"view"`
}

type WorkAction struct {
	WorkUUID uuid.UUID `json:"workUUID" form:"workUUID" binding:"required"`
	Comment  string    `json:"comment" form:"comment"`
}
