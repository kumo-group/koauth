package model

// AssigneeScope 办理人来源配置（运行时解析为 []uint 用户ID）
//
// type 取值：
//   - user: 指定具体用户，ids 为用户ID列表（与 NodeData.Assignee 等价，老数据兼容）
//   - department: 按部门，ids 为部门ID列表，该部门所有用户均为办理人
//   - position: 按岗位，ids 为岗位ID列表，担任这些岗位的用户均为办理人（岗位跨部门）
//   - role: 按角色，ids 为角色ID列表，拥有这些角色的用户均为办理人（含多角色）
//   - deptLeader: 部门负责人，ids 为部门ID列表，取这些部门的 leader_id
//   - initiator: 发起人本人，ids 不使用
//   - starterDept: 发起人同部门同事，ids 不使用
//   - starterDeptLeader: 发起人所在部门的负责人，ids 不使用
//   - starterDeptLeaderRecursive: 发起人部门负责人，若为空则沿祖级链向上查找直到非空，ids 不使用
type AssigneeScope struct {
	Type string `json:"type"`
	IDs  []uint `json:"ids,omitempty"`
}
