package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/pkg/gorm"
	"gorm.io/datatypes"
)

const (
	VersionStatusDraft     = "draft"
	VersionStatusPublished = "published"
	VersionStatusDisabled  = "disabled"
)

type FlowVersion struct {
	gorm.KMA_MODEL
	FlowUUID      uuid.UUID      `json:"flowUUID" gorm:"column:flow_uuid;type:char(36);not null;uniqueIndex:ux_flow_version_number,priority:1;index"`
	VersionNumber uint           `json:"versionNumber" gorm:"column:version_number;not null;uniqueIndex:ux_flow_version_number,priority:2"`
	Status        string         `json:"status" gorm:"column:status;size:20;not null;index"`
	GraphSnapshot datatypes.JSON `json:"graphSnapshot" gorm:"column:graph_snapshot;type:text;not null" swaggertype:"object"`
	Checksum      string         `json:"checksum" gorm:"column:checksum;size:64;not null"`
	PublishedAt   *time.Time     `json:"publishedAt" gorm:"column:published_at"`
	PublishedBy   uint           `json:"publishedBy" gorm:"column:published_by"`
}

func (FlowVersion) TableName() string {
	return "kma_flow_version"
}

type FlowGrant struct {
	gorm.KMA_MODEL
	FlowUUID    uuid.UUID `json:"flowUUID" gorm:"column:flow_uuid;type:char(36);not null;uniqueIndex:ux_flow_grant_authority,priority:1"`
	AuthorityID uint      `json:"authorityID" gorm:"column:authority_id;not null;uniqueIndex:ux_flow_grant_authority,priority:2;index"`
	CanStart    bool      `json:"canStart" gorm:"column:can_start;not null"`
	CanView     bool      `json:"canView" gorm:"column:can_view;not null"`
	CanEdit     bool      `json:"canEdit" gorm:"column:can_edit;not null"`
	CanManage   bool      `json:"canManage" gorm:"column:can_manage;not null"`
}

func (FlowGrant) TableName() string {
	return "kma_flow_grants"
}

type FlowConfig struct {
	gorm.KMA_MODEL
	Version                   uint64         `json:"version" gorm:"column:version;not null"`
	MaxNodesPerGraph          int            `json:"maxNodesPerGraph" gorm:"column:max_nodes_per_graph;not null"`
	MaxParallelBranches       int            `json:"maxParallelBranches" gorm:"column:max_parallel_branches;not null"`
	MaxActiveWorksPerUser     int            `json:"maxActiveWorksPerUser" gorm:"column:max_active_works_per_user;not null"`
	ScriptNodeEnabled         bool           `json:"scriptNodeEnabled" gorm:"column:script_node_enabled;not null"`
	ScriptRunnerWhitelist     datatypes.JSON `json:"scriptRunnerWhitelist" gorm:"column:script_runner_whitelist;type:text;not null" swaggertype:"array,string"`
	ScriptTimeout             int            `json:"scriptTimeout" gorm:"column:script_timeout;not null"`
	HTTPNodeTimeout           int            `json:"httpNodeTimeout" gorm:"column:http_node_timeout;not null"`
	HTTPHostWhitelist         datatypes.JSON `json:"httpHostWhitelist" gorm:"column:http_host_whitelist;type:text;not null" swaggertype:"array,string"`
	HTTPDenyPrivateNetwork    bool           `json:"httpDenyPrivateNetwork" gorm:"column:http_deny_private_network;not null"`
	RemindIntervalMinutes     int            `json:"remindIntervalMinutes" gorm:"column:remind_interval_minutes;not null"`
	TaskExpireAction          string         `json:"taskExpireAction" gorm:"column:task_expire_action;size:24;not null"`
	TimeoutWorkerEnabled      bool           `json:"timeoutWorkerEnabled" gorm:"column:timeout_worker_enabled;not null;default:true"`
	NotifyCompensationEnabled bool           `json:"notifyCompensationEnabled" gorm:"column:notify_compensation_enabled;not null"`
	NotifyScanIntervalSeconds int            `json:"notifyScanIntervalSeconds" gorm:"column:notify_scan_interval_seconds;not null"`
	NotifyBatchSize           int            `json:"notifyBatchSize" gorm:"column:notify_batch_size;not null"`
	NotifyMaxAttempts         int            `json:"notifyMaxAttempts" gorm:"column:notify_max_attempts;not null"`
	NotifyLeaseSeconds        int            `json:"notifyLeaseSeconds" gorm:"column:notify_lease_seconds;not null"`
	SerialPrefix              string         `json:"serialPrefix" gorm:"column:serial_prefix;size:32;not null"`
	SerialDateFormat          string         `json:"serialDateFormat" gorm:"column:serial_date_format;size:32;not null"`
	SerialDigits              int            `json:"serialDigits" gorm:"column:serial_digits;not null"`
	PreventDuplicateBiz       bool           `json:"preventDuplicateBiz" gorm:"column:prevent_duplicate_biz;not null"`
	MaxGrantsPerFlow          int            `json:"maxGrantsPerFlow" gorm:"column:max_grants_per_flow;not null"`
}

func (FlowConfig) TableName() string {
	return "kma_flow_configs"
}

type FlowDelegation struct {
	gorm.KMA_MODEL
	OwnerUserID    uint       `json:"ownerUserID" gorm:"column:owner_user_id;not null;index:idx_flow_delegation_owner_flow_time,priority:1"`
	DelegateUserID uint       `json:"delegateUserID" gorm:"column:delegate_user_id;not null;index"`
	FlowUUID       *uuid.UUID `json:"flowUUID" gorm:"column:flow_uuid;type:char(36);index:idx_flow_delegation_owner_flow_time,priority:2"`
	StartAt        time.Time  `json:"startAt" gorm:"column:start_at;not null;index:idx_flow_delegation_owner_flow_time,priority:3"`
	EndAt          time.Time  `json:"endAt" gorm:"column:end_at;not null;index:idx_flow_delegation_owner_flow_time,priority:4"`
	Enabled        bool       `json:"enabled" gorm:"column:enabled;not null;index"`
	CreatedBy      uint       `json:"-" gorm:"column:created_by;comment:创建者"`
	UpdatedBy      uint       `json:"-" gorm:"column:updated_by;comment:更新者"`
	DeletedBy      uint       `json:"-" gorm:"column:deleted_by;comment:删除者"`
	DeptId         uint       `json:"deptId" gorm:"column:dept_id;comment:归属部门(数据权限)"`
}

func (FlowDelegation) TableName() string {
	return "kma_flow_delegations"
}

type FlowSerialSequence struct {
	gorm.KMA_MODEL
	Prefix   string `json:"prefix" gorm:"column:prefix;size:32;not null;uniqueIndex:ux_flow_serial_sequence,priority:1"`
	DatePart string `json:"datePart" gorm:"column:date_part;size:16;not null;uniqueIndex:ux_flow_serial_sequence,priority:2"`
	Value    uint64 `json:"value" gorm:"column:value;not null"`
}

func (FlowSerialSequence) TableName() string {
	return "kma_flow_serial_sequences"
}
