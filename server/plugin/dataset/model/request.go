package model

import "github.com/kumo-group/koauth/model/common"

type DatasetSearch struct {
	common.PageInfo
	Name   string `json:"name" form:"name"`
	Code   string `json:"code" form:"code"`
	Type   string `json:"type" form:"type"`
	Status string `json:"status" form:"status"`
}

type SourceConfig struct {
	ConnectionAlias string       `json:"connectionAlias"`
	TableName       string       `json:"tableName"`
	Joins           []JoinConfig `json:"joins"`
	SQL             string       `json:"sql"`
	CacheEnabled    bool         `json:"cacheEnabled"`
	CacheTTL        int          `json:"cacheTTL"`
	Timeout         int          `json:"timeout"`
	MaxRows         int          `json:"maxRows"`
}

type JoinConfig struct {
	Type       string `json:"type"`
	TableName  string `json:"tableName"`
	Alias      string `json:"alias"`
	LeftSource string `json:"leftSource"`
	LeftField  string `json:"leftField"`
	RightField string `json:"rightField"`
}

type FieldConfig struct {
	Name               string `json:"name"`
	SourceAlias        string `json:"sourceAlias"`
	SourceField        string `json:"sourceField"`
	Label              string `json:"label"`
	Type               string `json:"type"`
	OriginalType       string `json:"originalType"`
	Role               string `json:"role"`
	DefaultAggregation string `json:"defaultAggregation"`
	Unit               string `json:"unit"`
	TimeGrain          string `json:"timeGrain"`
	Precision          int    `json:"precision"`
	Format             string `json:"format"`
	Sort               int    `json:"sort"`
	Visible            bool   `json:"visible"`
	Filterable         bool   `json:"filterable"`
	Sortable           bool   `json:"sortable"`
	Aggregatable       bool   `json:"aggregatable"`
	Description        string `json:"description"`
}

type ParameterConfig struct {
	Name         string `json:"name"`
	Label        string `json:"label"`
	Type         string `json:"type"`
	Field        string `json:"field"`
	Operator     string `json:"operator"`
	Required     bool   `json:"required"`
	DefaultValue string `json:"defaultValue"`
	OptionsJSON  string `json:"optionsJSON"`
	Description  string `json:"description"`
	Sort         int    `json:"sort"`
}

type GrantConfig struct {
	AuthorityID uint `json:"authorityID"`
	CanDescribe bool `json:"canDescribe"`
	CanExecute  bool `json:"canExecute"`
}

type SaveDataset struct {
	ID          uint              `json:"ID"`
	Name        string            `json:"name"`
	Code        string            `json:"code"`
	Description string            `json:"description"`
	Type        string            `json:"type"`
	Status      string            `json:"status"`
	Source      SourceConfig      `json:"source"`
	Fields      []FieldConfig     `json:"fields"`
	Parameters  []ParameterConfig `json:"parameters"`
	Grants      []GrantConfig     `json:"grants"`
}

type QueryFilter struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value" swaggertype:"object"`
}

type QuerySort struct {
	Field     string `json:"field"`
	Direction string `json:"direction"`
}

type QueryMeasure struct {
	Field       string `json:"field"`
	Aggregation string `json:"aggregation"`
	Alias       string `json:"alias"`
	Label       string `json:"label"`
}

type ExecuteDataset struct {
	DatasetCode string         `json:"datasetCode"`
	Revision    int            `json:"revision"`
	Mode        string         `json:"mode"`
	Parameters  map[string]any `json:"parameters" swaggertype:"object"`
	Fields      []string       `json:"fields"`
	Filters     []QueryFilter  `json:"filters"`
	Sort        []QuerySort    `json:"sort"`
	Page        int            `json:"page"`
	PageSize    int            `json:"pageSize"`
	Dimensions  []string       `json:"dimensions"`
	Measures    []QueryMeasure `json:"measures"`
	TimeGrain   string         `json:"timeGrain"`
}

type UpdateFields struct {
	DatasetID uint          `json:"datasetID"`
	Fields    []FieldConfig `json:"fields"`
}

type UpdateParameters struct {
	DatasetID  uint              `json:"datasetID"`
	Parameters []ParameterConfig `json:"parameters"`
}

type UpdateGrants struct {
	DatasetID uint          `json:"datasetID"`
	Grants    []GrantConfig `json:"grants"`
}

type TestDataset struct {
	DatasetID uint           `json:"datasetID"`
	Query     ExecuteDataset `json:"query"`
}

type MetadataSearch struct {
	common.PageInfo
	ConnectionAlias string `json:"connectionAlias" form:"connectionAlias"`
}

type ColumnSearch struct {
	ConnectionAlias string `json:"connectionAlias" form:"connectionAlias"`
	TableName       string `json:"tableName" form:"tableName"`
}

type ParseSQL struct {
	SQL             string `json:"sql"`
	ConnectionAlias string `json:"connectionAlias"`
	Inspect         bool   `json:"inspect"`
}

type QueryLogSearch struct {
	common.PageInfo
	DatasetCode string `json:"datasetCode" form:"datasetCode"`
	Success     *bool  `json:"success" form:"success"`
}
