package model

import (
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/dataset/model"
)

type ReportSearch struct {
	common.PageInfo
	Name   string `json:"name" form:"name"`
	Code   string `json:"code" form:"code"`
	Status string `json:"status" form:"status"`
}

func (r *ReportSearch) NormalizePagination() {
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

type PageConfig struct {
	Size         string `json:"size"`
	Orientation  string `json:"orientation"`
	MarginTop    int    `json:"marginTop"`
	MarginRight  int    `json:"marginRight"`
	MarginBottom int    `json:"marginBottom"`
	MarginLeft   int    `json:"marginLeft"`
}

type ParameterOption struct {
	Label string `json:"label"`
	Value any    `json:"value" swaggertype:"object"`
}

type ParameterBinding struct {
	BlockKey  string `json:"blockKey"`
	Parameter string `json:"parameter"`
}

type ParameterConfig struct {
	Name         string             `json:"name"`
	Label        string             `json:"label"`
	Type         string             `json:"type"`
	Required     bool               `json:"required"`
	DefaultValue any                `json:"defaultValue" swaggertype:"object"`
	Options      []ParameterOption  `json:"options"`
	Bindings     []ParameterBinding `json:"bindings"`
}

type ColumnConfig struct {
	Field     string `json:"field"`
	Label     string `json:"label"`
	Width     int    `json:"width"`
	Align     string `json:"align"`
	Format    string `json:"format"`
	Aggregate string `json:"aggregate"`
}

type ChartConfig struct {
	CategoryField string   `json:"categoryField"`
	ValueFields   []string `json:"valueFields"`
	SeriesField   string   `json:"seriesField"`
	Stacked       bool     `json:"stacked"`
	Smooth        bool     `json:"smooth"`
	ShowLegend    bool     `json:"showLegend"`
}

type PivotConfig struct {
	RowFields   []string `json:"rowFields"`
	ColumnField string   `json:"columnField"`
	ValueField  string   `json:"valueField"`
}

type BlockConfig struct {
	Key         string               `json:"key"`
	Type        string               `json:"type"`
	ChartType   string               `json:"chartType"`
	Title       string               `json:"title"`
	DatasetCode string               `json:"datasetCode"`
	Revision    int                  `json:"revision"`
	Query       model.ExecuteDataset `json:"query"`
	Columns     []ColumnConfig       `json:"columns"`
	GroupBy     []string             `json:"groupBy"`
	Chart       ChartConfig          `json:"chart"`
	Pivot       PivotConfig          `json:"pivot"`
	Content     string               `json:"content"`
	Span        int                  `json:"span"`
	Height      int                  `json:"height"`
	PageBreak   bool                 `json:"pageBreak"`
}

type Definition struct {
	SchemaVersion int               `json:"schemaVersion"`
	Page          PageConfig        `json:"page"`
	Header        string            `json:"header"`
	Footer        string            `json:"footer"`
	Parameters    []ParameterConfig `json:"parameters"`
	Blocks        []BlockConfig     `json:"blocks"`
}

type GrantConfig struct {
	AuthorityID uint `json:"authorityID"`
	CanView     bool `json:"canView"`
	CanEdit     bool `json:"canEdit"`
	CanManage   bool `json:"canManage"`
	CanExport   bool `json:"canExport"`
	CanSchedule bool `json:"canSchedule"`
}

type SaveReport struct {
	ID          uint          `json:"ID"`
	Version     uint64        `json:"version"`
	Name        string        `json:"name"`
	Code        string        `json:"code"`
	Description string        `json:"description"`
	Definition  Definition    `json:"definition"`
	Grants      []GrantConfig `json:"grants"`
}

type PublishReport struct {
	ReportID uint   `json:"reportID"`
	Version  uint64 `json:"version"`
}

type SetReportEnabled struct {
	ReportID uint   `json:"reportID"`
	Version  uint64 `json:"version"`
	Enabled  bool   `json:"enabled"`
}

type RollbackReport struct {
	ReportID uint   `json:"reportID"`
	Revision int    `json:"revision"`
	Version  uint64 `json:"version"`
}

type PreviewReport struct {
	ReportID   uint           `json:"reportID"`
	Draft      bool           `json:"draft"`
	Parameters map[string]any `json:"parameters" swaggertype:"object"`
	Definition *Definition    `json:"definition,omitempty"`
}

type CreateExport struct {
	ReportID       uint           `json:"reportID"`
	Format         string         `json:"format"`
	Parameters     map[string]any `json:"parameters" swaggertype:"object"`
	IdempotencyKey string         `json:"idempotencyKey"`
}

type CopyReport struct {
	ReportID uint   `json:"reportID"`
	Name     string `json:"name"`
	Code     string `json:"code"`
}

type RunSearch struct {
	common.PageInfo
	ReportID uint   `json:"reportID" form:"reportID"`
	Status   string `json:"status" form:"status"`
}

func (r *RunSearch) NormalizePagination() {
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

type SaveSchedule struct {
	ID         uint           `json:"ID"`
	ReportID   uint           `json:"reportID"`
	Name       string         `json:"name"`
	Spec       string         `json:"spec"`
	Timezone   string         `json:"timezone"`
	Format     string         `json:"format"`
	Parameters map[string]any `json:"parameters" swaggertype:"object"`
	Recipients []string       `json:"recipients"`
	Enabled    bool           `json:"enabled"`
}

type ScheduleSearch struct {
	common.PageInfo
	ReportID uint `json:"reportID" form:"reportID"`
}

func (r *ScheduleSearch) NormalizePagination() {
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

type RevisionSearch struct {
	common.PageInfo
	ReportID uint `json:"reportID" form:"reportID"`
}

func (r *RevisionSearch) NormalizePagination() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 50
	}
	if r.PageSize > common.MaxPageSize {
		r.PageSize = common.MaxPageSize
	}
}
