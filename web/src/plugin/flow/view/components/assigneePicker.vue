<template>
  <div class="flow-assignee-picker w-full min-w-[280px] sm:min-w-[320px]">
    <!-- 来源类型下拉（userOnly 模式隐藏，强制 user） -->
    <el-select
      v-if="!userOnly"
      v-model="currentType"
      placeholder="选择办理人来源"
      class="w-full mb-2"
      @change="onTypeChange"
    >
      <el-option label="指定用户" value="user" />
      <el-option label="按部门" value="department" />
      <el-option label="按岗位" value="position" />
      <el-option label="按角色" value="role" />
      <el-option label="部门负责人" value="deptLeader" />
      <el-option label="发起人本人" value="initiator" />
      <el-option label="发起人同部门" value="starterDept" />
      <el-option label="发起人部门负责人" value="starterDeptLeader" />
      <el-option label="发起人部门负责人(向上查找)" value="starterDeptLeaderRecursive" />
    </el-select>

    <!-- 按类型切换 ids 选择控件 -->
    <!-- 用户多选 -->
    <el-select
      v-if="currentType === 'user'"
      v-model="currentIds"
      multiple
      filterable
      clearable
      :placeholder="userPlaceholder"
      class="w-full"
    >
      <el-option
        v-for="item in userOptions"
        :key="item.ID"
        :label="`${item.nickName || item.userName}(${item.ID})`"
        :value="item.ID"
      />
    </el-select>

    <!-- 部门 / 部门负责人：多选部门树 -->
    <el-cascader
      v-else-if="currentType === 'department' || currentType === 'deptLeader'"
      v-model="currentIds"
      :options="deptOptions"
      :show-all-levels="false"
      collapse-tags
      class="w-full"
      :props="{
        multiple: true,
        checkStrictly: true,
        label: 'name',
        value: 'ID',
        emitPath: false
      }"
      placeholder="选择部门"
    />

    <!-- 岗位：多选 -->
    <el-select
      v-else-if="currentType === 'position'"
      v-model="currentIds"
      multiple
      filterable
      clearable
      collapse-tags
      class="w-full"
      placeholder="选择岗位"
    >
      <el-option
        v-for="item in positionOptions"
        :key="item.ID"
        :label="item.name"
        :value="item.ID"
      />
    </el-select>

    <!-- 角色：多选 -->
    <el-select
      v-else-if="currentType === 'role'"
      v-model="currentIds"
      multiple
      filterable
      clearable
      collapse-tags
      class="w-full"
      placeholder="选择角色"
    >
      <el-option
        v-for="item in roleOptions"
        :key="item.authorityId"
        :label="item.authorityName"
        :value="item.authorityId"
      />
    </el-select>

    <!-- initiator / starterDept / starterDeptLeader / starterDeptLeaderRecursive：无需选 ids -->
    <el-text v-else type="info" class="block">
      {{ dynamicHint }}
    </el-text>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { getUserList } from '@/api/user'
import { getDepartmentList } from '@/api/department'
import { getPositionList } from '@/api/position'
import { getAuthorityList } from '@/api/authority'

defineOptions({ name: 'FlowAssigneePicker' })

const props = defineProps({
  // v-model：AssigneeScope 对象 { type, ids }
  modelValue: {
    type: Object,
    default: () => ({ type: 'user', ids: [] })
  },
  // 是否锁定为"用户"来源（发起弹窗用，nodeOperators 只接受 []uint）
  userOnly: {
    type: Boolean,
    default: false
  },
  // user 类型的占位提示
  userPlaceholder: {
    type: String,
    default: '选择用户'
  }
})

const emit = defineEmits(['update:modelValue'])

const userOptions = ref([])
const deptOptions = ref([])
const positionOptions = ref([])
const roleOptions = ref([])

const currentType = computed({
  get: () => {
    const t = props.modelValue?.type
    if (props.userOnly) return 'user'
    return t || 'user'
  },
  set: (val) => {
    emit('update:modelValue', { type: val, ids: [] })
  }
})

const currentIds = computed({
  get: () => props.modelValue?.ids || [],
  set: (val) => {
    emit('update:modelValue', { type: currentType.value, ids: Array.isArray(val) ? val : [val] })
  }
})

const dynamicHint = computed(() => {
  switch (currentType.value) {
    case 'initiator':
      return '该节点由流程发起人本人办理，无需选择。'
    case 'starterDept':
      return '该节点由发起人同部门的所有用户办理，发起时自动解析。'
    case 'starterDeptLeader':
      return '该节点由发起人所在部门的负责人办理，发起时自动解析。'
    case 'starterDeptLeaderRecursive':
      return '该节点由发起人部门负责人办理；若未配置则沿上级部门链向上查找，直到找到非空负责人。'
    default:
      return ''
  }
})

const onTypeChange = (val) => {
  // 切换类型时清空 ids（不同类型 ids 语义不同）
  emit('update:modelValue', { type: val, ids: [] })
}

// userOnly 模式下，若外部传入非 user 类型，强制纠正为 user
watch(
  () => props.userOnly,
  (val) => {
    if (val && props.modelValue?.type !== 'user') {
      emit('update:modelValue', { type: 'user', ids: [] })
    }
  },
  { immediate: true }
)

const fetchUsers = async () => {
  const res = await getUserList({ page: 1, pageSize: 999 })
  if (res.code === 0) {
    userOptions.value = res.data.list || []
  }
}

const fetchDepartments = async () => {
  const res = await getDepartmentList()
  if (res.code === 0) {
    deptOptions.value = res.data || []
  }
}

const fetchPositions = async () => {
  const res = await getPositionList({ page: 1, pageSize: 1000 })
  if (res.code === 0) {
    positionOptions.value = res.data.list || []
  }
}

const fetchRoles = async () => {
  const res = await getAuthorityList()
  if (res.code === 0) {
    roleOptions.value = res.data || []
  }
}

onMounted(() => {
  fetchUsers()
  if (props.userOnly) return
  fetchDepartments()
  fetchPositions()
  fetchRoles()
})
</script>
