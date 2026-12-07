package model

import "github.com/google/uuid"

type CheckupIssue struct {
	ID        string    `json:"id"`
	Scope     string    `json:"scope"`
	Level     string    `json:"level"`
	Type      string    `json:"type"`
	FlowUUID  uuid.UUID `json:"flowUUID"`
	FlowName  string    `json:"flowName"`
	NodeID    string    `json:"nodeID,omitempty"`
	WorkUUID  uuid.UUID `json:"workUUID,omitempty"`
	TaskID    uint      `json:"taskID,omitempty"`
	Message   string    `json:"message"`
	Link      string    `json:"link"`
	Retryable bool      `json:"retryable"`
}

type NotificationRetryResult struct {
	Target   string    `json:"target"`
	TaskID   uint      `json:"taskID,omitempty"`
	WorkUUID uuid.UUID `json:"workUUID"`
	State    string    `json:"state"`
}
