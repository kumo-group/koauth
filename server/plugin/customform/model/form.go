package model

import (
	"time"

	"github.com/kumo-group/koauth/pkg/gorm"
	"gorm.io/datatypes"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusArchived  = "archived"
)

// Definition stores the mutable draft and points to the active immutable version.
type Definition struct {
	gorm.KMA_MODEL
	Name                 string         `json:"name" gorm:"size:120;not null;comment:表单名称"`
	Code                 string         `json:"code" gorm:"size:64;not null;uniqueIndex;comment:表单编码"`
	Description          string         `json:"description" gorm:"size:500;comment:表单说明"`
	Status               string         `json:"status" gorm:"size:20;not null;default:draft;index;comment:状态"`
	DraftSchema          datatypes.JSON `json:"draftSchema" gorm:"type:json;not null;comment:草稿字段规则" swaggertype:"array,object"`
	DraftOptions         datatypes.JSON `json:"draftOptions" gorm:"type:json;not null;comment:草稿表单配置" swaggertype:"object"`
	Revision             uint           `json:"revision" gorm:"not null;default:1;comment:草稿修订号"`
	PublishedRevision    uint           `json:"publishedRevision" gorm:"not null;default:0;comment:当前发布版本来源修订号"`
	CurrentVersionID     uint           `json:"currentVersionID" gorm:"index;not null;default:0;comment:当前发布版本ID"`
	CurrentVersionNumber uint           `json:"currentVersionNumber" gorm:"not null;default:0;comment:当前发布版本号"`
	PublishedAt          *time.Time     `json:"publishedAt" gorm:"comment:发布时间"`
	CreatedBy            uint           `json:"createdBy" gorm:"column:created_by;comment:创建者"`
	UpdatedBy            uint           `json:"updatedBy" gorm:"column:updated_by;comment:更新者"`
	DeletedBy            uint           `json:"deletedBy" gorm:"column:deleted_by;comment:删除者"`
	DeptId               uint           `json:"deptId" gorm:"column:dept_id;comment:归属部门(数据权限)"`
}

func (Definition) TableName() string {
	return "custom_form_definitions"
}

// Version is append-only. Existing submissions always retain their original schema.
type Version struct {
	gorm.KMA_MODEL
	FormID         uint           `json:"formID" gorm:"not null;uniqueIndex:idx_custom_form_version;index;comment:表单ID"`
	Version        uint           `json:"version" gorm:"not null;uniqueIndex:idx_custom_form_version;comment:版本号"`
	SourceRevision uint           `json:"sourceRevision" gorm:"not null;comment:来源草稿修订号"`
	Schema         datatypes.JSON `json:"schema" gorm:"type:json;not null;comment:字段规则快照" swaggertype:"array,object"`
	Options        datatypes.JSON `json:"options" gorm:"type:json;not null;comment:表单配置快照" swaggertype:"object"`
	Checksum       string         `json:"checksum" gorm:"size:64;not null;comment:版本校验和"`
	PublishedAt    time.Time      `json:"publishedAt" gorm:"not null;comment:发布时间"`
	CreatedBy      uint           `json:"createdBy" gorm:"column:created_by;comment:发布者"`
	UpdatedBy      uint           `json:"updatedBy" gorm:"column:updated_by;comment:更新者"`
	DeletedBy      uint           `json:"deletedBy" gorm:"column:deleted_by;comment:删除者"`
	DeptId         uint           `json:"deptId" gorm:"column:dept_id;comment:归属部门(数据权限)"`
}

func (Version) TableName() string {
	return "custom_form_versions"
}

// Submission stores values as JSON and binds them to one immutable version.
type Submission struct {
	gorm.KMA_MODEL
	FormID        uint           `json:"formID" gorm:"not null;index;comment:表单ID"`
	VersionID     uint           `json:"versionID" gorm:"not null;index;comment:表单版本ID"`
	VersionNumber uint           `json:"versionNumber" gorm:"not null;comment:表单版本号"`
	Data          datatypes.JSON `json:"data" gorm:"type:json;not null;comment:提交内容" swaggertype:"object"`
	CreatedBy     uint           `json:"createdBy" gorm:"column:created_by;index;comment:提交人"`
	UpdatedBy     uint           `json:"updatedBy" gorm:"column:updated_by;comment:更新者"`
	DeletedBy     uint           `json:"deletedBy" gorm:"column:deleted_by;comment:删除者"`
	DeptId        uint           `json:"deptId" gorm:"column:dept_id;index;comment:归属部门(数据权限)"`
}

func (Submission) TableName() string {
	return "custom_form_submissions"
}
