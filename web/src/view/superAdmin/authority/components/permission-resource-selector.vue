<template>
  <el-tabs v-model="activeTab">
    <el-tab-pane label="API" name="apis">
      <div class="pt-4">
        <el-input v-model="apiSearch" placeholder="搜索 API 描述、方法、路径" clearable />
        <el-tree
          ref="apiTree"
          class="mt-3"
          :data="apiNodes"
          :props="{ label: 'label', children: 'children' }"
          node-key="key"
          show-checkbox
          :filter-node-method="filterNode"
          @check="updateApis"
        />
        <template v-for="section in legacySections" :key="section.key">
          <el-alert class="mt-4" :title="section.title" :type="section.type" :closable="false" />
          <div v-for="api in section.apis" :key="`${api.method} ${api.path}`" class="flex items-center justify-between gap-2 mt-2">
            <span>{{ api.method }} {{ api.path }}</span>
            <el-button link type="danger" @click="removeLegacy(api)">移除单独授权</el-button>
          </div>
        </template>
      </div>
    </el-tab-pane>
    <el-tab-pane label="菜单及按钮" name="menus">
      <div class="pt-4">
        <el-alert
          :title="cascadeMenus
            ? '勾选父菜单会同时勾选全部子菜单，只勾选部分子菜单时父级显示为半选，半选的父级目录随勾选结果一起保存。按钮权限挂在所属菜单下：勾选菜单会默认勾选它的全部按钮，取消菜单会一并清空该菜单的按钮权限；菜单未勾选时按钮不可勾选。'
            : '菜单和按钮独立选择；按钮所属菜单与菜单祖先由服务端补齐，在最终权限中查看。勾选父菜单不会授予全部子菜单。'"
          type="info"
          :closable="false"
        />
        <div class="flex items-center gap-2 mt-3">
          <el-input v-model="menuSearch" class="flex-1" placeholder="搜索菜单或按钮" clearable />
          <el-button @click="checkAllMenus">全选</el-button>
          <el-button @click="uncheckAllMenus">全部取消</el-button>
        </div>
        <el-tree
          ref="menuTree"
          class="mt-3 menu-permission-tree"
          :data="menuNodes"
          :props="{ label: 'label', children: 'children' }"
          node-key="key"
          show-checkbox
          :check-strictly="!cascadeMenus"
          :filter-node-method="filterNode"
          @check="updateMenus"
        >
          <template #default="{ data }">
            <div class="min-w-0">
              <div class="flex h-5 items-center">
                <span>{{ data.label }}</span>
                <el-tag v-if="data.type === 'button'" class="ml-2" size="small" type="info">按钮</el-tag>
              </div>
              <div v-if="data.buttons?.length" class="mt-1 pl-2" @click.stop>
                <div class="text-xs text-gray-400">按钮权限</div>
                <div class="mt-1 flex flex-col items-start gap-1">
                  <el-checkbox
                    v-for="button in data.buttons"
                    :key="button.ID"
                    size="small"
                    :disabled="!selectedMenuIds.has(Number(data.ID))"
                    :model-value="selectedButtonIds.has(Number(button.ID))"
                    @change="(checked) => toggleButton(data.ID, button, checked)"
                  >
                    {{ button.desc || button.name }}
                  </el-checkbox>
                </div>
              </div>
            </div>
          </template>
        </el-tree>
      </div>
    </el-tab-pane>
  </el-tabs>
</template>

<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { normalizePermissionResources } from '@/utils/permissionResources'

const resources = defineModel({ type: Object, default: () => ({ apiIds: [], menuIds: [], buttonIds: [] }) })
const props = defineProps({
  catalog: { type: Object, default: () => ({ apis: [], menus: [] }) },
  cascadeMenus: { type: Boolean, default: false }
})
const activeTab = ref('apis')
const apiSearch = ref('')
const menuSearch = ref('')
const apiTree = ref()
const menuTree = ref()

const apiNodes = computed(() => {
  const groups = new Map()
  for (const api of props.catalog.apis || []) {
    const group = api.apiGroup || '未分类'
    if (!groups.has(group)) groups.set(group, [])
    groups.get(group).push({
      key: `api:${api.ID}`,
      ID: api.ID,
      label: `${api.description || ''} · ${api.method} ${api.path}`
    })
  }
  return [...groups].map(([name, children]) => ({ key: `group:${name}`, label: name, children }))
})

const buildMenuNodes = (menus) => (menus || []).map((menu) => {
  const buttons = (menu.menuBtn || []).map((button) => ({
    key: `button:${button.ID}`,
    ID: button.ID,
    type: 'button',
    label: `${button.desc || button.name} (${button.name})`
  }))
  return {
    key: `menu:${menu.ID}`,
    ID: menu.ID,
    type: 'menu',
    label: menu.meta?.title || menu.name,
    // 级联模式下按钮作为菜单行内的独立勾选项展示，不参与父级三态推导：
    // 否则「有页面权限但没有按钮权限」会被 Element 判定成未勾选而无法表达。
    buttons: props.cascadeMenus ? menu.menuBtn || [] : [],
    children: [...buildMenuNodes(menu.children), ...(props.cascadeMenus ? [] : buttons)]
  }
})
const menuNodes = computed(() => buildMenuNodes(props.catalog.menus))
const filterNode = (value, node) => {
  if (!value) return true
  const keyword = value.toLowerCase()
  if (node.label?.toLowerCase().includes(keyword)) return true
  return (node.buttons || []).some((button) => `${button.desc || ''} ${button.name}`.toLowerCase().includes(keyword))
}

const legacySections = computed(() => {
  const catalogKeys = new Set(
    (props.catalog.apis || []).map((api) => `${api.method.toUpperCase()} ${api.path}`)
  )
  const registered = []
  const unregistered = []
  for (const api of resources.value.legacyApis || []) {
    const key = `${api.method.toUpperCase()} ${api.path}`
    if (catalogKeys.has(key)) {
      registered.push(api)
    } else {
      unregistered.push(api)
    }
  }
  return [
    {
      key: 'unregistered',
      type: 'warning',
      title: '以下单独授权未登记在 API 目录中，按路径+方法生效。权限有效，也可主动移除。',
      apis: unregistered
    },
    {
      key: 'registered',
      type: 'info',
      title: '以下单独授权按路径+方法记录，已与 API 目录中的同名接口合并计算，权限有效；移除后若没有其他来源授权，将失去该权限。',
      apis: registered
    }
  ].filter((section) => section.apis.length > 0)
})

// 级联模式下父级状态由子级推导（全勾 / 半选 / 不勾）。实勾与半选的菜单都要记录：
// 勾了叶子，它沿路的父级目录就是必需的导航依赖。严格模式（权限组）按勾选原样保存。
const isLeafNode = (node) => !node.children?.length

const collectLeafKeys = (nodes, keys = []) => {
  for (const node of nodes) {
    if (isLeafNode(node)) keys.push(node.key)
    else collectLeafKeys(node.children, keys)
  }
  return keys
}

const selectedButtonIds = computed(() => new Set(normalizePermissionResources(resources.value).buttonIds))
const selectedMenuIds = computed(() => new Set(normalizePermissionResources(resources.value).menuIds))

// 菜单 → 它的按钮，按钮归属表由它反推，避免两处分别遍历目录。
const menuButtonIds = computed(() => {
  const mapping = new Map()
  const walk = (menus) => {
    for (const menu of menus || []) {
      mapping.set(Number(menu.ID), (menu.menuBtn || []).map((button) => Number(button.ID)))
      walk(menu.children)
    }
  }
  walk(props.catalog.menus)
  return mapping
})

// 按钮只能挂在所属菜单下：菜单没授权时按钮不可勾选，菜单被取消时按钮权限随之清空。
const buttonOwnerIds = computed(() => {
  const owners = new Map()
  for (const [menuId, buttonIds] of menuButtonIds.value) {
    for (const buttonId of buttonIds) owners.set(buttonId, menuId)
  }
  return owners
})

// 目录不在目录快照里时无法判断归属，保留原样，避免误删已授权按钮。
const isButtonAllowed = (buttonId, grantedMenuIds) => {
  const owner = buttonOwnerIds.value.get(Number(buttonId))
  return owner === undefined || grantedMenuIds.has(owner)
}

const toggleButton = (menuId, button, checked) => {
  if (checked && !selectedMenuIds.value.has(Number(menuId))) return
  const current = new Set(selectedButtonIds.value)
  if (checked) current.add(Number(button.ID))
  else current.delete(Number(button.ID))
  resources.value = { ...resources.value, buttonIds: [...current] }
}

// 菜单勾选结果与按钮权限一次性写回模型。绑定 v-model 时给 resources.value 赋值要等父组件
// 回传才会反映到读取结果，所以这里必须用调用方算好的值，不能赋值后再从模型里取。
const applyMenuSelection = (menuIds, buttonIds) => {
  const grantedMenuIds = new Set(menuIds)
  const allowedButtonIds = [...new Set(buttonIds)].filter((buttonId) => isButtonAllowed(buttonId, grantedMenuIds))
  resources.value = { ...resources.value, menuIds: [...new Set(menuIds)], buttonIds: allowedButtonIds }
}

const synchronize = async () => {
  await nextTick()
  const current = normalizePermissionResources(resources.value)
  apiTree.value?.setCheckedKeys(current.apiIds.map((id) => `api:${id}`))
  const menuKeys = [
    ...current.menuIds.map((id) => `menu:${id}`),
    ...current.buttonIds.map((id) => `button:${id}`)
  ]
  if (!props.cascadeMenus) {
    menuTree.value?.setCheckedKeys(menuKeys)
    return
  }
  // 非严格模式下 setCheckedKeys 会把父级的整棵子树一起勾上，所以回填只喂叶子 key；
  // 已保存的父级（祖先目录）由 Element 依据子级重新推导成实勾或半选，不会丢。
  // 按钮不在树里，由行内独立复选框从 resources.buttonIds 还原。
  const leafKeys = new Set(collectLeafKeys(menuNodes.value))
  menuTree.value?.setCheckedKeys(menuKeys.filter((key) => leafKeys.has(key)))
}

watch(() => [resources.value, props.catalog], synchronize, { immediate: true, deep: true })
watch(apiSearch, (value) => apiTree.value?.filter(value))
watch(menuSearch, (value) => menuTree.value?.filter(value))

const updateApis = () => {
  resources.value = {
    ...resources.value,
    apiIds: apiTree.value.getCheckedNodes(true).map((node) => Number(node.ID))
  }
}

// 级联模式下 Element 负责父子联动与半选推导，这里把勾选结果同步回模型；
// 新勾选的菜单自动带上它的全部按钮，取消菜单时归属按钮会被过滤一并清空。
const updateMenus = (_, state) => {
  const checkedNodes = state?.checkedNodes || []
  if (!props.cascadeMenus) {
    applyMenuSelection(
      checkedNodes.filter((node) => node.type === 'menu').map((node) => Number(node.ID)),
      checkedNodes.filter((node) => node.type === 'button').map((node) => Number(node.ID))
    )
    return
  }
  const grantedBefore = selectedMenuIds.value
  const menuIds = [...checkedNodes, ...(state?.halfCheckedNodes || [])]
    .filter((node) => node.type === 'menu')
    .map((node) => Number(node.ID))
  const automaticButtonIds = checkedNodes
    .filter((node) => node.type === 'menu' && !grantedBefore.has(Number(node.ID)))
    .flatMap((node) => menuButtonIds.value.get(Number(node.ID)) || [])
  applyMenuSelection(menuIds, [...selectedButtonIds.value, ...automaticButtonIds])
}

const collectMenuKeys = (nodes, keys = []) => {
  for (const node of nodes) {
    keys.push(node.key)
    if (node.children?.length) collectMenuKeys(node.children, keys)
  }
  return keys
}

const allMenuKeys = computed(() => collectMenuKeys(menuNodes.value))

const collectMenuIds = (menus, ids = []) => {
  for (const menu of menus || []) {
    ids.push(Number(menu.ID))
    collectMenuIds(menu.children, ids)
  }
  return ids
}

const allMenuIds = computed(() => collectMenuIds(props.catalog.menus))

const collectButtonIds = (menus, ids = []) => {
  for (const menu of menus || []) {
    for (const button of menu.menuBtn || []) ids.push(Number(button.ID))
    collectButtonIds(menu.children, ids)
  }
  return ids
}

const allButtonIds = computed(() => collectButtonIds(props.catalog.menus))

// 全选/全部取消同时作用于菜单和按钮：先同步树上的勾选，再把本地结果直接写回模型。
const checkAllMenus = () => {
  menuTree.value?.setCheckedKeys(allMenuKeys.value)
  applyMenuSelection(allMenuIds.value, allButtonIds.value)
}

const uncheckAllMenus = () => {
  menuTree.value?.setCheckedKeys([])
  applyMenuSelection([], [])
}

const removeLegacy = (api) => {
  resources.value = {
    ...resources.value,
    legacyApis: resources.value.legacyApis.filter((item) => item.path !== api.path || item.method !== api.method)
  }
}
</script>

<style scoped>
/* 按钮作为菜单行内的独立勾选行，节点高度要随内容撑开，勾选框与菜单名顶部对齐。 */
:deep(.menu-permission-tree .el-tree-node__content) {
  height: auto;
  align-items: flex-start;
  padding-top: 4px;
  padding-bottom: 4px;
}

:deep(.menu-permission-tree .el-tree-node__expand-icon) {
  margin-top: 1px;
}
</style>
