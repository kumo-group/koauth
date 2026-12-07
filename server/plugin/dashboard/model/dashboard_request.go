package model

import (
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/dataset/model"
)

type DashboardSearch struct {
	common.PageInfo
	Name   string `json:"name" form:"name"`
	Code   string `json:"code" form:"code"`
	Status string `json:"status" form:"status"`
}

func (r *DashboardSearch) NormalizePagination() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 20
	}
	if r.PageSize > common.MaxPageSize {
		r.PageSize = common.MaxPageSize
	}
}

type DashboardLayout struct {
	Columns int `json:"columns"`
}

type PanelLayout struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	W      int `json:"w"`
	H      int `json:"h"`
	Span   int `json:"span"`
	Height int `json:"height"`
}

type TableColumnConfig struct {
	Field    string `json:"field"`
	Fixed    string `json:"fixed"`
	MinWidth int    `json:"minWidth"`
	MaxWidth int    `json:"maxWidth"`
}

type ChartConfig struct {
	CategoryField         string              `json:"categoryField"`
	ValueFields           []string            `json:"valueFields"`
	SeriesField           string              `json:"seriesField"`
	SeriesColors          map[string]string   `json:"seriesColors"`
	TableHorizontalScroll *bool               `json:"tableHorizontalScroll"`
	TableColumns          []TableColumnConfig `json:"tableColumns"`
	Stacked               bool                `json:"stacked"`
	Smooth                bool                `json:"smooth"`
	ShowLegend            bool                `json:"showLegend"`
}

type VariableOption struct {
	Label string `json:"label"`
	Value any    `json:"value" swaggertype:"object"`
}

type PanelConfig struct {
	ID          uint                 `json:"ID"`
	Title       string               `json:"title"`
	Description string               `json:"description"`
	ChartType   string               `json:"chartType"`
	DatasetCode string               `json:"datasetCode"`
	Revision    int                  `json:"revision"`
	Query       model.ExecuteDataset `json:"query"`
	Chart       ChartConfig          `json:"chart"`
	Layout      PanelLayout          `json:"layout"`
	Sort        int                  `json:"sort"`
	Status      string               `json:"status"`
}

type VariableConfig struct {
	ID           uint             `json:"ID"`
	Name         string           `json:"name"`
	Label        string           `json:"label"`
	Type         string           `json:"type"`
	DatasetCode  string           `json:"datasetCode"`
	Parameter    string           `json:"parameter"`
	DefaultValue any              `json:"defaultValue" swaggertype:"object"`
	Options      []VariableOption `json:"options"`
	Required     bool             `json:"required"`
	Sort         int              `json:"sort"`
}

type GrantConfig struct {
	AuthorityID uint `json:"authorityID"`
	CanView     bool `json:"canView"`
	CanEdit     bool `json:"canEdit"`
	CanManage   bool `json:"canManage"`
}

type SaveDashboard struct {
	ID              uint             `json:"ID"`
	Version         uint64           `json:"version"`
	Name            string           `json:"name"`
	Code            string           `json:"code"`
	Description     string           `json:"description"`
	Status          string           `json:"status"`
	RefreshInterval int              `json:"refreshInterval"`
	Layout          DashboardLayout  `json:"layout"`
	Panels          []PanelConfig    `json:"panels"`
	Variables       []VariableConfig `json:"variables"`
	Grants          []GrantConfig    `json:"grants"`
}

type RunDashboard struct {
	DashboardID uint           `json:"dashboardID"`
	Variables   map[string]any `json:"variables" swaggertype:"object"`
}

type RunPanel struct {
	PanelID   uint           `json:"panelID"`
	Variables map[string]any `json:"variables" swaggertype:"object"`
}

type PreviewPanel struct {
	Panel PanelConfig `json:"panel"`
}
