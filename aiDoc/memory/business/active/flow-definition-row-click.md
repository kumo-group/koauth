# 流程定义列表取消点击行进入详情

## 基本信息

- 提出日期：2026-10-23
- 当前状态：`active`
- 需求类型：交互体验调整
- 优先级：中
- 需求文件：`aiDoc/memory/business/active/flow-definition-row-click.md`

## 用户原始意图摘要

流程定义列表点击任意一行会跳到详情页，体验不好且没有意义，要求取消这个进入方式。

## 影响范围

- 后端：无
- 前端：`web/src/plugin/flow/view/definition/index.vue`
- 文档：无
- 插件 / 模块：flow 插件 · 流程定义

## 涉及对象

- 模块：flow
- 接口：无
- 页面：流程定义列表（`FlowDefinition`）
- 配置：无

## 已确认约束

- 只移除列表行的整行点击跳转；行内「设计」「版本」等显式按钮仍然进入详情页对应页签，属于有意保留的入口
- 详情页本身不删除，仍由上述按钮进入

## 当前进展

- 已移除 `el-table` 上的 `@row-click="openDetail"`；`openDetail` 保留供「设计」「版本」按钮使用
- 已通过 ESLint 与 `@vue/compiler-sfc` 编译校验，尚未在浏览器中人工复核

## 后续待办

- 用户确认交互后移入 `done/`
