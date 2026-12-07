
## 1. 用户身份

Koauth 是 Kumo 生态统一用户身份中心。

用户通过邮箱注册，完成邮箱验证后进入待审核状态。审核通过后才能登录和使用 OAuth 服务。

### 1.1 用户状态

| 状态 | 值 | 行为 |
|---|---:|---|
| Pending | 1 | 待审核，禁止登录及授权 |
| Active | 2 | 正常用户 |
| Rejected | 3 | 审核拒绝，禁止登录 |
| Disabled | 4 | 已禁用，禁止登录 |

允许的状态转换：

| 原状态 | 操作 | 新状态 |
|---|---|---|
| Pending | approve | Active |
| Pending | reject | Rejected |
| Rejected | approve | Active |
| Active | disable | Disabled |
| Disabled | enable | Active |

所有状态变更必须记录审计日志。

用户状态发生变化时，必须使旧认证状态失效。

### 1.2 用户注册

注册必须使用邮箱和验证码。

注册流程：

1. 提交邮箱，申请注册验证码。
2. Koauth 发送邮箱验证码。
3. 用户提交邮箱、验证码、密码。
4. 验证验证码有效性。
5. 创建用户，初始状态为 Pending。
6. 密码使用 bcrypt 保存哈希。
7. 返回注册成功及待审核状态。

规则：

- 邮箱规范化后唯一。
- 验证码一次性使用。
- 验证码必须具有过期时间和尝试次数限制。
- 不保存明文验证码。
- 注册接口必须有发送频率和请求频率限制。
- Pending 用户不能登录。

### 1.3 用户资料

用户字段：

- `id`：UUID，永久稳定的用户标识。
- `email`：唯一邮箱。
- `email_verified_at`：邮箱验证时间。
- `password_hash`：密码哈希。
- `display_name`：显示名称。
- `avatar_url`：头像地址，可空。
- `phone`：手机号，可空。
- `status`：用户状态。
- `audit_remark`：最近一次审核意见。
- `audited_by`：审核管理员。
- `audited_at`：审核时间。
- `auth_version`：认证版本。
- `last_login_at`：最后登录时间。
- `created_at`、`updated_at`、`deleted_at`。

用户 UUID 不得使用邮箱代替。邮箱允许变更，UUID 不允许变更。

### 1.4 密码管理

- 密码使用 bcrypt 哈希。
- 登录时校验密码哈希。
- 修改密码必须验证当前密码。
- 重置密码必须通过邮箱验证码。
- 密码变更后递增 `auth_version`。
- 旧 Refresh Token 必须失效。

### 1.5 用户审核

审核操作：

```http
POST /api/oauth/user/audit
```

请求：

```json
{
  "user_id": "UUID",
  "action": "approve",
  "remark": "审核通过"
}
```

`action` 允许：

- `approve`
- `reject`

审核必须记录操作人、原状态、新状态、意见和操作时间。

用户审核由 kmadmin 后台管理员执行，不使用平台用户身份。

---

## 2. 应用管理

应用是 Koauth 授权的基本边界。

每个应用具有独立的应用标识。用户授权、权限定义和 Token Audience 均以应用为边界。

应用数据至少包含：

- `id`
- `app_key`
- `name`
- `description`
- `status`
- `created_at`
- `updated_at`

应用状态：

- Active：正常。
- Disabled：停用。

停用应用后，不允许继续签发面向该应用的新 Token。

OAuth Client 属于应用，用于标识 OAuth 客户端及其认证凭据。一个应用可以拥有多个 OAuth Client。

Client 必须配置：

- `client_id`
- `client_secret_hash`（仅机密客户端需要）
- `app_id`
- `redirect_uris`
- `grant_types`
- `status`

禁止使用明文保存 Client Secret。

---

## 3. 应用自定义权限

权限由应用自行定义，Koauth 不预定义业务权限。

例如：

```text
search:read
search:write
search:admin
```

其他应用可以定义：

```text
storage:read
storage:write
```

### 3.1 权限定义表

`ko_app_permission`

| 字段 | 说明 |
|---|---|
| id | 主键 |
| app_id | 所属应用 |
| code | 权限代码 |
| name | 权限名称 |
| description | 权限描述 |
| status | 启用或停用 |
| created_at | 创建时间 |
| updated_at | 更新时间 |

唯一约束：

```text
UNIQUE(app_id, code)
```

权限代码创建后不可修改。停用权限不得继续被新授权或新 Token 使用。

权限代码格式：

```regex
^[a-z][a-z0-9_-]*(?::[a-z][a-z0-9_-]*)+$
```

### 3.2 授权表达式

用户应用授权允许：

| 表达式 | 含义 |
|---|---|
| `search:read` | 精确权限 |
| `search:write` | 精确权限 |
| `search:*` | 当前命名空间下所有权限 |
| `*` | 当前应用全部权限 |

通配符只用于授权表达式，不作为权限定义注册。

`search:*` 匹配 `search:` 前缀下的已注册权限，不匹配其他应用权限，也不匹配 `search` 本身。

`*` 只能在当前应用上下文中解释，不能跨应用。

权限匹配规则：

1. 精确权限匹配。
2. 命名空间通配符匹配。
3. 应用全部权限匹配。
4. 没有匹配结果时拒绝访问。

v1 不支持 Deny。没有明确授权即拒绝。

### 3.3 权限扩展规则

应用新增权限后：

- 已有精确权限授权不会自动获得新权限。
- 已有 `namespace:*` 或 `*` 授权在下一次 Token 签发时可以匹配新增的权限。
- 已签发的旧 Token 不会自动增加新权限。
- 新 Token 必须重新计算有效权限。

Token 中只携带展开后的精确权限，不携带通配符。

---

## 4. 用户应用授权

授权以 `(user_id, app_id)` 为唯一关系。

### 4.1 授权表

`ko_user_app_grant`

| 字段 | 说明 |
|---|---|
| id | 主键 |
| user_id | 用户 UUID |
| app_id | 应用 ID |
| permissions | JSON 权限表达式数组 |
| attributes | JSON 应用自定义属性 |
| quota | JSON 配额 |
| status | Active / Revoked |
| expires_at | 授权到期时间，可空 |
| created_by | 操作人 |
| created_at | 创建时间 |
| updated_at | 更新时间 |

唯一约束：

```text
UNIQUE(user_id, app_id)
```

授权示例：

```json
{
  "permissions": [
    "search:read",
    "search:write"
  ],
  "attributes": {
    "region": ["us", "eu"],
    "index": ["public"]
  },
  "quota": {
    "requests": 10000
  },
  "expires_at": null
}
```

### 4.2 授权规则

- 用户必须存在且状态为 Active。
- 应用必须存在且状态为 Active。
- 精确权限必须属于当前应用并且已注册、启用。
- 通配符必须符合授权表达式规则。
- attributes 和 quota 由应用定义具体含义。
- Koauth 保存并传递 attributes 和 quota，不解释应用业务语义。
- 授权修改采用整份替换，不采用隐式追加。
- 撤销授权后不得继续签发新的访问 Token。

### 4.3 授权审计

`ko_user_app_grant_audit`

记录：

- user_id
- app_id
- action：grant / update / revoke
- before_data
- after_data
- operator_id
- created_at

审计记录只允许追加，不允许修改历史内容。

---

## 5. OAuth 2.0 / OIDC

### 5.1 支持范围

v1 支持：

- Authorization Code Grant。
- PKCE，使用 S256。
- OpenID Connect 基础身份认证。
- Access Token。
- Refresh Token。
- JWT RS256。
- JWKS 公钥发布。
- Token Introspection。
- Token Revocation。

禁止使用 Implicit Grant 和 Resource Owner Password Credentials Grant。

### 5.2 授权流程

授权入口：

```http
GET /oauth/authorize
```

必须验证：

- client_id 存在且启用。
- redirect_uri 与客户端登记值完全匹配。
- response_type 为 code。
- PKCE 参数有效。
- 用户登录状态有效。
- 用户状态为 Active。
- 用户对当前应用拥有请求的权限。
- scope 只允许请求当前应用已注册的权限。

用户确认授权后生成一次性授权码。

授权码必须绑定：

- 用户。
- OAuth Client。
- redirect_uri。
- 请求的 scope。
- PKCE challenge。
- 过期时间。

### 5.3 Token 接口

```http
POST /api/oauth/token
```

支持：

- authorization_code
- refresh_token

授权码必须一次性消费，并验证 Client、redirect_uri 和 PKCE verifier。

签发 Token 前重新检查：

- 用户状态。
- 应用状态。
- 授权状态。
- 授权有效期。
- 当前权限定义。

Access Token 示例：

```json
{
  "iss": "https://auth.example.com",
  "sub": "user-uuid",
  "aud": "search",
  "scope": "search:read search:write",
  "attributes": {
    "region": ["us", "eu"]
  },
  "quota": {
    "requests": 10000
  },
  "auth_version": 3,
  "iat": 0,
  "exp": 0,
  "jti": "token-uuid"
}
```

约束：

- `sub` 必须使用用户 UUID。
- `aud` 必须对应目标应用。
- `scope` 只能包含本次授权实际获得的精确权限。
- 不得把未注册权限或通配符原样写入 Token。
- Token 使用 RS256 签名。
- 私钥不得通过 JWKS 暴露。
- `iss`、`aud`、`exp` 必须验证。

### 5.4 Token 管理

接口：

```http
POST /api/oauth/introspect
POST /api/oauth/revoke
GET  /oauth/jwks
GET  /oauth/userinfo
```

Introspection 必须验证 Token 当前是否有效，并返回有效状态及授权信息。

Revocation 必须支持撤销 Refresh Token，并使对应授权会话不能继续刷新。

Access Token 采用短有效期，v1 默认 10 分钟。

Refresh Token 必须服务端保存哈希，支持轮换和撤销。

用户禁用、密码变更、应用授权撤销、应用停用时，必须阻止后续 Token 刷新及有效性检查通过。

纯离线 JWT 验签不能即时感知服务端授权变化。需要即时撤销保证的资源服务器必须使用 Introspection，或使用具有明确同步失效机制的授权版本缓存。

### 5.5 OIDC

实现：

- Discovery：`/.well-known/openid-configuration`
- JWKS：`/oauth/jwks`
- UserInfo：`/oauth/userinfo`
- ID Token。

ID Token 至少包含：

- iss
- sub
- aud
- iat
- exp

UserInfo 只返回协议允许且当前授权范围允许的用户信息。

---

## 6. API 规范

### 6.1 用户公开接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/oauth/user/register/code` | 发送注册验证码 |
| POST | `/api/oauth/user/register` | 注册 |
| POST | `/api/oauth/user/login` | 用户登录 |
| POST | `/api/oauth/user/password/reset/code` | 发送重置验证码 |
| POST | `/api/oauth/user/password/reset` | 重置密码 |

### 6.2 用户自身接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/oauth/user/me` | 当前用户 |
| PUT | `/api/oauth/user/me` | 修改个人资料 |
| PUT | `/api/oauth/user/me/password` | 修改密码 |
| POST | `/api/oauth/user/logout` | 退出登录 |

这些接口使用 Koauth 用户认证，不使用 kmadmin 的 SysUser 身份。

### 6.3 用户管理接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/oauth/user/list` | 用户列表 |
| GET | `/api/oauth/user/:id` | 用户详情 |
| POST | `/api/oauth/user/audit` | 审核 |
| POST | `/api/oauth/user/:id/disable` | 禁用 |
| POST | `/api/oauth/user/:id/enable` | 启用 |

由 kmadmin 管理员身份保护。

v1 不提供物理删除用户的 API。用户禁用和必要的软删除必须保留审计记录。

### 6.4 应用权限接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/oauth/app/permissions` | 注册权限 |
| GET | `/api/oauth/app/permissions` | 查询权限 |
| PUT | `/api/oauth/app/permissions/:code` | 修改名称和描述 |
| DELETE | `/api/oauth/app/permissions/:code` | 停用权限 |

调用者必须通过应用身份认证，服务端从凭证识别 app_id，不接受调用者自行指定 app_id。

### 6.5 用户授权接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/oauth/user/:id/grants` | 查询用户授权 |
| PUT | `/api/oauth/user/:id/grants/:app_id` | 设置应用授权 |
| DELETE | `/api/oauth/user/:id/grants/:app_id` | 撤销应用授权 |

由 kmadmin 管理员身份保护。

### 6.6 通用 API 规则

- JSON 请求和响应。
- 统一错误码。
- 参数校验失败返回明确字段错误。
- 列表接口支持分页。
- 所有管理操作记录操作者。
- 不返回密码哈希、验证码哈希、Client Secret 哈希和私钥。
- 所有时间使用 UTC 存储和传输。
- API 不得信任客户端传入的 user_id、app_id 或权限声明作为身份依据。

---

