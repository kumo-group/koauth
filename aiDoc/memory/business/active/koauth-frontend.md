# Koauth 前端页面

## 基本信息

- 提出日期：2026-12-08
- 当前状态：`active`
- 需求类型：前端插件页面
- 优先级：当前阶段
- 需求文件：`aiDoc/memory/business/active/koauth-frontend.md`

## 用户原始意图摘要

在现有 kmadmin 前端里做 Koauth 页面。设计稿和 front-prd 只作页面与字段参考，不另起一套 UI。

## 影响范围

- 后端：不改 Koauth 响应结构
- 前端：`web/src/plugin/koauth/`
- 文档：本记忆
- 插件 / 模块：koauth 前端插件

## 涉及对象

- 模块：`web/src/plugin/koauth`
- 接口：已有 `/oauth/...`
- 页面：后续阶段再加
- 配置：沿用 `VITE_BASE_API`

## 已确认约束

- 不新建独立前端工程，不用 Naive UI
- 管理页用现有后台登录，不增加第二套管理员登录
- 默认入口和未登录跳转都去 `/koauth/login`。管理端 `/login` 只接受手动输入地址
- 不修改 `web/src/utils/request.js`
- Koauth 请求走插件自己的 client：成功码为 `ok`，数据在 `details`
- 管理请求只带当前 `x-token`；用户会话请求自带 Bearer，401 不清理管理员登录
- F0 只有 HTTP client，不注册菜单、不加页面

## 当前进展

- F0 client 已写：`web/src/plugin/koauth/api/client.js`
- F1 公开页已写：登录、注册、忘记密码、重置密码，路由 `meta.client`
- F2 已写：个人资料、修改密码。改密成功后清空本地会话。登录成功进入资料页
- F3 已写：`/koauth/consent` 预览授权，同意后跳回 `redirect_uri`，拒绝带 `access_denied`
- F4 已写：后台用户与应用菜单，客户端从应用行打开。启动时登记 API 与菜单
- F5 已写：授权菜单。按用户列出授权，整单替换，确认后撤销
- 用户登录后使用独立外壳：个人资料、修改密码、应用权限。应用权限走 `GET /oauth/user/me/grants`

## 后续待办

- F1 公开登录、注册、重置密码
- F2 个人资料与改密
- F3 授权同意页
- F4 管理端用户、应用、客户端
- F5 授权管理
