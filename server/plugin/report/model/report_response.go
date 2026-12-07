package model

import (
	"time"

	"github.com/kumo-group/koauth/plugin/dataset/model"
)

type RevisionSummary struct {
	ID            uint       `json:"ID"`
	Revision      int        `json:"revision"`
	SchemaVersion int        `json:"schemaVersion"`
	ContractHash  string     `json:"contractHash"`
	AuthorUserID  uint       `json:"authorUserID"`
	PublishedAt   *time.Time `json:"publishedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type ReportDetail struct {
	Report     Report     `json:"report"`
	Revision   *Revision  `json:"revision,omitempty"`
	Definition Definition `json:"definition"`
}

type BlockResult struct {
	Key    string              `json:"key"`
	Type   string              `json:"type"`
	Title  string              `json:"title"`
	Chart  ChartConfig         `json:"chart"`
	Result model.DatasetResult `json:"result"`
	Error  string              `json:"error,omitempty"`
}

type PreviewResult struct {
	ReportID   uint          `json:"reportID"`
	RevisionID uint          `json:"revisionID"`
	Blocks     []BlockResult `json:"blocks"`
}
