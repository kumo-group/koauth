# 权限组与角色混合授权契约

本文记录已实现的系统权限契约。入口为「权限管理 → 权限组」及角色管理的统一权限抽屉。后端沿用当前角色的 Casbin、菜单与按钮有效结果；权限组不改变用户多角色切换、角色树管理范围或数据范围。

代码路径均以仓库根目录为基准。请求/响应类型位于 `server/model/system/request/sys_permission_group.go`、`server/model/system/response/sys_permission_group.go`；14 个新路由统一注册于 `server/router/system/sys_permission_group.go`。

## 传输约定与 14 个新接口

所有新接口位于主系统私有路由组，沿用 JWT、强制改密、Casbin、DataScope 链。下表路径不含配置的 RouterPrefix。请求为 JSON；成功使用 `{ "code": 0, "data": ..., "msg": "..." }`，业务失败通常仍为 HTTP 200、`code: 7`，不能只依据 HTTP 状态判断保存成功。

| 方法 | 路径 | 请求 | 成功 data |
| --- | --- | --- | --- |
| POST | `/permissionGroup/list` | `PermissionGroupSearch` | `{ page, pageSize, total, list: PermissionGroupDetail[] }` |
| POST | `/permissionGroup/get` | `{ ID }` | `PermissionGroupDetail` |
| POST | `/permissionGroup/create` | `PermissionGroupSave`，ID 为 0 或省略 | `PermissionGroupDetail` |
| PUT | `/permissionGroup/update` | `PermissionGroupSave`，含完整预览版本 | `PermissionGroupDetail` |
| POST | `/permissionGroup/preview` | `PermissionGroupSave` | `PermissionGroupPreview` |
| POST | `/permissionGroup/copy` | `{ ID, name, code, description }` | 新 `PermissionGroupDetail` |
| DELETE | `/permissionGroup/delete` | `{ ID, revision, bindingRevision }` | 空对象与成功消息 |
| POST | `/permissionGroup/references` | `{ ID }` | `[{ authorityId, authorityName }]` |
| POST | `/permissionGroup/retry` | `{ ID }` | 空对象与成功消息 |
| POST | `/authorityPermission/catalog` | 空对象或空请求体 | `PermissionCatalog` |
| POST | `/authorityPermission/get` | `{ authorityId }` | `AuthorityPermissionConfig` |
| POST | `/authorityPermission/preview` | `AuthorityPermissionSave` | `AuthorityPermissionConfig` |
| PUT | `/authorityPermission/save` | `AuthorityPermissionSave` | `AuthorityPermissionConfig` |
| POST | `/authorityPermission/retry` | `{ authorityId }` | 空对象与成功消息 |

列表搜索字段为 `page`、`pageSize`、`keyword`、`name`、`code`、`enabled`。`keyword` 对名称或编码做模糊匹配；`enabled` 省略表示不过滤。HTTP 列表默认每页 10，最大 100。请求和返回中的 ID、版本为 JSON number；`resourceRevision` 为 string。组 ID 的键是大写 `ID`。

组复制接口复制当时读取的定义、成员、启用状态与排序，不复制角色引用。需要修改副本资源的前端复制编辑流程可以提交 create，由 create 完整校验新定义。

## 资源与角色保存

以下 ID、路径、版本均为合成示例。`resourceRevision` 必须替换为前端实际展示目录的返回值，示例字符串不能直接提交。

`PermissionResources`：

```json
{
  "apiIds": [101],
  "menuIds": [202],
  "buttonIds": [301],
  "legacyApis": [{ "path": "/legacy/example/:id", "method": "GET" }]
}
```

API、菜单、按钮引用各自稳定 ID，不接受 0、已删除或不存在的资源。组只允许已登记 API 的 `apiIds`，不能包含 `legacyApis`。角色的历史直接策略可以保留 `legacyApis`，但不能借此新增未经登记的任意路径。

角色统一保存/预览请求：

```json
{
  "authorityId": 123,
  "permissionGroupIds": [11, 12],
  "direct": {
    "apiIds": [101],
    "menuIds": [202],
    "buttonIds": [301],
    "legacyApis": []
  },
  "defaultRouter": "examplePage",
  "revision": 7,
  "groupRevisions": [
    { "groupId": 11, "revision": 3 },
    { "groupId": 12, "revision": 2 }
  ],
  "resourceRevision": "<catalog.resourceRevision>"
}
```

`direct` 只表示单独授权，`permissionGroupIds` 只表示组绑定。客户端不提交有效并集。`groupRevisions` 包含所有选中组，包括已绑定的禁用组；禁用组保留绑定但不参与并集，不能新绑定禁用组。

历史直接规则的表达具有区别：

| direct.legacyApis | 保存行为 |
| --- | --- |
| 省略或 `null` | 保留该角色现有历史直接规则，兼容无法表达历史规则的旧调用方 |
| `[]` | 显式清空历史直接规则 |
| 非空数组 | 以数组替换历史直接规则；每项必须已经属于该角色现有历史来源 |

此区别不应用到 `apiIds`、`menuIds`、`buttonIds`：它们是直接来源的完整目标集合。历史路径后来获得 API 目录记录时，有效结果和来源说明按相同 API 合并，原历史来源仍保留，不会自动固化成直接 `apiIds`。

角色配置返回字段：

| 字段 | 类型与语义 |
| --- | --- |
| `authorityId` | 角色 ID |
| `direct` | 原始直接资源来源，含历史规则 |
| `permissionGroupIds` | 完整绑定集合，保留禁用组 |
| `permissionGroups` | 绑定组的详情与状态 |
| `effective` | `{ apiIds, apis: [{ path, method }], menuIds, buttonIds }`，去重后的有效并集 |
| `sources` | `map<string, PermissionSource[]>`，资源的全部来源解释 |
| `revision` | 角色权限版本 |
| `groupRevisions` | 当前绑定组的定义版本 |
| `resourceRevision` | 服务端本次解析的目录语义快照 |
| `defaultRouter` | 有效首页；无可进入内部页面时为空字符串 |
| `defaultRouterValid`、`warnings` | 预览中的首页检查结果与提示 |
| `syncPending`、`syncStatus`、`error?` | 发布/审计确认状态 |

来源键为 `api:101`、`menu:202`、`button:301`；历史 API 另用 `api:GET /legacy/example/:id`。来源项形如 `{ "type": "group", "groupId": 11, "name": "示例组" }`。`type` 为 `direct`、`group` 或 `derived`，派生项带 `reason`，例如按钮所属菜单或子菜单所需父目录。API ID 与历史 tuple 同义时说明可能提供两个键别名；前端合并并去重来源。

按钮会带入所属菜单，子菜单会补齐祖先目录。这只补导航依赖，不自动授予同级或子树菜单、按钮、API。菜单与按钮不推断业务 API。Preview 可以返回无效首页及最终集合供用户重新选择；Save 会拒绝有可进入页面却首页失效的草稿。没有可进入内部叶子页面时清空首页。角色切换同样按单独授权与已绑定且启用组的有效并集校验首页，包含按钮派生菜单；不要求首页重复配置为单独授权。无可进入内部页面的角色允许切换，由前端展示无权限页。用户角色绑定或权限查询失败时终止切换。

## 组保存与影响预览

`PermissionGroupSave`：

```json
{
  "ID": 11,
  "name": "示例维护组",
  "code": "example-maintain",
  "description": "组合查看与维护资源",
  "enabled": true,
  "sort": 1,
  "resources": {
    "apiIds": [101],
    "menuIds": [202],
    "buttonIds": [301],
    "legacyApis": []
  },
  "revision": 3,
  "bindingRevision": 5,
  "roleRevisions": [{ "authorityId": 123, "revision": 7 }],
  "resourceRevision": "<catalog.resourceRevision>"
}
```

启用组至少包含一个有效资源。名称必填且最多 100 字节，编码最多 100 字节、以字母开头并仅含字母、数字、下划线、连字符；说明最多 1000 字节。编码唯一，包括尚未释放的软删记录。

`PermissionGroupDetail` 展平返回 `ID`、`name`、`code`、`description`、`enabled`、`sort`、`revision`、`bindingRevision` 与标准创建/更新时间，另含 `resources`、`counts: { apis, menus, buttons }`、`authorityCount`、同步状态。counts 是组显式成员数，不是角色展开后的菜单依赖数。

组预览返回：

```json
{
  "group": { "ID": 11, "revision": 4, "bindingRevision": 5 },
  "roles": [
    {
      "authorityId": 123,
      "authorityName": "示例角色",
      "revision": 7,
      "added": { "apiIds": [102], "menuIds": [], "buttonIds": [], "legacyApis": [] },
      "removed": { "apiIds": [101], "menuIds": [], "buttonIds": [], "legacyApis": [] },
      "defaultRouterValid": true,
      "warnings": []
    }
  ],
  "revision": 3,
  "bindingRevision": 5,
  "resourceRevision": "<catalog.resourceRevision>"
}
```

示例 group 省略其他详情字段；实际返回完整 `PermissionGroupDetail`。其中 group.revision 是拟保存的新版本，顶层 revision 是提交所依据的旧版本。正式 Update 保持原草稿 revision，不能把拟保存的新版本回填成请求版本。由 `roles[].authorityId/revision` 生成 `roleRevisions`；Update 要求完整匹配当时全部引用角色，重复、缺失、增加、版本不符均拒绝。Preview 不要求旧 `roleRevisions` 匹配，而是返回最新影响快照。

组禁用/启用同样必须预览；修改后重算所有引用角色，直接来源和其他组来源继续保留。任何引用角色首页将失效时 Update 拒绝，先调整该角色首页。引用中的组不能删除；任意组（包括禁用组）引用的 API、菜单、按钮也不能删除。

## 目录快照与并发检查

`PermissionCatalog` 为 `{ resourceRevision, apis, menus }`；apis 是带 ID、path、method、description、apiGroup 的 API 定义，menus 是带 menuBtn 的菜单树。在严格授权模式下目录仅展示可授予资源。

resourceRevision 是 `v1:` 加 SHA-256，按稳定 ID 排序后覆盖下列字段：

- API：ID、path、method。
- 菜单：ID、parentId、path、name、component、hidden。
- 按钮：ID、所属菜单 ID、name。

它覆盖全局目录语义，API 描述/API 分类等纯说明变化不改变 hash。后端从同一索引生成返回目录与 hash，并复核避免并发读到混代目录。

前端每次 Preview/Create/Update/Save 必须发送**实际展示的 catalog.resourceRevision**。Role Get 或另一次 Preview 返回的较新 hash 不能替换旧目录的 hash。目录失效时显式重新读取目录和配置，再由用户检查草稿。这样连尚未持有某 API 的新目标角色也不能用旧 ID 草稿授予后来改名的方法或路径。

并发检查分别覆盖：角色 revision、组定义 revision、组引用集合 bindingRevision、受影响角色 roleRevisions、目录 resourceRevision。角色直接来源/首页修改会让组的旧影响预览失效；稳定 API、菜单、按钮语义变化也会提升相关组定义版本。数据库单行 mutation lock 串行化不同实例的权限与资源元数据写事务。

## 原有写入口与反向授权

旧角色 API、菜单、按钮写入口转为修改直接来源后重算有效结果。既有运行读取（Casbin 路径、角色菜单、动态路由 btns）继续返回有效并集。业务页面仍使用 `useBtnAuth`，不能把这些有效结果直接当成直接来源再保存。

反向入口沿用 `GET /api/getApiRoles`、`POST /api/setApiRoles`、`GET /menu/getMenuRoles`、`POST /menu/setMenuRoles`。读取返回：

```json
{
  "directAuthorityIds": [123],
  "effectiveAuthorityIds": [123, 124],
  "authorityIds": [123, 124],
  "sources": { "124": [{ "type": "group", "groupId": 11, "name": "示例组" }] },
  "revisions": [{ "authorityId": 123, "revision": 7 }, { "authorityId": 124, "revision": 8 }],
  "resourceRevision": "<反向读取返回的hash>"
}
```

`authorityIds` 是有效角色集合的兼容别名；checkbox 只能回填 directAuthorityIds。菜单响应还含 `defaultRouterAuthorityIds`。revisions 提供可管理角色版本，以便新增勾选也带快照。保存分别提交 `{ path, method, authorityIds, revisions, resourceRevision }` 或 `{ menuId, authorityIds, revisions, resourceRevision }`；hash 使用该弹窗实际反向读取响应，HTTP 层要求非空。取消直接分配不会移除组授权。

新建角色、角色复制、资源身份更新、批量/同步删除、初始化补权都接入来源服务。复制角色复制直接来源与组绑定。迁移按角色标记幂等回填，保留无 API 目录记录的旧 tuple，不重写初始有效集合，不把后续组展开结果再次固化为直接来源。初始化补权使用持久一次性 seed 标记，重启不会恢复管理员主动撤销的授权。权限组管理菜单已存在而 seed 标记缺失的旧库，仅补建标记并保留现有授权；首次创建该功能菜单时才为 888 执行默认补权。

## 发布、审计与重试

来源、三类有效结果和版本在一个数据库事务中提交。Group Update/disable/enable 在同一事务向 `SysOperationRecord` 写结构化 before、after、实际角色差异、actorAuthorityId 和可获得的 context UserID；审计写失败与授权一并回滚。Body 不采集请求头或 token。Resp 保存发布结果；已被后续组版本覆盖的未发布快照记为 superseded，而不误称旧快照已发布。

| API 字段/状态 | 含义与处理 |
| --- | --- |
| `syncPending: false`, `syncStatus: "synced"` | 本次来源已保存并完成所需发布/确认 |
| `syncPending: true`, `syncStatus: "pending"` | 数据库已提交、策略发布失败；受影响角色守卫阻断旧 allow，重试发布 |
| `syncPending: true`, `syncStatus: "audit_pending"` | 授权已提交，但发布审计确认尚未完成；重试确认，不重新提交旧定义 |

`syncPending` 是布尔字段；实际枚举没有 `sync_pending` 字符串。pending 或 audit_pending 时 Save/Update 使用 `code: 7` 并保留已提交的完整 config/detail、新版本、error。部分旧兼容入口返回 `{ saved: true, pending: true }`。不能把它当成未保存，再次提交过期草稿。

角色页面调用 `/authorityPermission/retry`；组页面调用 `/permissionGroup/retry` 后再 Get。重试不改来源，不增加权限版本，可重复执行。既有公开 `/api/freshCasbin` 恢复已提交策略时也完成待确认审计；不能用于配置新来源。每次鉴权读取共享数据库角色版本，落后实例重载策略且清除缓存，失败则拒绝，不等待缓存 TTL。

## 版本头与前端撤权清理

私有请求成功或被权限中间件拒绝时，在数据库版本可读取的情况下返回 `x-permission-version`。它是请求进入 Casbin 鉴权时读到的当前 token 角色数据库版本，以十进制字符串传输；保存自身权限的请求头可能仍是保存前版本。目录 hash resourceRevision 是另一种快照。跨域响应须暴露该版本头供浏览器读取。

拒绝响应 data 区分原因：

- `{ permissionDenied: true }`：实际权限不足。
- `{ permissionDenied: true, syncPending: true }`：策略待发布，暂时拒绝。
- `{ permissionDenied: false }`：数据库/权限校验暂不可用，不宣称已撤权。

前端按角色保存版本基线，忽略另一角色和晚到的旧版本响应；保存成功还通过 permissions-saved 事件强制重载受影响的当前角色。重载串行合并，读取用户信息与菜单，移除旧动态路由并重建按钮状态。重载成功后重入仍可访问页面，或进入有效首页、首个可进入页面、NoPermission。

如果连菜单读取 API 都已被真正撤销，清理旧动态路由、菜单索引、按钮映射、keep-alive、顶部/侧边菜单，重置失效首页并进入 NoPermission。策略待同步、网络/数据库错误不按撤权清空界面；保留失败提示，等待下一次外部响应或人工重载重试，避免刷新请求内部自旋。

相关实现：`web/src/permission.js`、`web/src/utils/permissionVersion.js`、`web/src/utils/permissionResources.js`、`web/src/utils/request.js`。验证记录见 [docs/testing/permission-groups.md](/docs/testing/permission-groups.md)。
