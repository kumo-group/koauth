package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/pkg/gorm"
	"gorm.io/datatypes"
)

const (
	TaskTypeApprove = "approve"
	TaskTypeCC      = "cc"

	TaskStatusPending     = "pending"
	TaskStatusDone        = "done"
	TaskStatusTransferred = "transferred"
	TaskStatusCanceled    = "canceled"
	TaskStatusExpired     = "expired"

	TaskSourceNormal        = "normal"
	TaskSourceAddSignBefore = "add_sign_before"
	TaskSourceAddSignAfter  = "add_sign_after"
	TaskSourceTransfer      = "transfer"
	TaskSourceDelegate      = "delegate"

	TaskActionRead     = "read"
	TaskActionTransfer = "transfer"
	TaskActionAddSign  = "add_sign"

	NotifyStatePending       = "pending"
	NotifyStateSending       = "sending"
	NotifyStateSent          = "sent"
	NotifyStateRecallPending = "recall_pending"
	NotifyStateRecalling     = "recalling"
	NotifyStateRecalled      = "recalled"
	NotifyStateSkipped       = "skipped"
	NotifyStateFailed        = "failed"
)

// FlowTask is the indexed, per-assignee runtime unit for approvals and CC reads.
type FlowTask struct {
	gorm.KMA_MODEL
	TaskKey           string         `json:"taskKey" gorm:"column:task_key;size:64;not null;uniqueIndex:ux_flow_task_key"`
	WorkUUID          uuid.UUID      `json:"workUUID" gorm:"column:work_uuid;type:char(36);not null;index:idx_flow_task_work_step_round,priority:1"`
	StepID            uint           `json:"stepID" gorm:"column:step_id;not null;index:idx_flow_task_work_step_round,priority:2;index:idx_flow_task_step_assignee,priority:1"`
	NodeID            string         `json:"nodeID" gorm:"column:node_id;size:191;index"`
	Round             uint           `json:"round" gorm:"column:round;not null;index:idx_flow_task_work_step_round,priority:3"`
	TaskType          string         `json:"taskType" gorm:"column:task_type;size:20;not null;index:idx_flow_task_assignee_type_status,priority:2"`
	AssigneeID        uint           `json:"assigneeID" gorm:"column:assignee_id;not null;index:idx_flow_task_assignee_type_status,priority:1;index:idx_flow_task_step_assignee,priority:2"`
	Status            string         `json:"status" gorm:"column:status;size:24;not null;index:idx_flow_task_assignee_type_status,priority:3;index:idx_flow_task_status_due,priority:1"`
	Action            string         `json:"action" gorm:"column:action;size:24"`
	Comment           string         `json:"comment" gorm:"column:comment;type:text"`
	Attr              datatypes.JSON `json:"attr" gorm:"column:attr;type:text" swaggertype:"object"`
	Source            string         `json:"source" gorm:"column:source;size:24;not null"`
	SourceTaskID      uint           `json:"sourceTaskID" gorm:"column:source_task_id;index"`
	OperationKey      string         `json:"operationKey" gorm:"column:operation_key;size:128;not null;index"`
	ClaimedAt         *time.Time     `json:"claimedAt" gorm:"column:claimed_at"`
	FinishedAt        *time.Time     `json:"finishedAt" gorm:"column:finished_at"`
	DueAt             *time.Time     `json:"dueAt" gorm:"column:due_at;index:idx_flow_task_status_due,priority:2"`
	RemindCount       int            `json:"remindCount" gorm:"column:remind_count;not null"`
	TimeoutAttempt    int            `json:"timeoutAttempt" gorm:"column:timeout_attempt;not null"`
	TimeoutLeaseOwner string         `json:"timeoutLeaseOwner" gorm:"column:timeout_lease_owner;size:128"`
	TimeoutLeaseUntil *time.Time     `json:"timeoutLeaseUntil" gorm:"column:timeout_lease_until;index"`
	TimeoutLastError  string         `json:"timeoutLastError" gorm:"column:timeout_last_error;size:1000"`
	NotifyState       string         `json:"notifyState" gorm:"column:notify_state;size:24;not null;index:idx_flow_task_notify_retry,priority:1"`
	NotifyMessageID   uint           `json:"notifyMessageID" gorm:"column:notify_message_id"`
	NotifyAttempt     int            `json:"notifyAttempt" gorm:"column:notify_attempt;not null"`
	NotifyNextRetryAt *time.Time     `json:"notifyNextRetryAt" gorm:"column:notify_next_retry_at;index:idx_flow_task_notify_retry,priority:2"`
	NotifyLeaseOwner  string         `json:"notifyLeaseOwner" gorm:"column:notify_lease_owner;size:128"`
	NotifyLeaseUntil  *time.Time     `json:"notifyLeaseUntil" gorm:"column:notify_lease_until"`
	NotifyLastError   string         `json:"notifyLastError" gorm:"column:notify_last_error;size:1000"`
}

func (FlowTask) TableName() string {
	return "kma_flow_task"
}
