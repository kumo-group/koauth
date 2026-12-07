package model

type Column struct {
	Name               string `json:"name"`
	Label              string `json:"label"`
	Type               string `json:"type"`
	Role               string `json:"role"`
	OriginalType       string `json:"originalType,omitempty"`
	DefaultAggregation string `json:"defaultAggregation,omitempty"`
	Unit               string `json:"unit,omitempty"`
	TimeGrain          string `json:"timeGrain,omitempty"`
	Precision          int    `json:"precision,omitempty"`
	Format             string `json:"format,omitempty"`
	Filterable         bool   `json:"filterable"`
	Sortable           bool   `json:"sortable"`
	Aggregatable       bool   `json:"aggregatable"`
	Description        string `json:"description,omitempty"`
}

type Parameter struct {
	Name         string `json:"name"`
	Label        string `json:"label"`
	Type         string `json:"type"`
	Field        string `json:"field,omitempty"`
	Operator     string `json:"operator,omitempty"`
	Required     bool   `json:"required"`
	DefaultValue string `json:"defaultValue,omitempty"`
	OptionsJSON  string `json:"optionsJSON,omitempty"`
	Description  string `json:"description,omitempty"`
	Sort         int    `json:"sort"`
}

type Capabilities struct {
	Pagination   bool `json:"pagination"`
	Filter       bool `json:"filter"`
	Sort         bool `json:"sort"`
	Aggregate    bool `json:"aggregate"`
	TimeGrain    bool `json:"timeGrain"`
	StreamExport bool `json:"streamExport"`
}

type DatasetDescription struct {
	Code         string       `json:"code"`
	Name         string       `json:"name"`
	Revision     int          `json:"revision"`
	Type         string       `json:"type"`
	Columns      []Column     `json:"columns"`
	Parameters   []Parameter  `json:"parameters"`
	Capabilities Capabilities `json:"capabilities"`
}

type DatasetResult struct {
	Columns   []Column         `json:"columns"`
	Rows      []map[string]any `json:"rows" swaggertype:"array,object"`
	Total     int64            `json:"total"`
	Page      int              `json:"page"`
	PageSize  int              `json:"pageSize"`
	Duration  int64            `json:"duration" description:"执行耗时毫秒"`
	Revision  int              `json:"revision"`
	Truncated bool             `json:"truncated"`
	Metadata  map[string]any   `json:"metadata,omitempty" swaggertype:"object"`
}

type DatasetDetail struct {
	Dataset  Dataset          `json:"dataset"`
	Revision *DatasetRevision `json:"revision,omitempty"`
	Grants   []DatasetGrant   `json:"grants"`
}

type TableInfo struct {
	Name string `json:"name"`
}

type ColumnInfo struct {
	Name         string `json:"name"`
	DatabaseType string `json:"databaseType"`
	Comment      string `json:"comment"`
	Nullable     bool   `json:"nullable"`
}

type SQLParameters struct {
	Parameters         []string     `json:"parameters"`
	OptionalParameters []string     `json:"optionalParameters"`
	Columns            []ColumnInfo `json:"columns,omitempty"`
}
