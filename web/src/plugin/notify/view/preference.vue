<template>
  <div>
    <div class="kma-table-box">
      <el-alert
        type="info"
        :closable="false"
        show-icon
        title="站内信不受免打扰影响"
        description="免打扰只会推迟邮件、短信、Webhook 这类外发通道，到时段结束后自动补发；标记为紧急的消息会直接穿透免打扰。"
      />

      <div class="pt-4">
        <el-form label-width="110px">
          <el-form-item label="接收矩阵">
            <div class="w-full overflow-x-auto">
              <table class="w-full text-sm">
                <thead>
                  <tr class="border-b border-gray-200">
                    <th class="py-2 text-left font-medium">分类</th>
                    <th
                      v-for="channel in meta.channels"
                      :key="channel"
                      class="py-2 text-center font-medium"
                    >
                      {{ channelLabel(channel) }}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="category in meta.categories"
                    :key="category"
                    class="border-b border-gray-100"
                  >
                    <td class="py-2">{{ categoryLabel(category) }}</td>
                    <td
                      v-for="channel in meta.channels"
                      :key="channel"
                      class="py-2 text-center"
                    >
                      <el-switch
                        v-model="matrix[category][channel]"
                        :disabled="channel === 'inapp'"
                      />
                    </td>
                  </tr>
                </tbody>
              </table>
              <div class="mt-2 text-xs text-muted-foreground">
                站内信不可关闭：关掉之后系统就没有任何兜底渠道能让你看到消息。
              </div>
            </div>
          </el-form-item>

          <el-form-item label="免打扰">
            <el-switch v-model="form.quietEnabled" />
          </el-form-item>
          <el-form-item v-if="form.quietEnabled" label="免打扰时段">
            <el-time-picker
              v-model="quietRange"
              is-range
              format="HH:mm"
              value-format="HH:mm"
              range-separator="至"
              start-placeholder="开始"
              end-placeholder="结束"
            />
            <span class="ml-2 text-xs text-muted-foreground"
              >支持跨零点，如 22:00 至 08:00</span
            >
          </el-form-item>
          <el-form-item v-if="form.quietEnabled" label="时区">
            <el-input
              v-model="form.timezone"
              class="w-60"
              placeholder="Asia/Shanghai"
            />
          </el-form-item>

          <el-form-item>
            <el-button type="primary" :loading="saving" @click="onSubmit"
              >保存</el-button
            >
            <el-button @click="load">重置</el-button>
          </el-form-item>
        </el-form>
      </div>
    </div>
  </div>
</template>

<script setup>
  import { computed, onMounted, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { getNotifyMeta } from '@/plugin/notify/api/inbox'
  import {
    getMyPreference,
    updateMyPreference
  } from '@/plugin/notify/api/preference'
  import { categoryLabel, channelLabel } from '@/plugin/notify/utils/labels'

  defineOptions({ name: 'NotifyPreference' })

  const saving = ref(false)
  const meta = ref({ categories: [], channels: [] })
  const matrix = ref({})
  const form = ref({
    quietEnabled: false,
    quietStart: '',
    quietEnd: '',
    timezone: 'Asia/Shanghai'
  })

  const quietRange = computed({
    get: () => [
      form.value.quietStart || '22:00',
      form.value.quietEnd || '08:00'
    ],
    set: (value) => {
      form.value.quietStart = value?.[0] || ''
      form.value.quietEnd = value?.[1] || ''
    }
  })

  // 未显式关闭即为接收，因此矩阵默认全开，只把后端返回的关闭项翻成 false
  const buildMatrix = (items) => {
    const result = {}
    meta.value.categories.forEach((category) => {
      result[category] = {}
      meta.value.channels.forEach((channel) => {
        result[category][channel] = true
      })
    })
    ;(items || []).forEach((item) => {
      if (result[item.category] && item.channel in result[item.category]) {
        result[item.category][item.channel] = item.enabled
      }
    })
    return result
  }

  const load = async () => {
    const res = await getMyPreference()
    if (res.code !== 0) return
    matrix.value = buildMatrix(res.data.items)
    form.value = {
      quietEnabled: res.data.quietEnabled,
      quietStart: res.data.quietStart,
      quietEnd: res.data.quietEnd,
      timezone: res.data.timezone || 'Asia/Shanghai'
    }
  }

  const onSubmit = async () => {
    saving.value = true
    try {
      const items = []
      meta.value.categories.forEach((category) => {
        meta.value.channels.forEach((channel) => {
          items.push({
            category,
            channel,
            enabled: matrix.value[category][channel]
          })
        })
      })
      const res = await updateMyPreference({ ...form.value, items })
      if (res.code === 0) {
        ElMessage.success('保存成功')
        await load()
      }
    } finally {
      saving.value = false
    }
  }

  onMounted(async () => {
    const res = await getNotifyMeta()
    if (res.code === 0) {
      meta.value = res.data
    }
    await load()
  })
</script>
