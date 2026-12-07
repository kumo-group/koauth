<template>
  <div class="kma-table-box">
    <el-empty description="暂无可访问页面">
      <p class="text-muted-foreground">当前角色尚未获授可访问的页面，请联系管理员配置权限或切换角色。</p>
      <el-button type="primary" class="mt-3" @click="refresh">刷新权限</el-button>
    </el-empty>
  </div>
</template>

<script setup>
import { emitter } from '@/utils/bus'
const refresh = () => emitter.emit('permissions-saved', {})
</script>
