# Koauth v1 Execution Plan

## 1. 执行规则

本计划是 Koauth v1 的强制开发顺序。

Agent 必须遵守：

1. 严格按照阶段顺序执行，不得跳过阶段。
2. 每次只执行一个阶段，不得一次性实现全部功能。
3. 每个阶段开始前只阅读该阶段指定的文档和必要源码。
4. 不重复阅读已经理解且没有变化的文档。
5. 不提前实现后续阶段的功能。
6. 不擅自增加需求、修改 API 契约或改变数据模型。
7. 每个阶段完成后执行该阶段验收测试。
8. 测试失败必须先修复当前阶段，不得带着失败进入下一阶段。
9. 遇到规范冲突或缺少必要信息时，停止相关实现并报告，不得自行猜测。
10. 不得通过修改测试预期、删除测试或降低校验要求来使测试通过。

## 2. Agent 工作模式

每个阶段开始时：

1. 阅读本阶段指定文档。
2. 检查相关源码和现有实现。
3. 确认本阶段的修改范围。
4. 制定简短的实施步骤。
5. 执行实现和测试。

每个阶段结束时必须输出：

```text
阶段：
完成内容：
修改文件：
数据库变更：
测试命令：
测试结果：
未完成事项：
是否满足进入下一阶段的条件：
```

没有通过验收，不得开始下一阶段。

## 3. 阶段计划

### Phase 0：工程检查

**目标：** 确认 kmadmin 插件开发环境和实际接口，避免基于错误假设开发。

阅读：

- `README.md`
- `development.md`
- kmadmin `aiDoc/modules/plugin-development.md`
- kmadmin `aiDoc/examples/plugin/full-plugin-example.md`
- kmadmin `aiDoc/examples/backend/plugin-go-example.md`

检查：

- 当前分支和工作区状态。
- 插件注册接口及初始化流程。
- 插件路由注册方式。
- 数据库初始化和迁移机制。
- 配置加载方式。
- 插件现有目录结构。
- Go 版本和依赖版本。

交付：

- 插件实现入口确认。
- 数据库迁移方式确认。
- 实际代码目录确认。
- 工程检查报告。

验收：

- 确认插件能够按当前 kmadmin 机制加载。
- 确认没有修改宿主核心代码的必要。
- 不存在尚未解决的工程接口疑问。

本阶段不实现业务功能。

### Phase 1：插件骨架与基础设施

**目标：** 建立可运行的 Koauth 插件。

实现：

- 插件入口。
- 插件注册。
- 配置结构及加载。
- Router 注册。
- API 基础结构。
- Service 基础结构。
- Model 基础结构。
- 数据库迁移入口。
- 统一错误响应。

验收：

- kmadmin 可以正常加载 Koauth。
- 插件路由能够访问。
- 配置可以正常加载。
- 数据库迁移可以执行。
- 不影响宿主其他插件。

### Phase 2：用户基础模块

**目标：** 实现用户生命周期，不涉及 OAuth。

阅读：

- `prd.md` 第 1 节。
- `acceptance.md` 第 1、2 节。
- `development.md` 第 2、3、4 节。

实现：

- `ko_user`
- `ko_email_code`
- `ko_user_audit`
- 邮箱验证码发送和验证。
- 用户注册。
- 用户登录。
- 用户状态管理。
- 用户审核。
- 用户资料查询和修改。
- 密码修改和重置。
- 用户审计。

验收：

- 用户注册和验证码测试通过。
- 用户状态转换测试通过。
- Pending、Rejected、Disabled 用户不能登录。
- 密码哈希和密码重置测试通过。
- 用户状态变更审计完整。

本阶段不实现应用授权和 OAuth Token。

### Phase 3：应用及 OAuth Client

**目标：** 建立应用身份和 OAuth 客户端管理。

阅读：

- `prd.md` 第 2 节。
- `acceptance.md` 第 3 节中应用相关条目。
- `development.md` 第 1、4、7 节。

实现：

- `ko_app`
- `ko_oauth_client`
- 应用注册和管理。
- 应用启用和停用。
- OAuth Client 创建和管理。
- Client Secret 安全存储。
- Redirect URI 管理。
- 应用身份认证。

验收：

- 应用可以正常创建和管理。
- 不同应用之间数据隔离。
- Client 凭证验证有效。
- Redirect URI 可以正确校验。
- 停用应用不能继续使用应用凭证。

### Phase 4：应用权限定义

**目标：** 实现应用自定义权限。

阅读：

- `prd.md` 第 3 节。
- `acceptance.md` 第 3 节。
- `development.md` 第 5 节。

实现：

- `ko_app_permission`
- 权限注册。
- 权限查询。
- 权限名称和描述更新。
- 权限停用。
- 权限代码校验。
- 统一权限匹配器。
- 通配符解析和展开。

必须覆盖：

```text
search:read
search:write
search:*

*
```

验收：

- 精确匹配正确。
- 命名空间通配符匹配正确。
- 应用全部权限匹配正确。
- 跨应用权限不能匹配。
- 未注册权限不能被精确授权。
- 通配符只在当前应用上下文解释。
- 权限停用后不能进入新的有效授权。
- 匹配器具有完整单元测试。

### Phase 5：用户应用授权

**目标：** 实现用户与应用之间的授权关系。

阅读：

- `prd.md` 第 4 节。
- `acceptance.md` 第 4 节。
- `development.md` 第 5、7 节。

实现：

- `ko_user_app_grant`
- `ko_user_app_grant_audit`
- 查询用户授权。
- 设置用户应用授权。
- 更新用户应用授权。
- 撤销用户应用授权。
- 授权有效期检查。
- 授权数据校验。
- 授权变更审计。

验收：

- 用户只能获得当前应用已定义的权限。
- 授权更新是完整替换。
- 撤销后授权不再有效。
- 过期授权不再有效。
- 非 Active 用户不能获得有效授权。
- 授权操作具有完整审计记录。

本阶段不签发 OAuth Token。

### Phase 6：OAuth Authorization Code + PKCE

**目标：** 完成 OAuth 授权码流程。

阅读：

- `prd.md` 第 5 节中授权流程部分。
- `acceptance.md` 第 5 节中授权流程相关条目。
- `development.md` 第 6、7 节。

实现：

- Authorization Code 存储。
- `/oauth/authorize`
- 用户登录态检查。
- Client 验证。
- Redirect URI 验证。
- Scope 请求验证。
- PKCE S256。
- 用户授权确认。
- 一次性授权码消费。

验收：

- 正常授权流程成功。
- 未登录用户不能完成授权。
- 非 Active 用户不能完成授权。
- 未授权 Scope 被拒绝。
- 错误 Redirect URI 被拒绝。
- 错误 PKCE verifier 被拒绝。
- 授权码不能重复使用。
- 授权码过期后不能使用。

### Phase 7：Token 与密钥管理

**目标：** 实现 Token 签发和刷新。

阅读：

- `prd.md` 第 5 节中 Token 部分。
- `acceptance.md` 第 5 节中 Token 相关条目。
- `development.md` 第 6 节。

实现：

- RS256 签名。
- 私钥加载和管理。
- JWKS 公钥发布。
- `kid`。
- Access Token。
- Refresh Token。
- Refresh Token 哈希存储。
- Refresh Token 轮换。
- Token Claims 构造。
- 通配符权限展开。
- 用户、应用和授权状态重新检查。

验收：

- JWT 签名正确。
- Token Claims 正确。
- `sub` 为用户 UUID。
- `aud` 为目标应用。
- `scope` 只包含有效的精确权限。
- 不包含通配符。
- Refresh Token 不能重复使用。
- 用户或应用状态变化后不能继续刷新旧授权。

### Phase 8：Token 生命周期与 OIDC

**目标：** 完成 Token 有效性管理和 OIDC 基础接口。

阅读：

- `prd.md` 第 5 节剩余部分。
- `acceptance.md` 第 5、6 节。
- `development.md` 第 6、7 节。

实现：

- Token Introspection。
- Token Revocation。
- 用户登出和会话失效。
- 授权变更后的 Token 失效检查。
- OIDC Discovery。
- JWKS。
- UserInfo。
- ID Token。

验收：

- Introspection 能识别有效、过期、撤销 Token。
- Revocation 生效。
- 用户禁用后 Token 不再通过有效性检查。
- 授权撤销后 Token 不再通过有效性检查。
- 应用停用后 Token 不再通过有效性检查。
- OIDC Discovery 返回正确配置。
- UserInfo 只返回允许的信息。

### Phase 9：完整集成与安全验收

**目标：** 完成 v1 全链路验证。

阅读：

- `acceptance.md` 全文。
- `development.md` 第 8、9、10、11 节。

执行：

1. 完整数据库迁移测试。
2. 用户注册到审核通过的完整流程。
3. 用户登录到 OAuth 授权的完整流程。
4. 应用权限定义到用户授权的完整流程。
5. Authorization Code 到 Access Token 的完整流程。
6. Refresh Token 轮换流程。
7. Token 撤销和 Introspection 流程。
8. 用户禁用和授权撤销的失效测试。
9. 多应用隔离测试。
10. 并发和安全测试。

最终验收：

- `acceptance.md` 所有适用项目通过。
- `go test ./...` 通过。
- 插件能够在 kmadmin 中正常启动。
- 数据库迁移能够正常执行。
- API 契约和实现一致。
- 没有明文敏感数据泄漏。
- 没有未处理的安全问题。

交付：

- 完整源码。
- 数据库迁移。
- 测试代码。
- 配置说明。
- API 使用说明。
- 测试报告。
- 未完成事项清单。

## 4. Token 使用控制

Agent 必须采用按阶段读取方式：

| 当前阶段 | 必须阅读 |
|---|---|
| Phase 0 | README、development、插件文档 |
| Phase 1 | development 对应章节 |
| Phase 2 | PRD 1、acceptance 1/2、development 2/3/4 |
| Phase 3 | PRD 2、acceptance 应用条目、development 1/4/7 |
| Phase 4 | PRD 3、acceptance 3、development 5 |
| Phase 5 | PRD 4、acceptance 4、development 5/7 |
| Phase 6 | PRD 5 授权部分、acceptance OAuth 授权部分 |
| Phase 7 | PRD 5 Token 部分、acceptance Token 部分、development 6 |
| Phase 8 | PRD 5 剩余部分、acceptance 5/6、development 6/7 |
| Phase 9 | acceptance 全文、development 8/9/10/11 |

Agent 不需要在每个阶段重新阅读所有文档。

## 5. 阶段执行指令

每次只向 Agent 下达当前阶段任务。

指令模板：

```text
请执行 Koauth requirements/v1/execution-plan.md 中的 Phase N。

必须遵循：
1. 只执行当前阶段。
2. 先阅读当前阶段指定文档。
3. 检查现有代码，复用符合规范的实现。
4. 不修改当前阶段范围以外的业务功能。
5. 不擅自改变 PRD 和 API 契约。
6. 完成后执行当前阶段验收。
7. 测试失败先修复，不得进入下一阶段。
8. 最后按照执行计划要求输出阶段报告。

不要提前执行后续阶段。
```

## 6. 阶段状态管理

在 `requirements/v1/` 下维护：

```text
progress.md
```

格式：

```markdown
# Koauth v1 Progress

| Phase | Status | Commit | Notes |
|---|---|---|---|
| 0 | pending | | |
| 1 | pending | | |
| 2 | pending | | |
| 3 | pending | | |
| 4 | pending | | |
| 5 | pending | | |
| 6 | pending | | |
| 7 | pending | | |
| 8 | pending | | |
| 9 | pending | | |

Status:
- pending
- in_progress
- passed
- blocked
```

只有通过阶段验收后才能标记为 `passed`。

Agent 每次启动先读取 `progress.md`，确定唯一待执行阶段。不得自行将 `in_progress` 阶段视为已完成。

如果阶段被中断，先检查工作区和已有测试结果，只补齐未完成工作，不重复实现已经完成的内容。

## 7. 最终完成标准

只有 Phase 0 至 Phase 9 全部通过，Koauth v1 才算完成。

任何未通过的阶段、未执行的测试、未解决的安全问题，都必须在最终报告中明确列出。
