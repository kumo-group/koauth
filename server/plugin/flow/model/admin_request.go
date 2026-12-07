package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/model/common"
)

type CheckupSearch struct {
	common.PageInfo
	FlowUUID uuid.UUID `json:"flowUUID" form:"-"`
	Level    string    `json:"level" form:"level"`
	Type     string    `json:"type" form:"type"`
}

type RetryNotification struct {
	TaskID   uint      `json:"taskID" form:"taskID"`
	WorkUUID uuid.UUID `json:"workUUID" form:"workUUID"`
}

type FlowUUID struct {
	FlowUUID uuid.UUID `json:"flowUUID" form:"flowUUID" binding:"required"`
}

type WorkUUID struct {
	WorkUUID uuid.UUID `json:"workUUID" form:"workUUID" binding:"required"`
}

type PublishVersion struct {
	FlowUUID uuid.UUID `json:"flowUUID" form:"flowUUID" binding:"required"`
}

type VersionAction struct {
	FlowUUID  uuid.UUID `json:"flowUUID" form:"flowUUID" binding:"required"`
	VersionID uint      `json:"versionID" form:"versionID" binding:"required"`
}

type VersionStatus struct {
	FlowUUID  uuid.UUID `json:"flowUUID" form:"flowUUID" binding:"required"`
	VersionID uint      `json:"versionID" form:"versionID" binding:"required"`
	Enabled   bool      `json:"enabled" form:"enabled"`
}

type GrantUpdate struct {
	FlowUUID uuid.UUID   `json:"flowUUID" form:"flowUUID" binding:"required"`
	Grants   []FlowGrant `json:"grants" form:"grants"`
}

type DelegationID struct {
	ID uint `json:"ID" form:"ID" binding:"required"`
}

type DelegationCreate struct {
	DelegateUserID uint       `json:"delegateUserID" form:"delegateUserID" binding:"required"`
	FlowUUID       *uuid.UUID `json:"flowUUID" form:"flowUUID"`
	StartAt        time.Time  `json:"startAt" form:"startAt" binding:"required"`
	EndAt          time.Time  `json:"endAt" form:"endAt" binding:"required"`
	Enabled        bool       `json:"enabled" form:"enabled"`
}

func (r DelegationCreate) Model() FlowDelegation {
	return FlowDelegation{
		DelegateUserID: r.DelegateUserID,
		FlowUUID:       r.FlowUUID,
		StartAt:        r.StartAt,
		EndAt:          r.EndAt,
		Enabled:        r.Enabled,
	}
}

type DelegationUpdate struct {
	ID             uint       `json:"ID" form:"ID" binding:"required"`
	DelegateUserID uint       `json:"delegateUserID" form:"delegateUserID" binding:"required"`
	FlowUUID       *uuid.UUID `json:"flowUUID" form:"flowUUID"`
	StartAt        time.Time  `json:"startAt" form:"startAt" binding:"required"`
	EndAt          time.Time  `json:"endAt" form:"endAt" binding:"required"`
	Enabled        bool       `json:"enabled" form:"enabled"`
}

func (r DelegationUpdate) Model() FlowDelegation {
	value := DelegationCreate{
		DelegateUserID: r.DelegateUserID,
		FlowUUID:       r.FlowUUID,
		StartAt:        r.StartAt,
		EndAt:          r.EndAt,
		Enabled:        r.Enabled,
	}.Model()
	value.ID = r.ID
	return value
}
