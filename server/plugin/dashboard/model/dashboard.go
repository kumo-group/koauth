package model

import (
	"github.com/kumo-group/koauth/pkg/gorm"
	"gorm.io/datatypes"
)

const (
	DashboardStatusEnabled  = "enabled"
	DashboardStatusDisabled = "disabled"

	PanelStatusEnabled  = "enabled"
	PanelStatusDisabled = "disabled"
)

type Dashboard struct {
	gorm.KMA_MODEL
	Name            string              `json:"name" gorm:"size:128;not null;comment:看板名称"`
	Code            string              `json:"code" gorm:"size:64;not null;uniqueIndex;comment:稳定标识"`
	Description     string              `json:"description" gorm:"size:1024;comment:看板描述"`
	Status          string              `json:"status" gorm:"size:16;not null;default:enabled;index;comment:状态"`
	RefreshInterval int                 `json:"refreshInterval" gorm:"not null;default:0;comment:自动刷新秒数，0表示关闭"`
	Version         uint64              `json:"version" gorm:"not null;default:1;comment:乐观锁版本"`
	LayoutJSON      datatypes.JSON      `json:"layout" gorm:"column:layout_json;type:json;comment:看板布局配置" swaggertype:"object"`
	Panels          []DashboardPanel    `json:"panels,omitempty" gorm:"foreignKey:DashboardID;constraint:OnDelete:CASCADE"`
	Variables       []DashboardVariable `json:"variables,omitempty" gorm:"foreignKey:DashboardID;constraint:OnDelete:CASCADE"`
	Grants          []DashboardGrant    `json:"grants,omitempty" gorm:"foreignKey:DashboardID;constraint:OnDelete:CASCADE"`
	CanView         bool                `json:"canView" gorm:"-"`
	CanEdit         bool                `json:"canEdit" gorm:"-"`
	CanManage       bool                `json:"canManage" gorm:"-"`
}

func (Dashboard) TableName() string { return "kma_dashboards" }

type DashboardPanel struct {
	gorm.KMA_MODEL
	DashboardID uint           `json:"dashboardID" gorm:"not null;index"`
	Title       string         `json:"title" gorm:"size:128;not null"`
	Description string         `json:"description" gorm:"size:512"`
	ChartType   string         `json:"chartType" gorm:"size:32;not null"`
	DatasetCode string         `json:"datasetCode" gorm:"size:64;not null;index"`
	Revision    int            `json:"revision" gorm:"not null;default:0"`
	QueryJSON   datatypes.JSON `json:"query" gorm:"column:query_json;type:json;not null" swaggertype:"object"`
	ChartJSON   datatypes.JSON `json:"chart" gorm:"column:chart_json;type:json;not null" swaggertype:"object"`
	LayoutJSON  datatypes.JSON `json:"layout" gorm:"column:layout_json;type:json;not null" swaggertype:"object"`
	Sort        int            `json:"sort" gorm:"not null;default:0;index"`
	Status      string         `json:"status" gorm:"size:16;not null;default:enabled;index"`
}

func (DashboardPanel) TableName() string { return "kma_dashboard_panels" }

type DashboardVariable struct {
	gorm.KMA_MODEL
	DashboardID      uint           `json:"dashboardID" gorm:"not null;index"`
	Name             string         `json:"name" gorm:"size:64;not null;index"`
	Label            string         `json:"label" gorm:"size:128;not null"`
	Type             string         `json:"type" gorm:"size:32;not null"`
	DatasetCode      string         `json:"datasetCode" gorm:"size:64;not null;index"`
	Parameter        string         `json:"parameter" gorm:"size:64;not null"`
	DefaultValueJSON datatypes.JSON `json:"defaultValue" gorm:"column:default_value_json;type:json" swaggertype:"object"`
	OptionsJSON      datatypes.JSON `json:"options" gorm:"column:options_json;type:json" swaggertype:"array,object"`
	Required         bool           `json:"required"`
	Sort             int            `json:"sort" gorm:"not null;default:0;index"`
}

func (DashboardVariable) TableName() string { return "kma_dashboard_variables" }

type DashboardGrant struct {
	gorm.KMA_MODEL
	DashboardID uint `json:"dashboardID" gorm:"not null;uniqueIndex:idx_dashboard_authority;index"`
	AuthorityID uint `json:"authorityID" gorm:"not null;uniqueIndex:idx_dashboard_authority;index"`
	CanView     bool `json:"canView"`
	CanEdit     bool `json:"canEdit"`
	CanManage   bool `json:"canManage"`
}

func (DashboardGrant) TableName() string { return "kma_dashboard_grants" }

func AllModels() []any {
	return []any{&Dashboard{}, &DashboardPanel{}, &DashboardVariable{}, &DashboardGrant{}, &DashboardConfig{}}
}
