package model

import (
	"github.com/kumo-group/koauth/pkg/gorm"
	"gorm.io/datatypes"
)

const (
	START_NODE       = "start-node"       // 开始节点
	END_NODE         = "end-node"         // 结束节点(兼容老数据，默认视为成功结束)
	END_SUCCESS_NODE = "end-success-node" // 成功结束节点
	END_FAIL_NODE    = "end-fail-node"    // 失败结束节点
	EVENT_NODE       = "event-node"       // 事件节点
	HTTP_NODE        = "http-node"        // HTTP请求节点
	SCRIPT_NODE      = "script-node"      // 脚本节点
	DECISION_NODE    = "decision-node"    // 决策节点
	PARALLEL_NODE    = "parallel-node"    // 并行节点
	MERGE_NODE       = "merge-node"       // 合并节点
	//AUTO_NODE     = "auto-node"     // 自动节点
)

func IsSuccessEndNodeShape(shape string) bool {
	return shape == END_NODE || shape == END_SUCCESS_NODE
}

func IsFailEndNodeShape(shape string) bool {
	return shape == END_FAIL_NODE
}

func IsEndNodeShape(shape string) bool {
	return IsSuccessEndNodeShape(shape) || IsFailEndNodeShape(shape)
}

// Graph 表示流程图的结构，包括流程UUID，节点和边
type Graph struct {
	gorm.KMA_MODEL
	FlowUUID string `json:"flowUUID" form:"flowUUID" gorm:"column:flow_uuid;comment:流程uuid;"` //流程uuid
	Nodes    []Node `json:"nodes" form:"nodes" binding:"required"`                            //节点
	Edges    []Edge `json:"edges" form:"edges" binding:"required"`                            //边
}

// TableName 设置Graph的表名为"kma_flow_graph"
func (Graph) TableName() string {
	return "kma_flow_graph"
}

// NodeData 表示节点数据的结构，包括节点ID和名称
type NodeData struct {
	PID                uint           `gorm:"primarykey" json:"PID"` // 主键ID
	NodeID             string         `json:"nodeId" gorm:"column:node_id;comment:节点ID"`
	Name               string         `json:"name" gorm:"column:name;comment:名称"`
	Title              string         `json:"title" gorm:"column:title;comment:标题"`
	Description        string         `json:"description" gorm:"column:description;comment:描述"`
	Logic              string         `json:"logic" gorm:"column:logic;comment:逻辑"`
	AssigneeMode       string         `json:"assigneeMode" gorm:"column:assignee_mode;comment:办理人模式(start/fixed/initiator);default:start"`
	Assignee           datatypes.JSON `json:"assignee" gorm:"column:assignee;comment:办理人ID列表(兼容旧数据);type:text;" swaggertype:"array,number"`
	AssigneeScope      datatypes.JSON `json:"assigneeScope" gorm:"column:assignee_scope;comment:办理人来源配置JSON;type:text;" swaggertype:"object"`
	FormSchema         datatypes.JSON `json:"formSchema" gorm:"column:form_schema;comment:节点表单定义;type:text;" swaggertype:"object"`
	FormRef            datatypes.JSON `json:"formRef" gorm:"column:form_ref;comment:自定义表单发布版本引用;type:text;" swaggertype:"object"`
	HTTPConfig         datatypes.JSON `json:"httpConfig" gorm:"column:http_config;comment:HTTP节点配置;type:text;" swaggertype:"object"`
	ScriptConfig       datatypes.JSON `json:"scriptConfig" gorm:"column:script_config;comment:脚本节点配置;type:text;" swaggertype:"object"`
	AllowRollback      bool           `json:"allowRollback" gorm:"column:allow_rollback;comment:是否允许回退;type:bool;default:true"`
	SignMode           string         `json:"signMode" gorm:"column:sign_mode;size:20"`
	RequiredCount      int            `json:"requiredCount" gorm:"column:required_count"`
	RejectMode         string         `json:"rejectMode" gorm:"column:reject_mode;size:20"`
	RejectPolicy       string         `json:"rejectPolicy" gorm:"column:reject_policy;size:20"`
	RejectTargetNodeID string         `json:"rejectTargetNodeId" gorm:"column:reject_target_node_id;size:191"`
	AllowAddSign       bool           `json:"allowAddSign" gorm:"column:allow_add_sign;not null"`
	AllowTransfer      bool           `json:"allowTransfer" gorm:"column:allow_transfer;not null"`
	CCCanComment       bool           `json:"ccCanComment" gorm:"column:cc_can_comment;not null"`
	CCScope            datatypes.JSON `json:"ccScope" gorm:"column:cc_scope;type:text" swaggertype:"object"`
	TimeoutMinutes     int            `json:"timeoutMinutes" gorm:"column:timeout_minutes"`
}

// TableName 设置NodeData的表名为"kma_flow_graph_node_data"
func (NodeData) TableName() string {
	return "kma_flow_graph_node_data"
}

// Node 表示节点的结构，包括ID，流程UUID，位置，大小，属性，可见性，形状，端口，数据和ZIndex
type Node struct {
	PID      uint           `gorm:"primarykey" json:"PID"` // 主键ID
	ID       string         `json:"id" gorm:"column:id;comment:ID;"`
	GraphID  uint           `json:"graphId" gorm:"column:graph_id;comment:流程ID"`
	Position datatypes.JSON `json:"position" gorm:"column:position;comment:位置;" swaggertype:"object"`
	Size     datatypes.JSON `json:"size" gorm:"column:size;comment:大小;" swaggertype:"object"`
	Attrs    datatypes.JSON `json:"attrs" gorm:"column:attrs;comment:属性;" swaggertype:"object"`
	Visible  bool           `json:"visible" gorm:"column:visible;comment:可见性;type:bool;default:true"`
	Shape    string         `json:"shape" gorm:"column:shape;comment:形状"`
	Ports    datatypes.JSON `json:"ports" gorm:"column:ports;comment:端口;type:json" swaggertype:"object"`
	Data     NodeData       `json:"data" gorm:"foreignKey:NodeID;references:ID;"`
	ZIndex   int            `json:"zIndex" gorm:"column:z_index;comment:Z索引;type:int;default:0"`
}

// TableName 设置Node的表名为"kma_flow_graph_node"
func (Node) TableName() string {
	return "kma_flow_graph_node"
}

// EdgeEndpoint 表示边的端点的结构，包括边ID，单元格和端口
type EdgeEndpoint struct {
	PID    uint   `gorm:"primarykey" json:"PID"` // 主键ID
	EdgeID string `json:"edgeId" gorm:"column:edge_id;comment:边ID"`
	Cell   string `json:"cell" gorm:"column:cell;comment:单元格"`
	Port   string `json:"port" gorm:"column:port;comment:端口"`
}

type Source struct {
	EdgeEndpoint
}

type Target struct {
	EdgeEndpoint
}

// TableName 设置EdgeEndpoint的表名为"kma_flow_graph_edge_endpoint"
func (Source) TableName() string {
	return "kma_flow_graph_edge_source"
}

func (Target) TableName() string {
	return "kma_flow_graph_edge_target"
}

type EdgeData struct {
	PID         uint   `gorm:"primarykey" json:"PID"` // 主键ID
	EdgeID      string `json:"edgeId" gorm:"column:edge_id;comment:节点ID;"`
	Name        string `json:"name" gorm:"column:name;comment:名称"`
	Title       string `json:"title" gorm:"column:title;comment:标题"`
	Description string `json:"description" gorm:"column:description;comment:描述"`
	Logic       string `json:"logic" gorm:"column:logic;comment:逻辑"`
	Expression  string `json:"expression" gorm:"column:expression;comment:条件表达式"`
}

// TableName 设置NodeData的表名为"kma_flow_graph_node_data"
func (EdgeData) TableName() string {
	return "kma_flow_graph_edge_data"
}

// Edge 表示边的结构，包括流程UUID，形状，属性，ID，ZIndex，源和目标
type Edge struct {
	PID     uint           `gorm:"primarykey" json:"PID"` // 主键ID
	ID      string         `json:"id" gorm:"column:id;comment:ID"`
	GraphID uint           `json:"graphId" gorm:"column:graph_id;comment:流程ID"`
	Shape   string         `json:"shape" gorm:"column:shape;comment:形状"`
	Attrs   datatypes.JSON `json:"attrs" gorm:"column:attrs;comment:属性;type:json" swaggertype:"object"`
	ZIndex  int            `json:"zIndex" gorm:"column:z_index;comment:Z索引;type:int;default:0"`
	Data    EdgeData       `json:"data" gorm:"foreignKey:EdgeID;references:ID;"`
	Source  *Source        `json:"source" gorm:"foreignKey:EdgeID;references:ID;"`
	Target  *Target        `json:"target" gorm:"foreignKey:EdgeID;references:ID;"`
}

// TableName 设置Edge的表名为"kma_flow_graph_edge"
func (Edge) TableName() string {
	return "kma_flow_graph_edge"
}
