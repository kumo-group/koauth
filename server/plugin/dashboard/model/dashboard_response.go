package model

import (
	"github.com/kumo-group/koauth/plugin/dataset/model"
)

type PanelResult struct {
	PanelID   uint                `json:"panelID"`
	ChartType string              `json:"chartType"`
	Chart     ChartConfig         `json:"chart"`
	Result    model.DatasetResult `json:"result"`
	Error     string              `json:"error,omitempty"`
}

type DashboardResult struct {
	DashboardID uint          `json:"dashboardID"`
	Results     []PanelResult `json:"results"`
}
