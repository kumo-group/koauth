package model

import (
	"encoding/json"

	"github.com/kumo-group/koauth/model/common"
)

type DefinitionInput struct {
	ID          uint            `json:"ID"`
	Revision    uint            `json:"revision"`
	Name        string          `json:"name"`
	Code        string          `json:"code"`
	Description string          `json:"description"`
	Schema      json.RawMessage `json:"schema" swaggertype:"array,object"`
	Options     json.RawMessage `json:"options" swaggertype:"object"`
}

type DefinitionSearch struct {
	Status string `json:"status" form:"status"`
	common.PageInfo
}

type IDRequest struct {
	ID uint `json:"ID" form:"ID"`
}

type RuntimeRequest struct {
	ID        uint `json:"ID" form:"ID" binding:"required"`
	VersionID uint `json:"versionID" form:"versionID"`
}

type RevisionRequest struct {
	ID       uint `json:"ID"`
	Revision uint `json:"revision"`
}

type ActivateVersionRequest struct {
	ID        uint `json:"ID"`
	VersionID uint `json:"versionID"`
}

type SubmissionInput struct {
	FormID    uint           `json:"formID"`
	VersionID uint           `json:"versionID"`
	Data      map[string]any `json:"data"`
}

type SubmissionSearch struct {
	FormID uint `json:"formID" form:"formID"`
	common.PageInfo
}

type SubmissionIDRequest struct {
	ID     uint `json:"ID" form:"ID"`
	FormID uint `json:"formID" form:"formID"`
}
