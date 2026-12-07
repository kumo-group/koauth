# KMA 流程中心插件（`flow`）

## 1. 能力概览

`flow` 是基于 kumo-admin 插件 v2 体系实现的流程定义、审批任务与运行治理插件。当前生产版能力包括：

- X6 流程画布、草稿与不可变发布版本
- 我的待办、已办、待阅和我发起的流程
- 或签、全员会签、比例会签与两种拒绝判定
- 终止、退回上一人工节点、退回发起人、退回指定上游节点四种驳回策略
- 前加签、后加签、转办、委托、撤回、催办和抄送留言
- 节点表单快照、实例累计属性与历史步骤回看
- HTTP/脚本自动节点安全边界
- 对象授权、实例 DataScope、服务端 `allowedActions`
- 任务超时提醒、自动同意、自动驳回
- Notify 发送/撤回协调、租约/CAS 与周期补偿
- 流程体检、运行配置、实例编号和业务对象防重复发起
- 五套已发布、已授权、可直接发起的默认流程

会签、抄送、加签、转办、委托和超时属于人工节点配置或运行时任务行为，不新增画布节点类型。

## 2. 注册与启动

插件通过 `init()` 自注册到 `server/utils/plugin/v2`。项目需要保留对 `server/plugin/flow` 的空导入，使 Go 链接器加载插件：

```go
import _ "github.com/kumo-group/koauth/plugin/flow"
```

注册时依次执行配置、API、菜单、字典、GORM 和路由初始化，然后启动：

- 运行配置版本轮询
- 任务通知发送/撤回补偿 Worker
- 任务超时动作 Worker

私有路由中间件顺序与主系统一致：

```text
JWTAuth -> MustChangePwdGuard -> CasbinHandler -> DataScope
```

## 3. 数据模型

| 表 | 职责 |
| --- | --- |
| `kma_flow` | 流程定义、草稿/发布版本指针与启用状态 |
| `kma_flow_graph*` | 当前草稿画布的节点、连线和配置 |
| `kma_flow_version` | 不可变发布快照、checksum 与发布审计 |
| `kma_flow_transition_example` | 实例、锁定版本、编号、业务绑定、乐观锁和归属字段 |
| `kma_flow_transition_example_step` | 节点轮次、签署聚合、历史表单快照与超时摘要 |
| `kma_flow_task` | 每个办理人/抄送人的独立任务、来源链、幂等键、通知与超时租约 |
| `kma_flow_grants` | 流程与角色的对象授权 |
| `kma_flow_configs` | 单行运行配置与乐观锁版本 |
| `kma_flow_delegations` | 本人委托规则及生效时间范围 |
| `kma_flow_serial_sequences` | 数据库原子实例流水号 |

`kma_flow_task` 不带 `created_by` 或 `dept_id`。个人任务接口固定按当前用户的 `assignee_id` 查询；管理视角通过父实例执行对象授权和 DataScope。

任务唯一性由确定性 SHA-256 `task_key` 保证。`round` 区分回退轮次，`operation_key` 区分转办、加签和委托等业务操作；`(step_id, assignee_id)` 仅为普通查询索引。

## 4. 权限模型

Flow 同时执行四层校验：

1. 菜单权限决定页面是否可见。
2. Casbin API 权限决定接口是否可调用。
3. `kma_flow_grants` 决定当前角色能否操作具体流程对象。
4. DataScope 只约束流程实例的管理视角。

对象授权含义：

| 权限 | 能力 |
| --- | --- |
| `can_start` | 在发起目录查看并发起该流程 |
| `can_view` | 管理视角查看本人数据范围内的实例 |
| `can_edit` | 编辑基本信息和草稿，自动包含 `can_view` |
| `can_manage` | 发布、授权、启停、删除和终止，自动包含全部权限 |

角色 `888` 和 system context 具有完整权限。普通参与者查看本人发起、办理或抄送的实例不依赖 `can_view`，但不会因此获得管理视角。

详情和列表返回服务端计算的 `allowedActions`。前端只负责渲染，Service 会在每次提交时重新校验任务状态、身份、按钮语义和对象授权。

## 5. 节点与人工任务

画布继续使用开始、人工、决策、并行、合并、HTTP、脚本和结束类节点。人工节点生产配置包括：

- `signMode`: `any` / `all` / `ratio`
- `requiredCount`: 比例会签通过票数
- `rejectMode`: `any` / `impossible`
- `rejectPolicy`: `terminate` / `to_prev` / `to_start` / `to_node`
- `rejectTargetNodeId`: `to_node` 对应的上游人工节点 ID，发布后写入步骤快照
- `allowAddSign` / `allowTransfer`
- `timeoutMinutes`
- `ccScope` / `ccCanComment`
- 固定用户、部门、岗位、角色、部门负责人和发起人相关办理人来源
- 表单中心发布版本或内联 Schema

发布前会校验图连通性、容量、办理人与抄送人、比例票数、表单版本和自动节点安全配置。校验失败不会生成发布版本。

未选择抄送人时，`ccScope` 为空或设计器默认值 `{type:"user",ids:[]}` 都视为“不抄送”：不参与发布校验，运行时也不会生成抄送任务。只有在明确选择固定用户、部门、岗位或角色等来源后才校验接收人是否可解析。

## 6. 菜单与页面

一级菜单“流程中心”包含：

| 菜单名 | 路由 | 页面 |
| --- | --- | --- |
| 我的待办 | `/flowCenter/todo` | 四个任务 Tab、办理和委托入口 |
| 发起流程 | `/flowCenter/start` | 当前角色可发起的已发布流程 |
| 流程实例 | `/flowCenter/work` | 与我相关/管理视角 |
| 流程定义 | `/flowCenter/definition` | 定义、版本、设计和授权 |
| 流程体检 | `/flowCenter/checkup` | 定义问题与运行问题 |
| 运行配置 | `/flowCenter/config` | 容量、安全、超时、补偿和编号 |

隐藏路由包括实例详情、定义详情、全屏设计器和委托设置。旧 `flow`、`flowSetting`、`flowTest`、`flowTestList` 页面只做兼容跳转。

## 7. API 分组

所有路径省略系统 `RouterPrefix`：

- `/flow/task/*`: 待办、已办、待阅、角标、抢占、办理、转办、加签、已阅和留言
- `/flow/work/*`: 可发起目录、发起、实例列表/详情/时间轴、撤回、终止和催办
- `/flow/version/*`: 发布、版本列表、回滚为新草稿和启停
- `/flow/grant/*`: 获取与保存对象授权
- `/flow/delegation/*`: 本人委托规则 CRUD
- `/flow/checkup/*`: 定义/运行体检和通知重试
- `/flow/config/*`: 获取与乐观锁更新运行配置
- `/flow/createFlow` 等定义/画布接口：创建、更新、删除、查询和保存草稿

完整字段契约见 `aiDoc/frontend-backend/flow-production-contract.md`，Swagger 注释以实际绑定和响应类型为准。

## 8. 运行配置默认值

| 配置 | 默认值 | 说明 |
| --- | ---: | --- |
| `maxNodesPerGraph` | 200 | 单图节点上限 |
| `maxParallelBranches` | 20 | 单并行节点分支上限 |
| `maxActiveWorksPerUser` | 50 | 单用户活动实例上限 |
| `maxGrantsPerFlow` | 100 | 单流程授权上限 |
| `scriptNodeEnabled` | `false` | 脚本节点默认禁用 |
| `scriptTimeout` | 10 秒 | runner 必须为绝对路径白名单 |
| `httpNodeTimeout` | 10 秒 | Host 必须在白名单内 |
| `httpDenyPrivateNetwork` | `true` | 拒绝内网、回环和非公网目标 |
| `remindIntervalMinutes` | 240 | 催办最小间隔 |
| `taskExpireAction` | `remind` | `remind` / `auto_approve` / `auto_reject` |
| `timeoutWorkerEnabled` | `true` | 是否扫描并执行任务超时策略 |
| `notifyCompensationEnabled` | `true` | 是否扫描通知补偿任务 |
| `notifyScanIntervalSeconds` | 30 | 通知/超时 Worker 兜底扫描周期，范围 30-3600 秒 |
| `notifyBatchSize` | 100 | 单批任务数 |
| `notifyMaxAttempts` | 10 | 最大补偿次数 |
| `notifyLeaseSeconds` | 60 | Worker 租约时间 |
| `serialPrefix` | `FLOW` | 实例编号前缀 |
| `serialDateFormat` | `yyyyMMdd` | 编号日期格式 |
| `serialDigits` | 5 | 流水位数 |
| `preventDuplicateBiz` | `true` | 拦截同一业务对象重复活动实例 |

脚本开关、允许内网和自动审批/驳回属于危险配置，页面保存时要求二次确认。HTTP 请求会禁用环境代理、校验 DNS 全部解析结果，并固定连接到已验证的公网地址。

## 9. 通知与周期补偿

Flow 不创建消息或投递表，统一调用 `notify`：

- `flow_task_assigned`
- `flow_task_urged`
- `flow_cc_received`
- `flow_work_finished`
- `flow_work_rejected`

业务事务只更新 task 的通知协调状态。提交后立即尝试发送/撤回，失败后由低频兜底 Worker 使用 `Count -> Find(batch)`、租约和 CAS 补偿。通知补偿与任务超时扫描均至少间隔 30 秒，达到最大次数后状态变为 `failed`，可在流程体检中查看并由管理员重置。两个 Worker 均可在运行配置页独立停用；停用后保留待处理状态，但不再扫描任务表。

空队列、初始化、默认流程播种和存量 backfill 都把“查不到”视为正常分支，使用 `Count` 判断，不使用 `First` 产生 `record not found` 日志。

## 10. 默认流程

首次安装会按固定 UUID 幂等补齐并发布：

- `builtin.leave`: 请假审批
- `builtin.expense`: 费用报销
- `builtin.purchase`: 采购申请
- `builtin.contract`: 合同审批
- `builtin.payment`: 付款审批

提交节点由发起人办理，审批/确认节点由发起时逐节点指定。五套流程分别包含 2/3/4/4/4 个业务审批阶段，节点使用错层布局、业务说明、处理时限与 `to_node` 指定回退目标；设计器和版本快照会显示红色虚线回退关系。角色 `888` 获得完整对象授权。

其中两套流程用于演示并行会签，发起时在对应节点选择多名办理人即可生成并行任务：

- `builtin.expense` 的「财务会签（全员通过）」使用 `signMode=all`：全部办理人通过后才进入出纳确认；
- `builtin.purchase` 的「采购审核（任一通过）」使用 `signMode=any`：任一办理人通过即可进入采购确认。

两个节点均为 `rejectMode=any`，任意一名办理人驳回即驳回。存量默认流程中仍完整保持旧标题、说明和审批策略的对应节点会自动升级并发布一次新版本；运营已自定义标题、说明、签署模式或拒绝判定的节点不会被覆盖。

仍保持旧官方直线结构的内置流程会整体升级并发布一次新版本；节点、表单、连线或布局已被用户调整的流程不会被模板覆盖。历史版本、在途实例、对象授权和流程基本信息始终保留，重复启动不会继续生成版本。

## 11. 升级与兼容

升级会 AutoMigrate 新表/字段、幂等回填存量 task 和实例归属，并保留 `flow_version_id=0` 的旧实例兼容分支。无办理人的旧人工节点升级后不再允许任意登录用户办理，应先运行“流程体检”并修复。

旧 `/flow/startTransitionExample`、`/flow/getTransitionExampleStep`、`/flow/getTransitionExampleList`、`/flow/transitionExampleNext`、`/flow/transitionExampleRollback` 兼容 API 已删除，对应路由、处理器、权限目录记录和前端未使用的 `transition.js` 一并移除；存量数据库启动时会清理这些接口的目录记录、直接授权、权限组成员与 Casbin 策略。旧页面仍保留为兼容跳转，但不再调用上述接口。

## 12. 验证

后端：

```powershell
cd server
go test ./plugin/flow/... ./plugin/notify/... -count=1
```

前端：

```powershell
cd web
node --test src/plugin/flow/utils/production-pages.test.js
npm run build -- --logLevel silent
```

测试证据见 `docs/flow-production-upgrade.tdd.md`。
