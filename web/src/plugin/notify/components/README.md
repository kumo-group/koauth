# 站内信铃铛组件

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
