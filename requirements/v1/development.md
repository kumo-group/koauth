

## 1. 工程约束

Koauth 必须作为 kmadmin 插件开发。

禁止：

- 修改 kmadmin 核心代码来实现 Koauth 业务。
- 复制 kmadmin 建立独立后台。
- 使用 kmadmin `SysUser` 存储 Kumo 平台用户。
- 绕过插件注册机制直接修改宿主启动流程。
- 自行引入另一套后台管理框架。

插件必须遵循当前 kmadmin 分支的实际插件接口和目录规范。

开发前阅读并遵循：

- `aiDoc/modules/plugin-development.md`
- `aiDoc/examples/plugin/full-plugin-example.md`
- `aiDoc/examples/backend/plugin-go-example.md`
- `aiDoc/frontend-backend/plugin-sub-plugin-installation.md`

以当前分支实际可编译代码为准，不照搬与当前源码不一致的旧模板路径。

## 2. 代码组织

建议目录：

```text
server/plugin/koauth/
├── api/
│   ├── enter.go
│   ├── user.go
│   ├── app.go
│   ├── grant.go
│   └── oauth.go
├── config/
├── initialize/
│   ├── router.go
│   └── database.go
├── model/
│   ├── user.go
│   ├── email_code.go
│   ├── user_audit.go
│   ├── app.go
│   ├── app_permission.go
│   ├── user_app_grant.go
│   ├── grant_audit.go
│   ├── oauth_client.go
│   ├── authorization_code.go
│   ├── refresh_token.go
│   └── session.go
├── router/
│   ├── user.go
│   ├── app.go
│   ├── grant.go
│   └── oauth.go
├── service/
│   ├── user.go
│   ├── email.go
│   ├── permission.go
│   ├── grant.go
│   ├── oauth.go
│   └── token.go
└── plugin.go
```

允许根据 kmadmin 插件模板调整文件位置，但不得混淆 API、Router、Service 和 Model 的职责。

## 3. 分层职责

### API

- 解析 HTTP 请求。
- 参数校验。
- 调用 Service。
- 统一响应。

不得在 API 层直接实现授权业务或数据库事务。

### Router

- 注册路由。
- 配置公开、用户认证、管理员认证和应用认证中间件。
- 不实现业务逻辑。

### Service

- 实现用户生命周期。
- 实现权限注册和匹配。
- 实现用户应用授权。
- 实现 OAuth 流程。
- 管理事务和业务错误。

### Model

- 定义数据库模型。
- 定义索引和关联。
- 不承担 HTTP 和 OAuth 流程逻辑。

## 4. 数据库规范

- 所有表使用统一命名规则 `ko_` 前缀。
- 所有表必须有明确主键。
- 唯一约束和查询索引必须显式定义。
- 外键关系应保持数据一致性；如宿主数据库迁移策略不支持物理外键，必须通过事务和应用层约束保证一致性。
- UUID 作为用户稳定标识。
- 权限和属性 JSON 字段必须通过统一序列化结构读写。
- 时间字段统一 UTC。
- 审计记录只追加。
- 用户、应用、权限和授权不得因物理删除导致历史审计丢失。
- 数据库迁移必须可重复执行或明确检测迁移版本。

核心表：

```text
ko_user
ko_email_code
ko_user_audit
ko_app
ko_app_permission
ko_user_app_grant
ko_user_app_grant_audit
ko_oauth_client
ko_authorization_code
ko_refresh_token
ko_session
```

## 5. 权限实现规范

必须实现统一权限服务：

```go
type PermissionService interface {
    Register(ctx context.Context, appID uint64, permission Permission) error
    List(ctx context.Context, appID uint64) ([]Permission, error)
    ValidateGrant(ctx context.Context, appID uint64, permissions []string) error
    Resolve(ctx context.Context, appID uint64, permissions []string) ([]string, error)
    HasPermission(granted []string, requested string) bool
}
```

要求：

- 所有权限操作必须绑定 app_id。
- 精确权限必须存在且启用。
- 通配符只允许出现在授权表达式中。
- `Resolve` 将通配符展开为当前已注册的精确权限。
- 输出权限必须去重并稳定排序。
- 未注册、已停用或跨应用权限必须拒绝。
- 不允许在不同模块中复制实现权限匹配逻辑。

## 6. Token 实现规范

- JWT 使用 RS256。
- 私钥通过安全配置或密钥管理机制加载。
- 禁止将私钥提交到 Git。
- JWKS 仅暴露公钥。
- 支持 `kid` 和密钥轮换。
- Refresh Token 使用高熵随机值。
- Refresh Token 数据库存储哈希，不存明文。
- Refresh Token 使用轮换机制。
- Authorization Code 一次性消费。
- 所有 Token 必须有有效期。
- Token 签发前必须重新读取有效用户状态和授权状态。
- Introspection 必须能够检查服务端撤销状态。

## 7. 认证中间件

必须区分三种身份：

| 身份 | 用途 |
|---|---|
| kmadmin 管理员 | 用户审核、用户禁用、授权管理 |
| Koauth 用户 | 个人资料、用户会话、OAuth 授权 |
| OAuth 应用 | 注册自身权限、应用级 API |

不得将三种身份混用。

应用资源服务器必须验证 Token 的签名、iss、aud、exp，并根据 scope 检查具体操作权限。

## 8. 错误处理

统一错误响应：

```json
{
  "code": "permission_denied",
  "message": "Permission denied",
  "details": null
}
```

至少定义：

```text
invalid_request
invalid_credentials
email_code_invalid
email_code_expired
user_pending
user_rejected
user_disabled
permission_denied
app_disabled
grant_expired
invalid_client
invalid_grant
invalid_scope
token_expired
token_revoked
internal_error
```

错误信息不得泄漏密码是否正确、验证码内容、密钥或其他敏感信息。

OAuth 协议端点应按 OAuth 2.0 规范返回相应错误结构，不直接套用普通业务 JSON 响应。

## 9. 测试规范

每个 Service 必须有单元测试。

必须覆盖：

- 用户状态转换。
- 邮箱验证码过期、错误次数及重复使用。
- 权限精确匹配。
- 命名空间通配符匹配。
- 应用全部权限匹配。
- 跨应用权限隔离。
- 权限停用。
- 授权替换和撤销。
- 授权过期。
- PKCE。
- Authorization Code 重复兑换。
- Refresh Token 轮换。
- Token 撤销。
- 用户禁用后的 Token 有效性。
- 并发授权更新和一次性凭证消费。

涉及数据库状态的测试必须使用实际测试数据库或隔离测试实例，不得只使用 Mock 证明事务和唯一约束正确。

## 10. 开发流程

按以下顺序实施：

1. 插件入口、配置、路由及数据库迁移。
2. 用户注册、验证码、登录和状态管理。
3. 用户审核、资料、密码管理和审计。
4. 应用及 OAuth Client 管理。
5. 应用权限注册和权限匹配。
6. 用户应用授权和授权审计。
7. Authorization Code + PKCE。
8. JWT、JWKS、Refresh Token。
9. Introspection、Revocation、UserInfo、OIDC Discovery。
10. 集成测试、安全测试和部署验证。

每个阶段必须先通过对应测试，再进入下一阶段。

## 11. 代码提交要求

- Go 代码必须通过 `gofmt`。
- 必须通过 `go test`。
- 不允许提交未使用代码、临时调试代码和硬编码密钥。
- 不允许吞掉错误。
- 数据库事务必须检查所有错误并正确回滚。
- 不允许在 Service 之外重复实现业务规则。
- API、数据库字段和配置变更必须同步更新文档及测试。
- 不得为了通过测试而降低安全校验。

开发完成后必须提交：

- 变更文件清单。
- 数据库迁移说明。
- API 实现清单。
- 测试命令及实际结果。
- 未完成项目及明确原因。

不得将未执行的测试描述为已通过。
