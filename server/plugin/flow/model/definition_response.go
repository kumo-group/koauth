package model

type FlowDefinitionPermissions struct {
	CanStart  bool `json:"canStart"`
	CanView   bool `json:"canView"`
	CanEdit   bool `json:"canEdit"`
	CanManage bool `json:"canManage"`
}

type FlowDefinitionDetail struct {
	Reflow      Flow                      `json:"reflow"`
	Permissions FlowDefinitionPermissions `json:"permissions"`
}

type FlowDefinitionListItem struct {
	Flow
	ActiveWorkCount     int64                     `json:"activeWorkCount"`
	CheckupErrorCount   int64                     `json:"checkupErrorCount"`
	CheckupWarningCount int64                     `json:"checkupWarningCount"`
	Permissions         FlowDefinitionPermissions `json:"permissions"`
}
