package model

import (
	"time"

	"github.com/kumo-group/koauth/pkg/gorm"
)

const (
	DatasetTypeTable = "table"
	DatasetTypeSQL   = "sql"

	DatasetStatusEnabled  = "enabled"
	DatasetStatusDisabled = "disabled"

	QueryModeDetail    = "detail"
	QueryModeAggregate = "aggregate"
)

type Dataset struct {
	gorm.KMA_MODEL
	Name                string           `json:"name" gorm:"size:128;not null;comment:数据集名称"`
	Code                string           `json:"code" gorm:"size:64;not null;uniqueIndex;comment:稳定标识"`
	Description         string           `json:"description" gorm:"size:1024;comment:数据集描述"`
	Status              string           `json:"status" gorm:"size:16;not null;default:enabled;index;comment:状态"`
	DraftRevisionID     *uint            `json:"draftRevisionID" gorm:"index;comment:当前草稿版本ID"`
	PublishedRevisionID *uint            `json:"publishedRevisionID" gorm:"index;comment:当前发布版本ID"`
	DraftRevision       *DatasetRevision `json:"draftRevision,omitempty" form:"-" gorm:"foreignKey:DraftRevisionID"`
	PublishedRevision   *DatasetRevision `json:"publishedRevision,omitempty" form:"-" gorm:"foreignKey:PublishedRevisionID"`
}

func (Dataset) TableName() string { return "kma_datasets" }

type DatasetRevision struct {
	gorm.KMA_MODEL
	DatasetID       uint               `json:"datasetID" gorm:"not null;uniqueIndex:idx_dataset_revision;index"`
	Revision        int                `json:"revision" gorm:"not null;uniqueIndex:idx_dataset_revision"`
	Type            string             `json:"type" gorm:"size:16;not null"`
	ConnectionAlias string             `json:"connectionAlias" gorm:"size:64"`
	SourceTable     string             `json:"tableName" gorm:"column:table_name;size:128"`
	SQL             string             `json:"sql" gorm:"type:text"`
	CacheEnabled    bool               `json:"cacheEnabled"`
	CacheTTL        int                `json:"cacheTTL" gorm:"comment:缓存秒数"`
	Timeout         int                `json:"timeout" gorm:"comment:查询超时秒数"`
	MaxRows         int                `json:"maxRows" gorm:"comment:最大结果行数"`
	PublishedAt     *time.Time         `json:"publishedAt"`
	Fields          []DatasetField     `json:"fields" form:"-" gorm:"foreignKey:RevisionID;constraint:OnDelete:CASCADE"`
	Parameters      []DatasetParameter `json:"parameters" form:"-" gorm:"foreignKey:RevisionID;constraint:OnDelete:CASCADE"`
	Joins           []DatasetJoin      `json:"joins" form:"-" gorm:"foreignKey:RevisionID;constraint:OnDelete:CASCADE"`
}

func (DatasetRevision) TableName() string { return "kma_dataset_revisions" }

type DatasetField struct {
	gorm.KMA_MODEL
	RevisionID         uint   `json:"revisionID" gorm:"not null;uniqueIndex:idx_revision_field;index"`
	Name               string `json:"name" gorm:"size:128;not null;uniqueIndex:idx_revision_field"`
	SourceAlias        string `json:"sourceAlias" gorm:"size:64;comment:来源表别名，base 表示主表"`
	SourceField        string `json:"sourceField" gorm:"size:128;comment:来源物理字段"`
	Label              string `json:"label" gorm:"size:128;not null"`
	Type               string `json:"type" gorm:"size:32;not null"`
	OriginalType       string `json:"originalType" gorm:"size:128"`
	Role               string `json:"role" gorm:"size:16;not null;default:dimension"`
	DefaultAggregation string `json:"defaultAggregation" gorm:"size:32"`
	Unit               string `json:"unit" gorm:"size:32"`
	TimeGrain          string `json:"timeGrain" gorm:"size:16"`
	Precision          int    `json:"precision"`
	Format             string `json:"format" gorm:"size:128"`
	Sort               int    `json:"sort" gorm:"index"`
	Visible            bool   `json:"visible"`
	Filterable         bool   `json:"filterable"`
	Sortable           bool   `json:"sortable"`
	Aggregatable       bool   `json:"aggregatable"`
	Description        string `json:"description" gorm:"size:512"`
}

func (DatasetField) TableName() string { return "kma_dataset_fields" }

type DatasetJoin struct {
	gorm.KMA_MODEL
	RevisionID  uint   `json:"revisionID" gorm:"not null;index;uniqueIndex:idx_revision_join_alias"`
	Type        string `json:"type" gorm:"size:16;not null"`
	SourceTable string `json:"tableName" gorm:"column:table_name;size:128;not null"`
	Alias       string `json:"alias" gorm:"size:64;not null;uniqueIndex:idx_revision_join_alias"`
	LeftSource  string `json:"leftSource" gorm:"size:64;not null"`
	LeftField   string `json:"leftField" gorm:"size:128;not null"`
	RightField  string `json:"rightField" gorm:"size:128;not null"`
	Sort        int    `json:"sort" gorm:"index"`
}

func (DatasetJoin) TableName() string { return "kma_dataset_joins" }

type DatasetParameter struct {
	gorm.KMA_MODEL
	RevisionID   uint   `json:"revisionID" gorm:"not null;uniqueIndex:idx_revision_parameter;index"`
	Name         string `json:"name" gorm:"size:64;not null;uniqueIndex:idx_revision_parameter"`
	Label        string `json:"label" gorm:"size:128;not null"`
	Type         string `json:"type" gorm:"size:32;not null"`
	Field        string `json:"field" gorm:"size:128;comment:Table 数据集绑定的语义字段"`
	Operator     string `json:"operator" gorm:"size:32;comment:Table 数据集过滤运算符"`
	Required     bool   `json:"required"`
	DefaultValue string `json:"defaultValue" gorm:"type:text"`
	OptionsJSON  string `json:"optionsJSON" gorm:"type:text"`
	Description  string `json:"description" gorm:"size:512"`
	Sort         int    `json:"sort" gorm:"index"`
}

func (DatasetParameter) TableName() string { return "kma_dataset_parameters" }

type DatasetGrant struct {
	gorm.KMA_MODEL
	DatasetID   uint `json:"datasetID" gorm:"not null;uniqueIndex:idx_dataset_authority;index"`
	AuthorityID uint `json:"authorityID" gorm:"not null;uniqueIndex:idx_dataset_authority;index"`
	CanDescribe bool `json:"canDescribe"`
	CanExecute  bool `json:"canExecute"`
}

func (DatasetGrant) TableName() string { return "kma_dataset_grants" }

type DatasetQueryLog struct {
	gorm.KMA_MODEL
	DatasetID      uint   `json:"datasetID" gorm:"index"`
	RevisionID     uint   `json:"revisionID" gorm:"index"`
	DatasetCode    string `json:"datasetCode" gorm:"size:64;index"`
	UserID         uint   `json:"userID" gorm:"index"`
	AuthorityID    uint   `json:"authorityID" gorm:"index"`
	RequestHash    string `json:"requestHash" gorm:"size:64"`
	ParameterNames string `json:"parameterNames" gorm:"size:1024"`
	DurationMS     int64  `json:"durationMS"`
	Rows           int    `json:"rows"`
	Success        bool   `json:"success" gorm:"index"`
	ErrorSummary   string `json:"errorSummary" gorm:"size:512"`
}

func (DatasetQueryLog) TableName() string { return "kma_dataset_query_logs" }

func AllModels() []any {
	return []any{
		&Dataset{},
		&DatasetRevision{},
		&DatasetField{},
		&DatasetJoin{},
		&DatasetParameter{},
		&DatasetGrant{},
		&DatasetQueryLog{},
	}
}
