package model

import (
	"time"

	"github.com/kumo-group/koauth/pkg/gorm"
	"gorm.io/datatypes"
)

const (
	ReportStatusDraft    = "draft"
	ReportStatusEnabled  = "enabled"
	ReportStatusDisabled = "disabled"

	RunTriggerManual   = "manual"
	RunTriggerSchedule = "schedule"

	RunStatusQueued   = "queued"
	RunStatusRunning  = "running"
	RunStatusSuccess  = "success"
	RunStatusFailed   = "failed"
	RunStatusCanceled = "canceled"

	ExportFormatCSV        = "csv"
	ExportFormatXLSX       = "xlsx"
	ExportFormatXLSXSheets = "xlsx_sheets"
	ExportFormatPDF        = "pdf"
)

type Report struct {
	gorm.KMA_MODEL
	Name                string  `json:"name" gorm:"size:128;not null"`
	Code                string  `json:"code" gorm:"size:64;not null;uniqueIndex"`
	Description         string  `json:"description" gorm:"size:1024"`
	Status              string  `json:"status" gorm:"size:16;not null;default:draft;index"`
	Version             uint64  `json:"version" gorm:"not null;default:1"`
	DraftRevisionID     *uint   `json:"draftRevisionID" gorm:"index"`
	PublishedRevisionID *uint   `json:"publishedRevisionID" gorm:"index"`
	Grants              []Grant `json:"grants,omitempty" gorm:"foreignKey:ReportID;constraint:OnDelete:CASCADE"`
	CanView             bool    `json:"canView" gorm:"-"`
	CanEdit             bool    `json:"canEdit" gorm:"-"`
	CanManage           bool    `json:"canManage" gorm:"-"`
	CanExport           bool    `json:"canExport" gorm:"-"`
	CanSchedule         bool    `json:"canSchedule" gorm:"-"`
}

func (Report) TableName() string { return "kma_reports" }

type Revision struct {
	gorm.KMA_MODEL
	ReportID       uint           `json:"reportID" gorm:"not null;uniqueIndex:idx_report_revision;index"`
	Revision       int            `json:"revision" gorm:"not null;uniqueIndex:idx_report_revision"`
	SchemaVersion  int            `json:"schemaVersion" gorm:"not null;default:1"`
	DefinitionJSON datatypes.JSON `json:"definition" gorm:"column:definition_json;type:json;not null" swaggertype:"object"`
	ContractHash   string         `json:"contractHash" gorm:"size:64;not null"`
	AuthorUserID   uint           `json:"authorUserID" gorm:"not null;index"`
	PublishedAt    *time.Time     `json:"publishedAt" gorm:"index"`
}

func (Revision) TableName() string { return "kma_report_revisions" }

type Grant struct {
	gorm.KMA_MODEL
	ReportID    uint `json:"reportID" gorm:"not null;uniqueIndex:idx_report_authority;index"`
	AuthorityID uint `json:"authorityID" gorm:"not null;uniqueIndex:idx_report_authority;index"`
	CanView     bool `json:"canView"`
	CanEdit     bool `json:"canEdit"`
	CanManage   bool `json:"canManage"`
	CanExport   bool `json:"canExport"`
	CanSchedule bool `json:"canSchedule"`
}

func (Grant) TableName() string { return "kma_report_grants" }

type Run struct {
	gorm.KMA_MODEL
	ReportID           uint           `json:"reportID" gorm:"not null;index"`
	RevisionID         uint           `json:"revisionID" gorm:"not null;index"`
	Trigger            string         `json:"trigger" gorm:"size:16;not null;index"`
	Format             string         `json:"format" gorm:"size:16;not null;index"`
	Status             string         `json:"status" gorm:"size:16;not null;index"`
	ParametersJSON     datatypes.JSON `json:"parameters" gorm:"column:parameters_json;type:json" swaggertype:"object"`
	RequestedBy        uint           `json:"requestedBy" gorm:"not null;index"`
	RequestedAuthority uint           `json:"requestedAuthority" gorm:"not null;index"`
	ScheduleID         *uint          `json:"scheduleID,omitempty" gorm:"index"`
	IdempotencyKey     string         `json:"idempotencyKey" gorm:"size:128;uniqueIndex"`
	Attempt            int            `json:"attempt" gorm:"not null;default:0"`
	LeaseOwner         string         `json:"-" gorm:"size:128;index"`
	LeaseUntil         *time.Time     `json:"-" gorm:"index"`
	StartedAt          *time.Time     `json:"startedAt"`
	FinishedAt         *time.Time     `json:"finishedAt"`
	DurationMS         int64          `json:"durationMS"`
	RowCount           int64          `json:"rowCount"`
	ErrorReason        string         `json:"errorReason,omitempty" gorm:"size:64"`
	ErrorMessage       string         `json:"errorMessage,omitempty" gorm:"size:1024"`
	CancelRequested    bool           `json:"cancelRequested" gorm:"not null;default:false"`
	Artifact           *Artifact      `json:"artifact,omitempty" gorm:"foreignKey:RunID"`
	Deliveries         []DeliveryLog  `json:"deliveries,omitempty" gorm:"foreignKey:RunID"`
}

func (Run) TableName() string { return "kma_report_runs" }

type Artifact struct {
	gorm.KMA_MODEL
	RunID       uint       `json:"runID" gorm:"not null;uniqueIndex"`
	StorageKey  string     `json:"-" gorm:"size:512;not null"`
	StorageRoot string     `json:"-" gorm:"size:512"`
	StorageURL  string     `json:"-" gorm:"size:2048"`
	FileName    string     `json:"fileName" gorm:"size:255;not null"`
	ContentType string     `json:"contentType" gorm:"size:128;not null"`
	Size        int64      `json:"size" gorm:"not null"`
	SHA256      string     `json:"sha256" gorm:"size:64;not null"`
	ExpiresAt   *time.Time `json:"expiresAt" gorm:"index"`
}

func (Artifact) TableName() string { return "kma_report_artifacts" }

type Schedule struct {
	gorm.KMA_MODEL
	ReportID       uint           `json:"reportID" gorm:"not null;index"`
	Name           string         `json:"name" gorm:"size:128;not null"`
	Spec           string         `json:"spec" gorm:"size:128;not null"`
	Timezone       string         `json:"timezone" gorm:"size:64;not null;default:Asia/Shanghai"`
	Format         string         `json:"format" gorm:"size:16;not null"`
	ParametersJSON datatypes.JSON `json:"parameters" gorm:"column:parameters_json;type:json" swaggertype:"object"`
	RecipientsJSON datatypes.JSON `json:"recipients" gorm:"column:recipients_json;type:json" swaggertype:"array,string"`
	RunAsUserID    uint           `json:"runAsUserID" gorm:"not null;index"`
	RunAsAuthority uint           `json:"runAsAuthority" gorm:"not null;index"`
	Enabled        bool           `json:"enabled" gorm:"not null;default:false;index"`
	LastRunAt      *time.Time     `json:"lastRunAt"`
	NextRunAt      *time.Time     `json:"nextRunAt" gorm:"index"`
}

func (Schedule) TableName() string { return "kma_report_schedules" }

type DeliveryLog struct {
	gorm.KMA_MODEL
	RunID       uint       `json:"runID" gorm:"not null;uniqueIndex:idx_report_delivery_recipient;index"`
	ScheduleID  *uint      `json:"scheduleID,omitempty" gorm:"index"`
	Recipient   string     `json:"recipient" gorm:"size:255;not null;uniqueIndex:idx_report_delivery_recipient"`
	Status      string     `json:"status" gorm:"size:16;not null;index"`
	Attempt     int        `json:"attempt" gorm:"not null;default:0"`
	NextRetryAt *time.Time `json:"nextRetryAt,omitempty" gorm:"index"`
	LeaseOwner  string     `json:"-" gorm:"size:128;index"`
	LeaseUntil  *time.Time `json:"-" gorm:"index"`
	SentAt      *time.Time `json:"sentAt,omitempty"`
	Error       string     `json:"error,omitempty" gorm:"size:1024"`
}

func (DeliveryLog) TableName() string { return "kma_report_delivery_logs" }

func AllModels() []any {
	return []any{&Report{}, &Revision{}, &Grant{}, &Run{}, &Artifact{}, &Schedule{}, &DeliveryLog{}, &ReportConfig{}}
}
