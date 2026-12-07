package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/pkg/gorm"
	"gorm.io/datatypes"
)

const (
	WorkStatusRunning   = "running"
	WorkStatusCompleted = "completed"
	WorkStatusRejected  = "rejected"
	WorkStatusCanceled  = "canceled"
	WorkStatusWithdrawn = "withdrawn"
)

const (
	StepStatusActive     = "active"
	StepStatusDone       = "done"
	StepStatusRejected   = "rejected"
	StepStatusRolledBack = "rolled_back"
	StepStatusSkipped    = "skipped"
)

const (
	StepActionStart    = "start"
	StepActionSubmit   = "submit"
	StepActionApprove  = "approve"
	StepActionReject   = "reject"
	StepActionRollback = "rollback"
	StepActionSystem   = "system"
	StepActionWithdraw = "withdraw"
	StepActionCancel   = "cancel"
)

type TransitionExample struct {
	gorm.KMA_MODEL
	Version                  uint           `json:"version" form:"version" gorm:"column:version;not null"`
	CreatedBy                uint           `json:"-" gorm:"column:created_by;comment:创建者"`
	UpdatedBy                uint           `json:"-" gorm:"column:updated_by;comment:更新者"`
	DeletedBy                uint           `json:"-" gorm:"column:deleted_by;comment:删除者"`
	DeptId                   uint           `json:"deptId" form:"deptId" gorm:"column:dept_id;comment:归属部门(数据权限)"`
	FlowUUID                 uuid.UUID      `json:"flowUUID" form:"flowUUID" gorm:"column:flow_uuid;comment:流程uuid;"` //流程uuid
	FlowVersionID            uint           `json:"flowVersionID" form:"flowVersionID" gorm:"column:flow_version_id;index"`
	WorkUUID                 uuid.UUID      `json:"workUUID" form:"workUUID" gorm:"column:work_uuid;comment:工作uuid;"` //工作uuid
	WorkType                 string         `json:"workType" form:"workType" gorm:"column:work_type;comment:工作类型;"`   //工作类型
	Title                    string         `json:"title" form:"title" gorm:"column:title;size:255;index"`
	SerialNo                 string         `json:"serialNo" form:"serialNo" gorm:"column:serial_no;size:100;uniqueIndex"`
	BizType                  string         `json:"bizType" form:"bizType" gorm:"column:biz_type;size:100;index:idx_flow_work_biz,priority:1"`
	BizID                    string         `json:"bizID" form:"bizID" gorm:"column:biz_id;size:191;index:idx_flow_work_biz,priority:2"`
	BizActiveKey             *string        `json:"-" form:"-" gorm:"column:biz_active_key;size:64;uniqueIndex:ux_flow_work_active_biz"`
	Urgency                  string         `json:"urgency" form:"urgency" gorm:"column:urgency;size:20;index"`
	DueAt                    *time.Time     `json:"dueAt" form:"dueAt" gorm:"column:due_at;index"`
	FinishedAt               *time.Time     `json:"finishedAt" form:"finishedAt" gorm:"column:finished_at"`
	Operator                 uint           `json:"operator" form:"operator" gorm:"column:operator;comment:最后操作人;"`                                               //最后操作人
	Starter                  uint           `json:"starter" form:"starter" gorm:"column:starter;comment:发起人;uniqueIndex:ux_flow_work_start_operation,priority:1"` //发起人
	StartOperationKey        string         `json:"startOperationKey" form:"startOperationKey" gorm:"column:start_operation_key;size:128;uniqueIndex:ux_flow_work_start_operation,priority:2"`
	Status                   string         `json:"status" form:"status" gorm:"column:status;comment:实例状态;default:running"` //实例状态
	Round                    int            `json:"round" form:"round" gorm:"column:round;comment:当前轮次;default:1"`          //当前轮次
	NodeOperators            datatypes.JSON `json:"nodeOperators" form:"nodeOperators" gorm:"column:node_operators;comment:节点办理人配置;type:text;" swaggertype:"object"`
	CurrentNodeIDs           datatypes.JSON `json:"currentNodeIDs" form:"currentNodeIDs" gorm:"column:current_node_ids;comment:当前活动节点;type:text;" swaggertype:"array,string"`
	Attr                     datatypes.JSON `json:"attr" form:"attr" gorm:"column:attr;comment:流程属性;type:text;" swaggertype:"object"` //属性
	OutcomeNotifyState       string         `json:"outcomeNotifyState" form:"-" gorm:"column:outcome_notify_state;size:24;index:idx_flow_work_outcome_notify_retry,priority:1"`
	OutcomeNotifyMessageID   uint           `json:"outcomeNotifyMessageID" form:"-" gorm:"column:outcome_notify_message_id"`
	OutcomeNotifyAttempt     int            `json:"outcomeNotifyAttempt" form:"-" gorm:"column:outcome_notify_attempt"`
	OutcomeNotifyNextRetryAt *time.Time     `json:"outcomeNotifyNextRetryAt" form:"-" gorm:"column:outcome_notify_next_retry_at;index:idx_flow_work_outcome_notify_retry,priority:2"`
	OutcomeNotifyLeaseOwner  string         `json:"outcomeNotifyLeaseOwner" form:"-" gorm:"column:outcome_notify_lease_owner;size:128"`
	OutcomeNotifyLeaseUntil  *time.Time     `json:"outcomeNotifyLeaseUntil" form:"-" gorm:"column:outcome_notify_lease_until"`
	OutcomeNotifyLastError   string         `json:"outcomeNotifyLastError" form:"-" gorm:"column:outcome_notify_last_error;size:1000"`
}

// 流转示例 结构体  TransitionExample
type TransitionExampleStep struct {
	gorm.KMA_MODEL
	FlowUUID           uuid.UUID      `json:"flowUUID" form:"flowUUID" gorm:"column:flow_uuid;comment:流程uuid;"`        //流程uuid
	WorkUUID           uuid.UUID      `json:"workUUID" form:"workUUID" gorm:"column:work_uuid;comment:工作uuid;"`        //工作uuid
	WorkType           string         `json:"workType" form:"workType" gorm:"column:work_type;comment:工作类型;"`          //工作类型
	NodeID             string         `json:"nodeID" form:"nodeID" gorm:"column:node_id;comment:节点ID;"`                //节点ID
	NodeTitle          string         `json:"nodeTitle" form:"nodeTitle" gorm:"column:node_title;comment:节点标题;"`       //节点标题
	NodeShape          string         `json:"nodeShape" form:"nodeShape" gorm:"column:node_shape;comment:节点类型;"`       //节点类型
	FromStepID         uint           `json:"fromStepID" form:"fromStepID" gorm:"column:from_step_id;comment:来源步骤ID;"` //来源步骤ID
	Round              int            `json:"round" form:"round" gorm:"column:round;comment:轮次;default:1"`             //轮次
	SignMode           string         `json:"signMode" form:"signMode" gorm:"column:sign_mode;size:20"`
	RequiredCount      int            `json:"requiredCount" form:"requiredCount" gorm:"column:required_count"`
	ApprovedCount      int            `json:"approvedCount" form:"approvedCount" gorm:"column:approved_count"`
	RejectedCount      int            `json:"rejectedCount" form:"rejectedCount" gorm:"column:rejected_count"`
	RejectMode         string         `json:"rejectMode" form:"rejectMode" gorm:"column:reject_mode;size:20"`
	RejectPolicy       string         `json:"rejectPolicy" form:"rejectPolicy" gorm:"column:reject_policy;size:20"`
	RejectTargetNodeID string         `json:"rejectTargetNodeId" form:"rejectTargetNodeId" gorm:"column:reject_target_node_id;size:191"`
	AllowAddSign       bool           `json:"allowAddSign" form:"allowAddSign" gorm:"column:allow_add_sign;not null"`
	AllowTransfer      bool           `json:"allowTransfer" form:"allowTransfer" gorm:"column:allow_transfer;not null"`
	CCCanComment       bool           `json:"ccCanComment" form:"ccCanComment" gorm:"column:cc_can_comment;not null"`
	SnapshotAttr       datatypes.JSON `json:"snapshotAttr" form:"snapshotAttr" gorm:"column:snapshot_attr;type:text" swaggertype:"object"`
	ParentStepID       uint           `json:"parentStepID" form:"parentStepID" gorm:"column:parent_step_id;index"`
	DueAt              *time.Time     `json:"dueAt" form:"dueAt" gorm:"column:due_at;index"`
	RemindCount        int            `json:"remindCount" form:"remindCount" gorm:"column:remind_count"`
	LastRemindAt       *time.Time     `json:"lastRemindAt" form:"lastRemindAt" gorm:"column:last_remind_at"`
	LastRemindBy       uint           `json:"lastRemindBy" form:"lastRemindBy" gorm:"column:last_remind_by"`
	LastRemindComment  string         `json:"lastRemindComment" form:"lastRemindComment" gorm:"column:last_remind_comment;size:1000"`
	Operator           uint           `json:"operator" form:"operator" gorm:"column:operator;comment:操作人;"` //操作人
	Assignee           datatypes.JSON `json:"assignee" form:"assignee" gorm:"column:assignee;comment:办理人ID列表;type:text;" swaggertype:"array,number"`
	AllowRollback      bool           `json:"allowRollback" form:"allowRollback" gorm:"column:allow_rollback;comment:是否允许回退;type:bool;default:true"`
	FormSchema         datatypes.JSON `json:"formSchema" form:"formSchema" gorm:"column:form_schema;comment:节点表单定义;type:text;" swaggertype:"object"`
	FormRef            datatypes.JSON `json:"formRef" form:"formRef" gorm:"column:form_ref;comment:自定义表单发布版本引用;type:text;" swaggertype:"object"`
	Attr               datatypes.JSON `json:"attr" form:"attr" gorm:"column:attr;comment:表单数据;type:text;" swaggertype:"object"`       //属性
	Logic              string         `json:"logic" form:"logic" gorm:"column:logic;comment:逻辑;"`                                     //逻辑
	Action             string         `json:"action" form:"action" gorm:"column:action;comment:动作;"`                                  //动作
	Comment            string         `json:"comment" form:"comment" gorm:"column:comment;comment:备注;"`                               //备注
	Status             string         `json:"status" form:"status" gorm:"column:status;comment:状态:active,done,rejected,rolled_back;"` //状态
}

type NextFlow struct {
	PID    uint       `gorm:"primarykey" json:"PID"`                                     // 主键ID
	NodeID string     `json:"source" form:"source" gorm:"column:source;comment:目标节点;"`   // 目标节点
	Node   Node       `json:"node" form:"node" gorm:"column->;"`                         // 节点
	EdgeID string     `json:"edgeID" form:"edgeID" gorm:"column:edge_id;comment:过程边ID;"` // 边ID
	Edge   Edge       `json:"edge" form:"edge" gorm:"column->;"`                         // 边
	Next   []NextFlow `json:"next" form:"next" gorm:"column:next;comment:下一步;"`          // 下一步节点
}

// TableName 流转示例 TransitionExample自定义表名 kma_flow_transition_example
func (TransitionExample) TableName() string {
	return "kma_flow_transition_example"
}

// TableName 流转示例 TransitionExample自定义表名 kma_flow_transition_example
func (TransitionExampleStep) TableName() string {
	return "kma_flow_transition_example_step"
}
