<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { auditUser, disableUser, enableUser, getUser, listUsers } from '@/plugin/koauth/api/admin-user'

const STATUS_LABEL = {
  1: '待审核',
  2: '正常',
  3: '已拒绝',
  4: '已停用'
}

const keyword = ref('')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const list = ref([])
const detailOpen = ref(false)
const detail = ref(null)
const remark = ref('')

const load = async () => {
  try {
    const result = await listUsers({
      page: page.value,
      pageSize: pageSize.value,
      keyword: keyword.value
    })
    list.value = result?.list || []
    total.value = result?.total || 0
  } catch {
    list.value = []
  }
}

const search = () => {
  page.value = 1
  load()
}

const openDetail = async (row) => {
  try {
    detail.value = await getUser(row.id)
    remark.value = ''
    detailOpen.value = true
  } catch {
    detail.value = null
  }
}

const runAudit = async (action) => {
  if (!detail.value) {
    return
  }
  try {
    detail.value = await auditUser({
      user_id: detail.value.id,
      action,
      remark: remark.value
    })
    ElMessage.success('已更新')
    await load()
  } catch {
    // The client already shows the response message.
  }
}

const runEnable = async (row) => {
  try {
    await enableUser(row.id)
    await load()
  } catch {
    // The client already shows the response message.
  }
}

const runDisable = async (row) => {
  try {
    await disableUser(row.id)
    await load()
  } catch {
    // The client already shows the response message.
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div class="kma-search-box">
      <el-form :inline="true" @submit.prevent="search">
        <el-form-item label="关键词">
          <el-input v-model="keyword" clearable placeholder="邮箱或显示名" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit">
            查询
          </el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="kma-table-box">
      <el-table :data="list">
        <el-table-column prop="email" label="邮箱" min-width="180" />
        <el-table-column prop="display_name" label="显示名" min-width="120" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            {{ STATUS_LABEL[row.status] || row.status }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" min-width="180" />
        <el-table-column label="操作" width="220">
          <template #default="{ row }">
            <el-button link @click="openDetail(row)">
              详情
            </el-button>
            <el-button v-if="row.status === 4" link @click="runEnable(row)">
              启用
            </el-button>
            <el-button v-if="row.status === 2" link @click="runDisable(row)">
              停用
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="flex justify-end pt-4">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="load"
        />
      </div>
    </div>
    <el-drawer v-model="detailOpen" title="用户详情" size="420px">
      <template v-if="detail">
        <p class="mb-2">
          邮箱 {{ detail.email }}
        </p>
        <p class="mb-2">
          显示名 {{ detail.display_name }}
        </p>
        <p class="mb-4">
          状态 {{ STATUS_LABEL[detail.status] || detail.status }}
        </p>
        <el-input v-model="remark" type="textarea" placeholder="审核备注" class="mb-4" />
        <div class="flex gap-2">
          <el-button
            v-if="detail.status === 1 || detail.status === 3"
            type="primary"
            @click="runAudit('approve')"
          >
            通过
          </el-button>
          <el-button v-if="detail.status === 1" @click="runAudit('reject')">
            拒绝
          </el-button>
        </div>
      </template>
    </el-drawer>
  </div>
</template>
