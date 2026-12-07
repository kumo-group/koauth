# KMA 通知中心插件（`notify`）

## 1. 插件简介

`notify` 是 kumo-admin-admin 的统一消息投递基础设施，不是公告模块。它对上给业务方一个 Go 内部入口，对下管理多通道投递、模板渲染、重试退避、幂等去重、用户偏好与投递审计。

主要能力：

- 站内信收件箱：未读角标、分类筛选、完整正文展开、批量已读、移除
- SSE 实时推送：复用 `server/utils/sse` 的进程内 Hub，在线加速、离线补齐
- 消息撤回：未读的收回、已读的留痕、排队中的外发停发、已送达的如实告知
- 四类通道：`inapp` 站内信、`email` 邮件、`webhook`（内置钉钉/企业微信/飞书签名）、`sms`（阿里云/腾讯云）
- 模板管理：分类、允许通道、按通道覆盖标题正文、变量声明与必填校验、渲染预览与测试发送
- 幂等去重：`bizKey` 唯一索引，重复调用直接返回既有消息
- 用户偏好：按分类 × 通道开关，免打扰时段（推迟而非丢弃，支持跨零点）
- 抑制窗口：同模板对同一接收人在窗口内只外发一次，站内信不受抑制
- 投递审计：状态、重试次数、失败原因、手工重发
- 出网安全：webhook 与短信统一走 Host 白名单 + 内网地址拦截

本轮只实现 notify 本体，未改动任何调用方；`announcement`、`report`、`flow`、定时任务告警的接入是后续独立需求。

## 2. 启用方式

本仓库默认已接入。其他项目可在 `server/plugin/register.go` 中空导入：

```go
import (
    _ "github.com/kumo-group/koauth/plugin/notify"
)
```

启动时自动完成表结构迁移、运行配置初始化、内置模板播种、菜单/API/字典注册、路由挂载，并启动投递 Worker、配置热更新与站内信清理任务。

私有路由使用系统统一的 `JWTAuth → MustChangePwdGuard → CasbinHandler → DataScope` 中间件链。`/notify/stream` 单独分组，不挂 `OperationRecord` 与任何超时中间件——常驻连接会被掐断。

## 3. 数据表

| 表名 | 用途 |
| --- | --- |
| `kma_notify_templates` | 模板：分类、允许通道、标题正文、通道覆盖、变量声明 |
| `kma_notify_messages` | 消息：业务幂等键、渲染变量、业务对象绑定、撤回状态 |
| `kma_notify_deliveries` | 投递记录，`channel = inapp` 的即站内信收件箱条目 |
| `kma_notify_preferences` | 用户按分类与通道的接收偏好 |
| `kma_notify_quiet_hours` | 用户级免打扰时段 |
| `kma_notify_channels` | 通道配置，密钥字段加密存储 |
| `kma_notify_configs` | 单行运行限制 |

站内信收件箱不单独建表：一条消息 = 1 行 `messages` + N 行 `deliveries`，已读状态就是投递记录的 `read_at`。

## 4. 业务方接入

唯一需要关心的是 Go 内部入口：

```go
import notify "github.com/kumo-group/koauth/plugin/notify/service"

result, err := notify.Send(ctx, notify.Message{
    BizKey:       "flow:task:12345:assign",     // 业务幂等键，必填
    TemplateCode: "todo_assigned",
    Receivers:    []notify.ReceiverSpec{notify.Users(101, 102)},
    Vars:         map[string]any{"taskName": "费用报销", "assignerName": "张三"},
    Link:         "/layout/flowWorkDetail/" + workUUID,
    Priority:     model.PriorityHigh,            // 可选，穿透免打扰
})
```

接收人构造器：`Users` / `Roles` / `Departments` / `Positions` / `Emails` / `Phones` / `Webhooks`。角色、部门、岗位在 `Send` 内部展开为用户。

`Send` 同步部分只做落库，外发一律异步，可以安全地在业务事务里调用，不会因为 SMTP 慢而拖长业务事务。相同 `BizKey` 重复调用返回 `Duplicated = true` 与既有消息 ID，不产生第二次投递。

## 5. 内置模板

首次启动按 code 幂等播种，已存在的不覆盖：

| Code | 分类 | 通道 |
| --- | --- | --- |
| `system_notice` | system | 站内信 |
| `todo_assigned` | todo | 站内信 + 邮件 |
| `announce_published` | announce | 站内信 |
| `alert_triggered` | alert | 站内信 + Webhook |

模板语法是 Go 模板，变量写作 `{{.varName}}`。邮件通道正文按 `html/template` 渲染并自动转义变量，其余通道走纯文本模板。

模板列表提供“测试”入口。弹窗只列出模板允许类型下已经配置并启用的具体通道，选择后按实际通道覆盖模板自动识别变量并生成表单。邮件和短信需填写测试接收地址，站内信发送给当前用户，Webhook 使用所选配置的地址。没有可用通道时禁止发送，并引导先到通道配置页完成配置。

## 6. 通道配置

页面：`通知中心 → 通道配置`。密钥字段一律加密存储、脱敏返回；编辑时留空表示保持原值。

通道列表可执行连通性测试。站内信测试从系统用户下拉选择通知人，邮件和短信填写接收地址，Webhook 默认使用当前通道配置的地址。

| 类型 | 厂商 | 关键字段 |
| --- | --- | --- |
| `webhook` | dingtalk / wecom / feishu / generic | 地址、加签密钥（企业微信不需要） |
| `sms` | aliyun / tencent | AccessKeyID、AccessKeySecret、签名、模板ID、地域、SDKAppID（腾讯云） |
| `email` | — | 留空则使用系统邮件配置，也可按通道覆盖服务器与发件人 |

`webhook` 与 `sms` 的出网请求都会先过运行配置里的 Host 白名单与内网地址拦截。**白名单为空表示禁止一切出网**，这是刻意的安全默认值：新装环境不会因为漏配白名单就把服务端变成 SSRF 跳板。

## 7. 运行配置

页面：`通知中心 → 运行配置`。单行记录 + 版本号，保存后本实例立即生效，其他实例按 30 秒轮询同步。

| 字段 | 默认值 | 作用 |
| --- | ---: | --- |
| `maxReceiversPerMessage` | 500 | 单条消息接收人上限 |
| `maxAttempts` | 5 | 最大重试次数 |
| `leaseSeconds` | 120 | 租约时长，Worker 中断后超时回收 |
| `deliveryTimeout` | 30 | 单次投递超时秒数 |
| `deliveryWorkerEnabled` | `true` | 是否运行外发投递 Worker |
| `workerConcurrency` | 4 | 投递并发数，保存后立即生效 |
| `inboxRetentionDays` | 90 | 站内信保留天数 |
| `suppressWindowMinutes` | 5 | 同模板同接收人的外发抑制窗口 |
| `webhookHostWhitelist` | 空 | 出网白名单，支持 `*.example.com` 通配 |
| `webhookDenyPrivateNetwork` | `true` | 拒绝内网段、回环与云元数据地址 |

## 8. 投递与重试

Worker 采用租约模型，多实例、多 goroutine 下同一条记录只会被执行一次：

1. 回收僵尸：租约过期且仍有重试余额的记录回到队列
2. 判死：租约过期且重试次数耗尽 → `failed`
3. 领取：`RowsAffected == 1` 才算抢到
4. 投递：按通道从注册表取实现执行
5. 收尾：成功写 `sentAt`；可重试失败按指数退避（1/2/4/8…分钟，封顶 30 分钟）；不可重试直接 `failed`

同实例的新投递、手工重发、租约回收及 Worker 重新启用会立即唤醒投递槽位。空队列时 Worker 阻塞等待，不再按秒查询；跨实例入队或漏信号由 30 秒低频轮询兜底。关闭 `deliveryWorkerEnabled` 后，任务与租约清扫都会在访问投递表前返回，已有队列数据保持不变，重新启用后继续处理。

配置错误、参数非法、被出网策略拦截都判定为不可重试，不会把同一个错误重复五遍。

## 9. 已知边界

**SSE Hub 是进程内实现，多实例部署时在线推送只覆盖本实例的连接。**

消息一律落库，离线走收件箱拉取，前端 `EventSource` 断线自动重连并重拉未读数，因此不会丢消息，只是多实例下另一个实例上的用户拿不到即时推送。演进位在 Worker 投递 `inapp` 那一步——将来换成 Redis pub/sub 扇出到各实例 Hub，对外接口不变。

## 10. 设计文档

完整设计与取舍见 `docs/notify-plugin-design.md`。

## 11. 站内信铃铛组件

`notify-bell.vue` 用于在系统外壳中展示站内信入口。组件会在挂载时读取当前用户未读数，收到站内信 SSE 事件或收件箱状态变化时自动刷新；未读数大于 0 时只显示红点，不展示数字。

## 使用方法

```vue
<template>
  <NotifyBell />
</template>

<script setup>
  import NotifyBell from '@/plugin/notify/components/notify-bell.vue'
</script>
```

组件无必填属性和对外事件。点击铃铛会跳转到名为 `notifyInbox` 的站内信路由，因此使用方需要先完成通知插件菜单、私有 API 权限和路由注册。

组件复用系统 `IconButton` 保持 header 交互一致，通过以下通知能力维护红点状态：

- `GET /notify/inbox/getMyUnreadCount`：首次加载和事件后的未读数校准。
- `/notify/stream`：收到新消息或撤回事件时刷新。
- `NOTIFY_UNREAD_CHANGED`：收件箱标记已读或移除消息后同步最新未读数。
