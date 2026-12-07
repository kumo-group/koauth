<template>
  <div>
    <div class="flex flex-wrap gap-2 mb-3">
      <el-tag>API {{ apiRows.length }}</el-tag>
      <el-tag>菜单 {{ menuRows.length }}</el-tag>
      <el-tag>按钮 {{ buttonRows.length }}</el-tag>
    </div>
    <el-tabs>
      <el-tab-pane label="API">
        <div class="pt-4">
          <el-table :data="apiRows" max-height="480" empty-text="暂无 API 权限">
            <el-table-column label="描述" prop="description" min-width="130" />
            <el-table-column label="方法" prop="method" width="85" />
            <el-table-column label="路径" prop="path" min-width="180" />
            <el-table-column label="来源" min-width="150">
              <template #default="{ row }">
                <SourceTags :items="permissionAPISources(sources, row)" />
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
      <el-tab-pane label="菜单">
        <div class="pt-4">
          <el-table :data="menuRows" max-height="480" empty-text="暂无菜单权限">
            <el-table-column label="菜单" prop="fullTitle" min-width="200" />
            <el-table-column label="来源" min-width="150">
              <template #default="{ row }">
                <SourceTags :items="sources[`menu:${row.ID}`] || []" />
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
      <el-tab-pane label="按钮">
        <div class="pt-4">
          <el-table :data="buttonRows" max-height="480" empty-text="暂无按钮权限">
            <el-table-column label="所属菜单" prop="menuTitle" min-width="180" />
            <el-table-column label="按钮" prop="desc" min-width="130" />
            <el-table-column label="标识" prop="name" min-width="110" />
            <el-table-column label="来源" min-width="150">
              <template #default="{ row }">
                <SourceTags :items="sources[`button:${row.ID}`] || []" />
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import SourceTags from './permission-source-tags.vue'
import { flattenPermissionMenus, permissionAPISources } from '@/utils/permissionResources'

const props = defineProps({
  catalog: { type: Object, default: () => ({ apis: [], menus: [] }) },
  effective: { type: Object, default: () => ({}) },
  sources: { type: Object, default: () => ({}) }
})
const menus = computed(() => flattenPermissionMenus(props.catalog.menus))
const apiRows = computed(() => {
  const ids = new Set(props.effective.apiIds || [])
  const registered = (props.catalog.apis || []).filter((api) => ids.has(api.ID)).map((api) => ({ ...api, key: `api:${api.ID}` }))
  const keys = new Set(registered.map((api) => `${api.method} ${api.path}`))
  const legacy = (props.effective.apis || props.effective.legacyApis || []).filter((api) => !keys.has(`${api.method} ${api.path}`)).map((api) => ({
    ...api,
    key: `api:${api.method} ${api.path}`,
    description: api.description || '历史 API'
  }))
  return [...registered, ...legacy]
})
const menuRows = computed(() => menus.value.filter((menu) => (props.effective.menuIds || []).includes(menu.ID)))
const buttonRows = computed(() => menus.value.flatMap((menu) => (menu.menuBtn || []).filter((button) => (props.effective.buttonIds || []).includes(button.ID)).map((button) => ({
  ...button,
  desc: button.desc || button.name,
  menuTitle: menu.fullTitle
}))))
</script>
