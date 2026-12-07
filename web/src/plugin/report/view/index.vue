<template>
  <div v-loading="loading || saving" class="flex flex-col gap-3">
    <template v-if="reportMode === 'list'">
      <section class="kma-table-box">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="text-sm text-[var(--el-text-color-secondary)]">
            共 {{ reportPagination.total }} 个报表
          </div>
          <div class="kma-btn-list">
            <el-button v-if="btnAuth.reportCreate" type="primary" @click="createNew">
              <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
              新建报表
            </el-button>
          </div>
        </div>
        <el-table v-loading="listLoading" :data="reportList" row-key="ID">
          <el-table-column prop="name" label="名称" min-width="180" show-overflow-tooltip />
          <el-table-column prop="code" label="Code" min-width="160" show-overflow-tooltip />
          <el-table-column prop="description" label="描述" min-width="240" show-overflow-tooltip />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.status === 'enabled' ? 'success' : 'info'" effect="plain">
                {{ statusLabel(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" fixed="right" width="240">
            <template #default="{ row }">
              <el-button link type="primary" @click="openReport(row, 'view')">
                <svg-icon icon="lucide:eye" class="mr-1 h-4 w-4" />
                查看
              </el-button>
              <el-button
                v-if="reportActions(row).edit"
                link
                type="primary"
                @click="openReport(row, 'edit')"
              >
                <svg-icon icon="lucide:pencil" class="mr-1 h-4 w-4" />
                编辑
              </el-button>
              <el-button
                v-if="reportActions(row).delete"
                link
                type="danger"
                @click="removeReport(row)"
              >
                <svg-icon icon="lucide:trash-2" class="mr-1 h-4 w-4" />
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="kma-pagination">
          <el-pagination
            v-model:current-page="reportPagination.page"
            v-model:page-size="reportPagination.pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="reportPagination.total"
            layout="total, sizes, prev, pager, next, jumper"
            @current-change="handleReportPageChange"
            @size-change="handleReportPageSizeChange"
          />
        </div>
      </section>
    </template>
    <template v-else>
    <header
      class="sticky top-0 z-20 flex items-center justify-between gap-3.5 rounded-[var(--kma-radius,8px)] border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-3.5 py-3 max-[720px]:flex-col max-[720px]:items-stretch"
    >
      <div
        class="flex flex-wrap items-center gap-2.5 [&>.el-select]:w-60 max-[720px]:[&>.el-select]:w-full"
      >
        <el-select
          v-model="currentReportID"
          filterable
          remote
          reserve-keyword
          placeholder="选择报表"
          :remote-method="searchReports"
          :loading="listLoading"
          @change="changeReport"
        >
          <el-option v-for="item in reportList" :key="item.ID" :label="item.name" :value="item.ID">
            <div class="flex w-full justify-between gap-3">
              <span>{{ item.name }}</span>
              <small>{{ item.code }}</small>
            </div>
          </el-option>
        </el-select>
        <el-button title="返回报表列表" @click="returnToReportList">
          <svg-icon icon="lucide:arrow-left" class="h-4 w-4" />
        </el-button>
        <div v-if="current" class="flex flex-wrap items-center gap-2.5">
          <h2 class="m-0 text-lg font-600 tracking-0">
            {{ current.name || '新报表' }}
          </h2>
          <el-tag :type="current.status === 'enabled' ? 'success' : 'info'" effect="plain">
            {{ statusLabel(current.status) }}
          </el-tag>
          <el-tag v-if="reportMode === 'view'" type="info" effect="plain">只读</el-tag>
          <span v-if="dirty" class="text-[var(--el-text-color-secondary)]">未保存</span>
        </div>
      </div>
      <div class="flex flex-wrap items-center">
        <el-button
          v-if="current"
          title="运行预览"
          :loading="previewing"
          :disabled="!current.ID"
          @click="runPreview"
        >
          <svg-icon icon="lucide:play" />
        </el-button>
        <el-button
          v-if="reportMode === 'view' && reportActions(current).edit"
          @click="switchToEditMode"
        >
          <svg-icon icon="lucide:pencil" class="mr-1" />
          编辑
        </el-button>
        <el-button v-if="canEdit" @click="openSettings">
          <svg-icon icon="lucide:settings-2" class="mr-1" />
          报表设置
        </el-button>
        <el-button v-if="canEdit" type="primary" :disabled="!dirty" @click="saveCurrent">
          <svg-icon icon="lucide:save" class="mr-1" />
          保存
        </el-button>
        <el-button v-if="canManage && current?.ID" type="success" plain @click="publishCurrent">
          <svg-icon icon="lucide:send" class="mr-1" />
          发布
        </el-button>
        <el-dropdown v-if="canExport && current?.publishedRevisionID" @command="openExport" class="ml-3">
          <el-button>
            <svg-icon icon="lucide:download" class="mr-1" />
            导出
            <svg-icon icon="lucide:chevron-down" class="ml-1" />
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="xlsx">Excel（合并 Sheet）</el-dropdown-item>
              <el-dropdown-item command="xlsx_sheets">Excel（按内容块分 Sheet）</el-dropdown-item>
              <el-dropdown-item command="csv">CSV</el-dropdown-item>
              <el-dropdown-item command="pdf">PDF</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-button v-if="current?.ID" @click="openRuns" class="ml-3">
          <svg-icon icon="lucide:history" class="mr-1" />
          任务
        </el-button>
        <el-button v-if="canSchedule && current?.publishedRevisionID" @click="openSchedules">
          <svg-icon icon="lucide:calendar-clock" class="mr-1" />
          调度
        </el-button>
        <el-button v-if="canEdit && current?.ID" @click="openRevisions">
          <svg-icon icon="lucide:git-branch" class="mr-1" />
          版本
        </el-button>
        <el-button v-if="btnAuth.reportCreate" type="primary" plain @click="createNew">
          <svg-icon icon="lucide:plus" class="mr-1" />
          新建
        </el-button>
        <el-dropdown v-if="(canManage || btnAuth.reportCreate) && current?.ID" trigger="click" class="ml-3">
          <el-button title="更多操作"><svg-icon icon="lucide:ellipsis" /></el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-if="btnAuth.reportCreate" @click="openCopy">
                复制报表
              </el-dropdown-item>
              <el-dropdown-item v-if="canManage" @click="toggleEnabled">
                {{ current.status === 'enabled' ? '停用报表' : '启用报表' }}
              </el-dropdown-item>
              <el-dropdown-item v-if="canManage" class="text-red-500" @click="removeCurrent">
                删除报表
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>

    <section
      v-if="current?.definition.parameters?.length"
      class="flex flex-wrap items-center justify-start gap-3.5 rounded-[var(--kma-radius,8px)] border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-3.5 py-3"
    >
      <div
        v-for="parameter in current.definition.parameters"
        :key="parameter.name"
        class="grid min-w-47.5 gap-1"
      >
        <label class="text-xs text-[var(--el-text-color-secondary)]">
          {{ parameter.label }}
        </label>
        <ParameterInput
          v-model="parameterValues[parameter.name]"
          :parameter="parameter"
          @enter="runPreview"
        />
      </div>
      <el-button type="primary" :loading="previewing" :disabled="!current.ID" @click="runPreview">
        <svg-icon icon="lucide:search" class="mr-1" />
        查询
      </el-button>
    </section>

    <main
      v-if="current"
      class="grid min-h-180 grid-cols-1 gap-3 bg-[var(--el-fill-color-lighter)] p-3"
      :class="canEdit ? 'min-[981px]:grid-cols-[238px_minmax(0,1fr)]' : ''"
    >
      <aside
        v-if="canEdit"
        class="min-w-0 rounded-2 border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] p-3.5 shadow-sm min-[981px]:sticky min-[981px]:top-20 min-[981px]:max-h-[calc(100vh-136px)] min-[981px]:self-start min-[981px]:overflow-y-auto"
      >
        <div class="mb-2.5 flex items-center justify-between text-[13px] font-650">内容块</div>
        <div class="grid grid-cols-3 gap-1.5 min-[981px]:grid-cols-2">
          <div
            v-for="item in blockTypes"
            :key="item.value"
            role="button"
            tabindex="0"
            :aria-label="`新增${item.label}内容块`"
            class="flex h-14.5 w-full cursor-pointer select-none flex-col items-center justify-center gap-1.5 rounded-1.5 border border-[var(--el-border-color)] bg-[var(--el-bg-color)] text-sm text-[var(--el-text-color-regular)] transition-colors hover:border-[var(--el-color-primary)] hover:bg-[var(--el-color-primary-light-9)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--el-color-primary)]"
            @click="addBlock(item.value)"
            @keydown.enter.prevent="addBlock(item.value)"
            @keydown.space.prevent="addBlock(item.value)"
          >
            <svg-icon :icon="item.icon" />
            <span>{{ item.label }}</span>
          </div>
        </div>
        <div
          class="mb-2.5 mt-5 flex items-center justify-between border-t border-[var(--el-border-color-light)] pt-4 text-[13px] font-650"
        >
          <span>结构</span>
          <small>{{ current.definition.blocks.length }}</small>
        </div>
        <draggable
          v-model="current.definition.blocks"
          item-key="key"
          handle=".drag-handle"
          class="grid grid-cols-1 gap-1.5 max-[980px]:grid-cols-2 max-[720px]:grid-cols-1"
          @change="markDirty"
        >
          <template #item="{ element, index }">
            <div
              class="grid h-9.5 min-w-0 grid-cols-[20px_minmax(0,1fr)_28px_28px] items-center gap-1 rounded-1.5 border px-1.5 [&>span]:truncate"
              :class="
                selectedBlockKey === element.key
                  ? 'border-[var(--el-color-primary)] bg-[var(--el-color-primary-light-9)]'
                  : 'border-[var(--el-border-color-light)]'
              "
              @click="selectStructureBlock(element.key)"
            >
              <svg-icon
                icon="lucide:grip-vertical"
                class="drag-handle cursor-grab text-[var(--el-text-color-placeholder)]"
              />
              <span>{{ element.title }}</span>
              <div
                role="button"
                tabindex="0"
                :aria-label="`编辑${element.title}`"
                title="编辑"
                class="flex h-7 w-7 cursor-pointer items-center justify-center rounded-1 text-[var(--el-text-color-secondary)] transition-colors hover:bg-[var(--el-fill-color-light)] hover:text-[var(--el-color-primary)] focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-[var(--el-color-primary)]"
                @click.stop="editBlock(element, index)"
                @keydown.enter.stop.prevent="editBlock(element, index)"
                @keydown.space.stop.prevent="editBlock(element, index)"
              >
                <svg-icon icon="lucide:pencil" />
              </div>
              <div
                role="button"
                tabindex="0"
                :aria-label="`删除${element.title}`"
                title="删除"
                class="flex h-7 w-7 cursor-pointer items-center justify-center rounded-1 text-[var(--el-color-danger)] transition-colors hover:bg-[var(--el-color-danger-light-9)] focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-[var(--el-color-danger)]"
                @click.stop="removeBlock(index)"
                @keydown.enter.stop.prevent="removeBlock(index)"
                @keydown.space.stop.prevent="removeBlock(index)"
              >
                <svg-icon icon="lucide:trash-2" />
              </div>
            </div>
          </template>
        </draggable>
      </aside>

      <section
        ref="reportScrollContainer"
        class="relative min-w-0 overflow-auto p-6 max-[720px]:p-2"
      >
        <ReportRenderer
          :title="current.name"
          :definition="current.definition"
          :results="previewResults"
          :loading="previewing"
          :selected-key="selectedBlockKey"
          @select="selectedBlockKey = $event"
        />
        <el-empty
          v-if="!current.definition.blocks.length"
          description="暂无内容块"
          class="absolute inset-x-0 top-25"
        >
          <el-button v-if="canEdit" type="primary" @click="addBlock('table')">添加内容块</el-button>
        </el-empty>
      </section>
    </main>

    <div
      v-else
      class="grid min-h-125 flex-1 place-items-center border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)]"
    >
      <el-empty description="暂无自定义报表">
        <el-button v-if="btnAuth.reportCreate" type="primary" @click="createNew">
          新建报表
        </el-button>
      </el-empty>
    </div>

    <BlockEditor
      v-model="blockEditorVisible"
      :block="editingBlock"
      :datasets="datasets"
      @confirm="applyBlock"
    />

    <el-drawer v-model="settingsVisible" title="报表设置" size="min(760px, 100%)" destroy-on-close>
      <el-form ref="settingsRef" :model="settingsForm" :rules="settingsRules" label-position="top">
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <el-form-item label="名称" prop="name">
            <el-input v-model="settingsForm.name" maxlength="128" />
          </el-form-item>
          <el-form-item label="Code" prop="code">
            <el-input
              v-model="settingsForm.code"
              :disabled="Boolean(settingsForm.ID)"
              maxlength="64"
            />
          </el-form-item>
        </div>
        <el-form-item label="描述">
          <el-input v-model="settingsForm.description" type="textarea" :rows="2" maxlength="1024" />
        </el-form-item>
        <div
          class="my-4.5 flex items-center justify-between border-t border-[var(--el-border-color-light)] pt-4.5"
        >
          <strong>纸张与分页</strong>
        </div>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <el-form-item label="纸张">
            <el-radio-group v-model="settingsForm.definition.page.size">
              <el-radio-button value="A4">A4</el-radio-button>
              <el-radio-button value="A3">A3</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="方向">
            <el-radio-group v-model="settingsForm.definition.page.orientation">
              <el-radio-button value="portrait">纵向</el-radio-button>
              <el-radio-button value="landscape">横向</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </div>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <el-form-item label="页眉">
            <el-input v-model="settingsForm.definition.header" maxlength="1000" />
          </el-form-item>
          <el-form-item label="页脚">
            <el-input v-model="settingsForm.definition.footer" maxlength="1000" />
          </el-form-item>
        </div>
        <div
          class="my-4.5 flex items-center justify-between border-t border-[var(--el-border-color-light)] pt-4.5"
        >
          <strong>查询参数</strong>
          <el-button plain @click="addParameter">
            <svg-icon icon="lucide:plus" class="mr-1" />
            添加
          </el-button>
        </div>
        <div v-if="settingsForm.definition.parameters.length" class="grid gap-2.5">
          <div
            v-for="(parameter, index) in settingsForm.definition.parameters"
            :key="parameter._key"
            class="rounded-1.5 border border-[var(--el-border-color-light)] bg-[var(--el-fill-color-lighter)] p-3"
          >
            <div class="mb-2.5 flex items-center justify-between">
              <span>参数 {{ index + 1 }}</span>
              <el-button
                text
                type="danger"
                title="删除参数"
                @click="settingsForm.definition.parameters.splice(index, 1)"
              >
                <svg-icon icon="lucide:trash-2" />
              </el-button>
            </div>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <el-form-item label="数据块参数" required>
                <el-select
                  v-model="parameter.bindingKeys"
                  multiple
                  filterable
                  collapse-tags
                  @change="syncParameter(parameter)"
                >
                  <el-option
                    v-for="binding in availableBindings"
                    :key="binding.value"
                    :label="binding.label"
                    :value="binding.value"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="显示名称" required>
                <el-input v-model="parameter.label" maxlength="128" />
              </el-form-item>
              <el-form-item label="参数名" required>
                <el-input v-model="parameter.name" maxlength="64" />
              </el-form-item>
              <el-form-item label="类型">
                <el-input v-model="parameter.type" disabled />
              </el-form-item>
            </div>
            <el-form-item label="默认值">
              <ParameterInput v-model="parameter.defaultValue" :parameter="parameter" />
            </el-form-item>
          </div>
        </div>
        <el-empty v-else description="暂无查询参数" :image-size="50" />

        <template v-if="!settingsForm.ID || canManage">
          <div
            class="my-4.5 flex items-center justify-between border-t border-[var(--el-border-color-light)] pt-4.5"
          >
            <strong>角色授权</strong>
          </div>
          <div class="grid gap-2.5">
            <div
              v-for="(grant, index) in settingsForm.grants"
              :key="grant.authorityID"
              class="grid min-h-10.5 grid-cols-[minmax(110px,1fr)_repeat(5,auto)_32px] items-center gap-2 border border-[var(--el-border-color-light)] bg-[var(--el-fill-color-lighter)] px-2.5 py-1.5 max-[720px]:grid-cols-[1fr_auto]"
            >
              <span>{{ authorityName(grant.authorityID) }}</span>
              <el-checkbox v-model="grant.canView" disabled>查看</el-checkbox>
              <el-checkbox v-model="grant.canEdit" @change="normalizeGrant(grant)">
                编辑
              </el-checkbox>
              <el-checkbox v-model="grant.canExport" @change="normalizeGrant(grant)">
                导出
              </el-checkbox>
              <el-checkbox v-model="grant.canSchedule" @change="normalizeGrant(grant)">
                调度
              </el-checkbox>
              <el-checkbox v-model="grant.canManage" @change="normalizeGrant(grant)">
                管理
              </el-checkbox>
              <el-button text type="danger" @click="settingsForm.grants.splice(index, 1)">
                <svg-icon icon="lucide:trash-2" />
              </el-button>
            </div>
          </div>
          <div class="mt-2.5 flex gap-2 [&>.el-select]:flex-1">
            <el-select v-model="selectedAuthorityID" filterable clearable placeholder="选择角色">
              <el-option
                v-for="authority in availableAuthorities"
                :key="authority.id"
                :label="`${authority.name} (#${authority.id})`"
                :value="authority.id"
              />
            </el-select>
            <el-button plain :disabled="!selectedAuthorityID" @click="addGrant">添加角色</el-button>
          </div>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="settingsVisible = false">取消</el-button>
        <el-button type="primary" @click="applySettings">应用</el-button>
      </template>
    </el-drawer>

    <el-drawer v-model="runsVisible" title="导出任务" size="min(760px, 100%)">
      <el-table :data="runs" v-loading="runsLoading" stripe>
        <el-table-column prop="ID" label="#" width="70" />
        <el-table-column prop="format" label="格式" width="80" />
        <el-table-column label="状态" width="100">
          <template #default="scope">
            <el-tag :type="runTagType(scope.row.status)" effect="plain">
              {{ runStatusLabel(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="rowCount" label="行数" width="100" />
        <el-table-column label="邮件" min-width="130">
          <template #default="scope">
            <span v-if="!scope.row.deliveries?.length">-</span>
            <el-tag v-else :type="deliverySummary(scope.row).type" effect="plain">
              {{ deliverySummary(scope.row).label }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="时间" min-width="170">
          <template #default="scope">{{ formatTime(scope.row.CreatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="130" fixed="right">
          <template #default="scope">
            <el-button
              v-if="scope.row.status === 'success'"
              text
              type="primary"
              @click="downloadRun(scope.row)"
            >
              下载
            </el-button>
            <el-button
              v-if="['queued', 'running'].includes(scope.row.status)"
              text
              type="danger"
              @click="stopRun(scope.row)"
            >
              取消
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination
        v-if="runsTotal > runsPageSize"
        v-model:current-page="runsPage"
        :page-size="runsPageSize"
        :total="runsTotal"
        layout="prev, pager, next, total"
        class="mt-3.5 justify-end"
        @current-change="refreshRuns"
      />
      <div class="space-y-2.5 mt-2">
      <el-alert
        v-for="run in runs.filter((item) => item.errorMessage)"
        :key="run.ID"
        :title="`任务 #${run.ID}: ${run.errorMessage}`"
        type="error"
        :closable="false"
      />
      </div>
      <el-alert
        v-for="delivery in failedDeliveries"
        :key="`delivery-${delivery.ID}`"
        :title="`任务 #${delivery.runID} 邮件投递失败：${delivery.error || delivery.recipient}`"
        type="warning"
        :closable="false"
        class="mt-2.5"
      />
    </el-drawer>

    <el-drawer v-model="schedulesVisible" title="报表调度" size="min(780px, 100%)">
      <div class="mb-3 flex justify-end">
        <el-button type="primary" @click="editSchedule()">
          <svg-icon icon="lucide:plus" class="mr-1" />
          新建调度
        </el-button>
      </div>
      <el-table :data="schedules" v-loading="schedulesLoading" stripe>
        <el-table-column prop="name" label="名称" min-width="150" />
        <el-table-column prop="spec" label="Cron" min-width="130" />
        <el-table-column prop="timezone" label="时区" min-width="130" />
        <el-table-column prop="format" label="格式" width="80" />
        <el-table-column label="状态" width="90">
          <template #default="scope">
            <el-tag :type="scope.row.enabled ? 'success' : 'info'" effect="plain">
              {{ scope.row.enabled ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="下次执行" min-width="170">
          <template #default="scope">{{ formatTime(scope.row.nextRunAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button text type="primary" @click="editSchedule(scope.row)">编辑</el-button>
            <el-button text type="danger" @click="removeSchedule(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-drawer>

    <el-dialog
      v-model="scheduleEditorVisible"
      :title="scheduleForm.ID ? '编辑调度' : '新建调度'"
      width="min(560px, 96%)"
    >
      <el-form ref="scheduleRef" :model="scheduleForm" :rules="scheduleRules" label-position="top">
        <el-form-item label="名称" prop="name">
          <el-input v-model="scheduleForm.name" maxlength="128" />
        </el-form-item>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <el-form-item label="Cron" prop="spec">
            <el-input v-model="scheduleForm.spec" placeholder="0 8 * * 1-5" />
          </el-form-item>
          <el-form-item label="时区" prop="timezone">
            <el-select v-model="scheduleForm.timezone" filterable allow-create>
              <el-option label="Asia/Shanghai" value="Asia/Shanghai" />
              <el-option label="UTC" value="UTC" />
            </el-select>
          </el-form-item>
        </div>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <el-form-item label="格式">
            <el-radio-group v-model="scheduleForm.format">
              <el-radio-button value="xlsx">Excel（合并 Sheet）</el-radio-button>
              <el-radio-button value="xlsx_sheets">Excel（按内容块分 Sheet）</el-radio-button>
              <el-radio-button value="csv">CSV</el-radio-button>
              <el-radio-button value="pdf">PDF</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="状态">
            <el-switch v-model="scheduleForm.enabled" active-text="启用" />
          </el-form-item>
        </div>
        <el-form-item label="收件邮箱">
          <el-input
            v-model="scheduleForm.recipientText"
            type="textarea"
            :rows="3"
            placeholder="多个邮箱使用逗号或换行分隔"
          />
        </el-form-item>
        <div
          v-if="publishedDefinition?.parameters?.length"
          class="my-4.5 flex items-center justify-between border-t border-[var(--el-border-color-light)] pt-4.5"
        >
          <strong>固定参数</strong>
        </div>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <el-form-item
            v-for="parameter in publishedDefinition?.parameters || []"
            :key="parameter.name"
            :label="parameter.label"
          >
            <ParameterInput
              v-model="scheduleForm.parameters[parameter.name]"
              :parameter="parameter"
            />
          </el-form-item>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="scheduleEditorVisible = false">取消</el-button>
        <el-button type="primary" @click="submitSchedule">保存</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="revisionsVisible" title="版本历史" size="min(560px, 100%)">
      <el-timeline v-loading="revisionsLoading">
        <el-timeline-item
          v-for="revision in revisions"
          :key="revision.ID"
          :timestamp="formatTime(revision.createdAt)"
          placement="top"
          :type="revision.publishedAt ? 'success' : 'primary'"
        >
          <div
            class="grid gap-2 border border-[var(--el-border-color-light)] px-3 py-2.5 [&>code]:text-[var(--el-text-color-secondary)] [&>div]:flex [&>div]:items-center [&>div]:gap-2"
          >
            <div>
              <strong>Revision {{ revision.revision }}</strong>
              <el-tag v-if="revision.publishedAt" type="success" effect="plain" size="small">
                已发布
              </el-tag>
            </div>
            <code>{{ revision.contractHash.slice(0, 12) }}</code>
            <el-button
              v-if="revision.ID !== current?.revision?.ID"
              text
              type="primary"
              @click="restoreRevision(revision)"
            >
              恢复为草稿
            </el-button>
          </div>
        </el-timeline-item>
      </el-timeline>
      <el-pagination
        v-if="revisionsTotal > revisionsPageSize"
        v-model:current-page="revisionsPage"
        :page-size="revisionsPageSize"
        :total="revisionsTotal"
        layout="prev, pager, next, total"
        class="mt-3.5 justify-end"
        @current-change="refreshRevisions"
      />
    </el-drawer>

    <el-dialog v-model="exportVisible" title="导出已发布版本" width="min(560px, 96%)">
      <el-form label-position="top">
        <el-form-item label="格式">
          <el-radio-group v-model="exportForm.format">
            <el-radio-button value="xlsx">Excel（合并 Sheet）</el-radio-button>
            <el-radio-button value="xlsx_sheets">Excel（按内容块分 Sheet）</el-radio-button>
            <el-radio-button value="csv">CSV</el-radio-button>
            <el-radio-button value="pdf">PDF</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <div
          v-if="publishedDefinition?.parameters?.length"
          class="grid grid-cols-1 gap-3 sm:grid-cols-2"
        >
          <el-form-item
            v-for="parameter in publishedDefinition.parameters"
            :key="parameter.name"
            :label="parameter.label"
            :required="parameter.required"
          >
            <ParameterInput
              v-model="exportForm.parameters[parameter.name]"
              :parameter="parameter"
            />
          </el-form-item>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="exportVisible = false">取消</el-button>
        <el-button type="primary" @click="submitExport">创建任务</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="copyVisible" title="复制报表" width="min(480px, 96%)">
      <el-form ref="copyRef" :model="copyForm" :rules="settingsRules" label-position="top">
        <el-form-item label="名称" prop="name">
          <el-input v-model="copyForm.name" maxlength="128" />
        </el-form-item>
        <el-form-item label="Code" prop="code">
          <el-input v-model="copyForm.code" maxlength="64" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="copyVisible = false">取消</el-button>
        <el-button type="primary" @click="submitCopy">复制</el-button>
      </template>
    </el-dialog>
    </template>
  </div>
</template>

<script setup>
  import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import draggable from 'vuedraggable'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { getAuthorityList } from '@/api/authority'
  import { useBtnAuth } from '@/utils/btnAuth'
  import { describeDataset, getDatasetList } from '@/plugin/dataset/api/dataset'
  import {
    cancelRun,
    copyReport,
    createExport,
    createReport,
    deleteReport,
    deleteSchedule,
    downloadArtifact,
    findReport,
    getReportList,
    getRevisionList,
    getRunList,
    getScheduleList,
    previewReport,
    publishReport,
    rollbackReport,
    saveSchedule,
    setReportEnabled,
    updateReport
  } from '@/plugin/report/api/report'
  import BlockEditor from '@/plugin/report/components/block-editor.vue'
  import ParameterInput from '@/plugin/report/components/parameter-input.vue'
  import ReportRenderer from '@/plugin/report/components/report-renderer.vue'
  import {
    blockTypes,
    buildBlockPreviewDefinition,
    cloneValue,
    createEmptyBlock,
    createEmptyReport,
    hydrateReport,
    normalizeDefault,
    parameterOptions,
    scrollToReportBlock
  } from '@/plugin/report/utils/report'
  import {
    canEditReportMode,
    reportRouteLocation,
    resolveReportItemActions,
    resolveReportRoute
  } from '@/plugin/report/utils/report-view'

  defineOptions({ name: 'CustomReport' })
  const btnAuth = useBtnAuth()
  const route = useRoute()
  const router = useRouter()
  const reportList = ref([])
  const reportMode = ref('list')
  const currentReportID = ref()
  const current = ref(null)
  const datasets = ref([])
  const previewResults = ref([])
  const publishedDefinition = ref(null)
  const listLoading = ref(false)
  const reportPagination = reactive({ page: 1, pageSize: 20, total: 0 })
  const loading = ref(false)
  const saving = ref(false)
  const previewing = ref(false)
  const dirty = ref(false)
  const parameterValues = reactive({})
  const selectedBlockKey = ref('')
  const reportScrollContainer = ref()
  const blockEditorVisible = ref(false)
  const editingBlock = ref(createEmptyBlock())
  const editingBlockIndex = ref(-1)
  const settingsVisible = ref(false)
  const settingsRef = ref()
  const settingsForm = reactive(createEmptyReport())
  const blockDescriptions = reactive({})
  const authorities = ref([])
  const selectedAuthorityID = ref()
  const parameterKey = ref(0)
  const runsVisible = ref(false)
  const runs = ref([])
  const runsLoading = ref(false)
  const runsPage = ref(1)
  const runsTotal = ref(0)
  const runsPageSize = 20
  const schedulesVisible = ref(false)
  const schedules = ref([])
  const schedulesLoading = ref(false)
  const scheduleEditorVisible = ref(false)
  const scheduleRef = ref()
  const emptySchedule = () => ({
    ID: 0,
    reportID: current.value?.ID,
    name: '',
    spec: '0 8 * * 1-5',
    timezone: 'Asia/Shanghai',
    format: 'xlsx',
    parameters: {},
    recipientText: '',
    enabled: true
  })
  const scheduleForm = reactive(emptySchedule())
  const revisionsVisible = ref(false)
  const revisions = ref([])
  const revisionsLoading = ref(false)
  const revisionsPage = ref(1)
  const revisionsTotal = ref(0)
  const revisionsPageSize = 50
  const copyVisible = ref(false)
  const copyRef = ref()
  const copyForm = reactive({ name: '', code: '' })
  const exportVisible = ref(false)
  const exportForm = reactive({ format: 'xlsx', parameters: {} })
  let previewController
  let previewSequence = 0
  let appliedBlockPreviewSequence = 0
  let runTimer
  let reportSearchTimer
  let reportSearchSequence = 0
  let reportLoadSequence = 0

  const reportActions = (report = {}) => resolveReportItemActions(report, btnAuth)
  const canEdit = computed(() =>
    current.value?.ID
      ? canEditReportMode(reportMode.value, current.value, btnAuth)
      : Boolean(reportMode.value === 'edit' && btnAuth.reportCreate)
  )
  const canManage = computed(() =>
    Boolean(reportMode.value === 'edit' && btnAuth.reportManage && current.value?.canManage)
  )
  const canExport = computed(() => Boolean(btnAuth.reportExport && current.value?.canExport))
  const canSchedule = computed(() => Boolean(btnAuth.reportSchedule && current.value?.canSchedule))
  const availableAuthorities = computed(() => {
    const ids = new Set(settingsForm.grants.map((item) => Number(item.authorityID)))
    return authorities.value.filter((item) => !ids.has(item.id))
  })
  const availableBindings = computed(() => {
    const result = []
    for (const block of settingsForm.definition.blocks || []) {
      for (const parameter of blockDescriptions[block.key]?.parameters || []) {
        result.push({
          value: `${block.key}::${parameter.name}`,
          label: `${block.title} / ${parameter.label || parameter.name}`,
          blockKey: block.key,
          parameter
        })
      }
    }
    return result
  })
  const settingsRules = {
    name: [{ required: true, message: '请输入报表名称', trigger: 'blur' }],
    code: [
      { required: true, message: '请输入 Code', trigger: 'blur' },
      { pattern: /^[A-Za-z][A-Za-z0-9_-]{1,63}$/, message: 'Code 格式不合法', trigger: 'blur' }
    ]
  }
  const scheduleRules = {
    name: [{ required: true, message: '请输入调度名称', trigger: 'blur' }],
    spec: [{ required: true, message: '请输入 Cron', trigger: 'blur' }],
    timezone: [{ required: true, message: '请输入时区', trigger: 'change' }]
  }

  const loadDatasets = async () => {
    if (datasets.value.length) {
      return
    }
    const res = await getDatasetList({ page: 1, pageSize: 100, status: 'enabled' })
    if (res.code === 0) {
      datasets.value = res.data.list || []
    }
  }
  const loadList = async () => {
    listLoading.value = true
    try {
      const res = await getReportList({
        page: reportPagination.page,
        pageSize: reportPagination.pageSize
      })
      if (res.code !== 0) {
        return
      }
      reportList.value = res.data.list || []
      reportPagination.total = res.data.total || 0
    } finally {
      listLoading.value = false
    }
  }
  const handleReportPageSizeChange = () => {
    reportPagination.page = 1
    loadList()
  }
  const handleReportPageChange = () => {
    loadList()
  }
  const openReport = async (report, mode) => {
    const actions = reportActions(report)
    if (!actions.view || (mode === 'edit' && !actions.edit)) return
    await router.push(reportRouteLocation(report.ID, mode))
  }
  const returnToReportList = async () => {
    if (route.name === 'customReport') {
      clearReportState()
      await loadList()
      return
    }
    await router.push({ name: 'customReport' })
  }
  const changeReport = async (id) => {
    const item = reportList.value.find((report) => report.ID === id)
    const mode = reportMode.value === 'edit' && reportActions(item).edit ? 'edit' : 'view'
    await router.push(reportRouteLocation(id, mode))
  }
  const switchToEditMode = async () => {
    if (!reportActions(current.value).edit) return
    await router.push(reportRouteLocation(current.value.ID, 'edit'))
  }
  const clearReportState = () => {
    reportLoadSequence++
    cancelPreview()
    reportMode.value = 'list'
    currentReportID.value = undefined
    current.value = null
    publishedDefinition.value = null
    previewResults.value = []
    selectedBlockKey.value = ''
    dirty.value = false
  }
  const syncReportRoute = async () => {
    const target = resolveReportRoute(route)
    if (target.mode === 'list') {
      clearReportState()
      if (route.name !== 'customReport') {
        await router.replace({ name: 'customReport' })
        return
      }
      await loadList()
      return
    }

    const reportUnchanged =
      currentReportID.value === target.reportID &&
      reportMode.value === target.mode &&
      current.value?.ID
    reportMode.value = target.mode
    currentReportID.value = target.reportID
    if (!reportList.value.length) await loadList()
    if (reportUnchanged) {
      if (target.mode === 'edit' && !reportActions(current.value).edit) {
        reportMode.value = 'view'
        await router.replace(reportRouteLocation(target.reportID, 'view'))
      } else if (target.mode === 'edit' && !datasets.value.length) {
        await loadDatasets()
      }
      return
    }
    current.value = null
    await loadReport(target.reportID)
  }
  const searchReports = (name) => {
    clearTimeout(reportSearchTimer)
    const sequence = ++reportSearchSequence
    reportSearchTimer = setTimeout(async () => {
      listLoading.value = true
      try {
        const res = await getReportList({ page: 1, pageSize: 100, name: name?.trim() || '' })
        if (res.code !== 0 || sequence !== reportSearchSequence) {
          return
        }
        const list = res.data.list || []
        const selected =
          current.value && !list.some((item) => item.ID === current.value.ID) ? [current.value] : []
        reportList.value = [...selected, ...list]
      } finally {
        if (sequence === reportSearchSequence) {
          listLoading.value = false
        }
      }
    }, 250)
  }
  const loadReport = async (id) => {
    if (!id) {
      return
    }
    const sequence = ++reportLoadSequence
    loading.value = true
    cancelPreview()
    try {
      const draft = Boolean(reportMode.value === 'edit' && btnAuth.reportEdit)
      const res = await findReport({ id, draft })
      if (res.code !== 0 || id !== currentReportID.value || sequence !== reportLoadSequence) {
        return
      }
      current.value = hydrateReport(res.data)
      if (!reportList.value.some((item) => item.ID === current.value.ID)) {
        reportList.value = [current.value, ...reportList.value]
      }
      const shouldFallbackToView = reportMode.value === 'edit' && !reportActions(current.value).edit
      if (shouldFallbackToView) reportMode.value = 'view'
      publishedDefinition.value = null
      if (current.value.publishedRevisionID) {
        if (current.value.revision?.ID === current.value.publishedRevisionID) {
          publishedDefinition.value = cloneValue(current.value.definition)
        } else {
          const published = await findReport({ id, draft: false })
          if (
            published.code === 0 &&
            id === currentReportID.value &&
            sequence === reportLoadSequence
          ) {
            publishedDefinition.value = cloneValue(published.data.definition)
          }
        }
      }
      if (sequence !== reportLoadSequence) {
        return
      }
      dirty.value = false
      selectedBlockKey.value = current.value.definition.blocks[0]?.key || ''
      initializeParameters()
      if (current.value.revision) {
        await runPreview()
      }
      if (reportMode.value === 'edit' && !datasets.value.length) {
        await loadDatasets()
      }
      if (shouldFallbackToView) {
        await router.replace(reportRouteLocation(id, 'view'))
      }
    } finally {
      if (sequence === reportLoadSequence) {
        loading.value = false
      }
    }
  }
  const createNew = async () => {
    reportLoadSequence++
    reportMode.value = 'edit'
    await loadDatasets()
    currentReportID.value = undefined
    current.value = createEmptyReport()
    publishedDefinition.value = null
    current.value.canEdit = true
    current.value.canManage = true
    current.value.canExport = true
    dirty.value = true
    previewResults.value = []
    selectedBlockKey.value = ''
    openSettings()
  }
  const markDirty = () => {
    dirty.value = true
  }
  const selectStructureBlock = async (key) => {
    selectedBlockKey.value = key
    await nextTick()
    scrollToReportBlock(reportScrollContainer.value, key)
  }
  const addBlock = async (type) => {
    await loadDatasets()
    editingBlock.value = createEmptyBlock(type, current.value.definition.blocks.length)
    editingBlockIndex.value = -1
    blockEditorVisible.value = true
  }
  const editBlock = async (block, index) => {
    await loadDatasets()
    editingBlock.value = cloneValue(block)
    editingBlockIndex.value = index
    blockEditorVisible.value = true
  }
  const applyBlock = async (block) => {
    if (editingBlockIndex.value >= 0) {
      current.value.definition.blocks.splice(editingBlockIndex.value, 1, block)
    } else {
      current.value.definition.blocks.push(block)
    }
    selectedBlockKey.value = block.key
    markDirty()
    await previewAppliedBlock(block)
  }
  const removeBlock = async (index) => {
    await ElMessageBox.confirm(
      `确认删除“${current.value.definition.blocks[index].title}”吗？`,
      '删除内容块',
      { type: 'warning' }
    )
    current.value.definition.blocks.splice(index, 1)
    selectedBlockKey.value = current.value.definition.blocks[0]?.key || ''
    markDirty()
  }
  const initializeParameters = () => {
    Object.keys(parameterValues).forEach((key) => delete parameterValues[key])
    for (const parameter of current.value?.definition.parameters || []) {
      parameterValues[parameter.name] = normalizeDefault(parameter.type, parameter.defaultValue)
    }
  }
  const cancelPreview = () => {
    previewSequence++
    appliedBlockPreviewSequence++
    previewController?.abort()
    previewController = undefined
    previewing.value = false
  }
  const runPreview = async () => {
    if (!current.value?.ID) {
      return
    }
    const sequence = ++previewSequence
    appliedBlockPreviewSequence++
    previewController?.abort()
    const controller = new AbortController()
    previewController = controller
    previewing.value = true
    try {
      const res = await previewReport(
        {
          reportID: current.value.ID,
          draft: canEdit.value,
          parameters: cloneValue(parameterValues)
        },
        { signal: controller.signal }
      )
      if (res.code === 0 && sequence === previewSequence) {
        previewResults.value = res.data.blocks || []
      }
    } catch (error) {
      if (error?.code !== 'ERR_CANCELED') {
        console.error(error)
      }
    } finally {
      if (sequence === previewSequence) {
        previewing.value = false
        previewController = undefined
      }
    }
  }

  const replacePreviewResult = (result) => {
    const index = previewResults.value.findIndex((item) => item.key === result.key)
    if (index >= 0) {
      previewResults.value.splice(index, 1, result)
      return
    }
    previewResults.value.push(result)
  }
  const previewAppliedBlock = async (block) => {
    previewSequence++
    previewController?.abort()
    previewController = undefined
    const sequence = ++appliedBlockPreviewSequence
    const previousIndex = previewResults.value.findIndex((item) => item.key === block.key)
    if (previousIndex >= 0) {
      previewResults.value.splice(previousIndex, 1)
    }
    if (block.type === 'text' || block.type === 'image') {
      return
    }

    previewing.value = true
    const controller = new AbortController()
    previewController = controller
    try {
      const res = await previewReport(
        {
          definition: buildBlockPreviewDefinition(
            block,
            current.value.definition.parameters
          ),
          parameters: cloneValue(parameterValues)
        },
        { signal: controller.signal }
      )
      if (sequence !== appliedBlockPreviewSequence) {
        return
      }
      if (res.code === 0) {
        const result = res.data?.blocks?.[0]
        if (result) {
          replacePreviewResult(result)
        }
      } else {
        replacePreviewResult({
          key: block.key,
          type: block.type,
          title: block.title,
          chart: block.chart,
          error: res.msg || '内容块预览失败'
        })
      }
    } catch (error) {
      if (error?.code !== 'ERR_CANCELED' && sequence === appliedBlockPreviewSequence) {
        replacePreviewResult({
          key: block.key,
          type: block.type,
          title: block.title,
          chart: block.chart,
          error: error?.message || '内容块预览失败'
        })
      }
    } finally {
      if (sequence === appliedBlockPreviewSequence) {
        previewing.value = false
        previewController = undefined
      }
    }
  }

  const openSettings = async () => {
    await loadDatasets()
    Object.assign(settingsForm, hydrateReport(current.value || createEmptyReport()))
    settingsForm.definition.parameters = settingsForm.definition.parameters.map((item) => ({
      ...item,
      _key: ++parameterKey.value,
      bindingKeys: (item.bindings || []).map(
        (binding) => `${binding.blockKey}::${binding.parameter}`
      )
    }))
    await Promise.all(
      settingsForm.definition.blocks.filter((block) => block.datasetCode).map(loadBlockDescription)
    )
    if (!settingsForm.ID || canManage.value) {
      await loadAuthorities()
    }
    settingsVisible.value = true
  }
  const loadBlockDescription = async (block) => {
    if (!block.datasetCode || blockDescriptions[block.key]) {
      return
    }
    const res = await describeDataset({ code: block.datasetCode, revision: block.revision || 0 })
    if (res.code === 0) {
      blockDescriptions[block.key] = res.data
    }
  }
  const addParameter = () => {
    settingsForm.definition.parameters.push({
      _key: ++parameterKey.value,
      name: '',
      label: '',
      type: 'string',
      required: false,
      defaultValue: undefined,
      options: [],
      bindings: [],
      bindingKeys: []
    })
  }
  const syncParameter = (parameter) => {
    const selected = (parameter.bindingKeys || [])
      .map((key) => availableBindings.value.find((item) => item.value === key))
      .filter(Boolean)
    if (!selected.length) {
      return
    }
    const type = selected[0].parameter.type
    const compatible = selected.filter((item) => item.parameter.type === type)
    if (compatible.length !== selected.length) {
      parameter.bindingKeys = compatible.map((item) => item.value)
      ElMessage.warning('同一个报表参数只能绑定相同类型的数据块参数')
    }
    const binding = compatible[0]
    parameter.type = type
    parameter.required = compatible.some((item) => item.parameter.required)
    parameter.label ||= binding.parameter.label || binding.parameter.name
    parameter.name ||= `${binding.blockKey}_${binding.parameter.name}`.replace(
      /[^A-Za-z0-9_]/g,
      '_'
    )
    parameter.options = parameterOptions(binding.parameter)
    parameter.defaultValue = normalizeDefault(parameter.type, binding.parameter.defaultValue)
  }
  const applySettings = async () => {
    try {
      await settingsRef.value?.validate()
    } catch (_) {
      return
    }
    const params = settingsForm.definition.parameters
    if (
      params.some((item) => !item.name || !item.label || !item.type || !item.bindingKeys?.length)
    ) {
      ElMessage.warning('请完善报表参数')
      return
    }
    const targets = params.flatMap((item) => item.bindingKeys)
    if (new Set(targets).size !== targets.length) {
      ElMessage.warning('同一个数据块参数不能被多个报表参数重复绑定')
      return
    }
    const source = hydrateReport(settingsForm)
    source.definition.parameters = params.map(({ _key, bindingKeys, ...item }) => ({
      ...item,
      bindings: bindingKeys.map((key) => {
        const [blockKey, parameter] = key.split('::')
        return { blockKey, parameter }
      })
    }))
    current.value = { ...current.value, ...source, definition: source.definition }
    initializeParameters()
    markDirty()
    settingsVisible.value = false
  }
  const serializable = () => {
    const payload = {
      ID: current.value.ID || 0,
      version: current.value.version || 0,
      name: current.value.name,
      code: current.value.code,
      description: current.value.description || '',
      definition: cloneValue(current.value.definition)
    }
    if (!payload.ID || canManage.value) {
      payload.grants = cloneValue(current.value.grants || [])
    }
    return payload
  }
  const saveCurrent = async () => {
    if (!current.value.name || !current.value.code) {
      openSettings()
      return
    }
    if (!current.value.definition.blocks.length) {
      ElMessage.warning('请至少添加一个内容块')
      return
    }
    saving.value = true
    try {
      const payload = serializable()
      const res = payload.ID ? await updateReport(payload) : await createReport(payload)
      if (res.code !== 0) {
        if (res.data?.reason === 'conflict') {
          await loadReport(currentReportID.value)
        }
        return
      }
      current.value = hydrateReport(res.data)
      currentReportID.value = current.value.ID
      dirty.value = false
      initializeParameters()
      ElMessage.success(payload.ID ? '报表已保存' : '报表已创建')
      const savedID = current.value.ID
      await loadList()
      const alreadyOnEditRoute =
        route.name === 'customReportEdit' && Number(route.params.id) === savedID
      if (!alreadyOnEditRoute) {
        await router.push(reportRouteLocation(savedID, 'edit'))
        return
      }
      await loadReport(savedID)
    } finally {
      saving.value = false
    }
  }
  const publishCurrent = async () => {
    if (dirty.value) {
      ElMessage.warning('请先保存草稿')
      return
    }
    const res = await publishReport({ reportID: current.value.ID, version: current.value.version })
    if (res.code === 0) {
      current.value = hydrateReport(res.data)
      ElMessage.success('报表已发布')
      const reportID = current.value.ID
      await loadList()
      await loadReport(reportID)
    }
  }
  const toggleEnabled = async () => {
    const enabled = current.value.status !== 'enabled'
    const res = await setReportEnabled({
      reportID: current.value.ID,
      version: current.value.version,
      enabled
    })
    if (res.code === 0) {
      current.value = hydrateReport(res.data)
      const reportID = current.value.ID
      await loadList()
      await loadReport(reportID)
    }
  }
  const removeCurrent = async () => {
    await ElMessageBox.confirm(`确认删除报表“${current.value.name}”吗？`, '删除报表', {
      type: 'warning'
    })
    const res = await deleteReport({ id: current.value.ID })
    if (res.code === 0) {
      ElMessage.success('报表已删除')
      currentReportID.value = undefined
      current.value = null
      publishedDefinition.value = null
      await router.push({ name: 'customReport' })
    }
  }
  const removeReport = async (report) => {
    await ElMessageBox.confirm(`确认删除报表“${report.name}”吗？`, '删除报表', {
      type: 'warning'
    })
    const res = await deleteReport({ id: report.ID })
    if (res.code !== 0) {
      return
    }
    ElMessage.success('报表已删除')
    if (reportList.value.length === 1 && reportPagination.page > 1) {
      reportPagination.page--
    }
    await loadList()
  }

  const parameterDefaults = (definition, seed = {}) =>
    Object.fromEntries(
      (definition?.parameters || []).map((parameter) => [
        parameter.name,
        Object.prototype.hasOwnProperty.call(seed, parameter.name)
          ? cloneValue(seed[parameter.name])
          : normalizeDefault(parameter.type, parameter.defaultValue)
      ])
    )
  const missingRequiredParameter = (definition, values) =>
    (definition?.parameters || []).find((parameter) => {
      if (!parameter.required) {
        return false
      }
      const value = values[parameter.name]
      return (
        value === undefined ||
        value === null ||
        value === '' ||
        (Array.isArray(value) && value.length === 0)
      )
    })
  const openExport = (format) => {
    if (!publishedDefinition.value) {
      ElMessage.warning('已发布版本不可用')
      return
    }
    const seed = {}
    for (const parameter of publishedDefinition.value.parameters || []) {
      const draftParameter = current.value.definition.parameters?.find(
        (item) => item.name === parameter.name && item.type === parameter.type
      )
      if (draftParameter) {
        seed[parameter.name] = parameterValues[parameter.name]
      }
    }
    Object.assign(exportForm, {
      format,
      parameters: parameterDefaults(publishedDefinition.value, seed)
    })
    exportVisible.value = true
  }
  const submitExport = async () => {
    const missing = missingRequiredParameter(publishedDefinition.value, exportForm.parameters)
    if (missing) {
      ElMessage.warning(`请填写${missing.label}`)
      return
    }
    const res = await createExport({
      reportID: current.value.ID,
      format: exportForm.format,
      parameters: cloneValue(exportForm.parameters),
      idempotencyKey: crypto.randomUUID()
    })
    if (res.code === 0) {
      exportVisible.value = false
      ElMessage.success('导出任务已创建')
      openRuns()
    }
  }
  const openRuns = () => {
    runsVisible.value = true
    runsPage.value = 1
    refreshRuns()
    clearInterval(runTimer)
    runTimer = setInterval(() => {
      if (
        runsVisible.value &&
        runs.value.some((item) => ['queued', 'running'].includes(item.status))
      ) {
        refreshRuns()
      }
    }, 2000)
  }
  const refreshRuns = async () => {
    if (!current.value?.ID) {
      return
    }
    runsLoading.value = true
    try {
      const res = await getRunList({
        page: runsPage.value,
        pageSize: runsPageSize,
        reportID: current.value.ID
      })
      if (res.code === 0) {
        runs.value = res.data.list || []
        runsTotal.value = res.data.total || 0
      }
    } finally {
      runsLoading.value = false
    }
  }
  const stopRun = async (run) => {
    const res = await cancelRun({ id: run.ID })
    if (res.code === 0) {
      refreshRuns()
    }
  }
  const downloadRun = async (run) => {
    try {
      const response = await downloadArtifact({ runID: run.ID })
      const blob = response.data instanceof Blob ? response.data : new Blob([response.data])
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = run.artifact?.fileName || `report.${run.format}`
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      window.setTimeout(() => URL.revokeObjectURL(url), 0)
    } catch (error) {
      ElMessage.error(error?.message || '报表文件下载失败')
    }
  }
  const openSchedules = () => {
    if (!publishedDefinition.value) {
      ElMessage.warning('已发布版本不可用')
      return
    }
    schedulesVisible.value = true
    refreshSchedules()
  }
  const refreshSchedules = async () => {
    schedulesLoading.value = true
    try {
      const res = await getScheduleList({ page: 1, pageSize: 100, reportID: current.value.ID })
      if (res.code === 0) {
        schedules.value = res.data.list || []
      }
    } finally {
      schedulesLoading.value = false
    }
  }
  const editSchedule = (schedule) => {
    const source = schedule ? cloneValue(schedule) : emptySchedule()
    Object.assign(scheduleForm, emptySchedule(), source, {
      reportID: current.value.ID,
      parameters: parameterDefaults(publishedDefinition.value, source.parameters || {}),
      recipientText: (source.recipients || []).join('\n')
    })
    scheduleEditorVisible.value = true
  }
  const submitSchedule = async () => {
    try {
      await scheduleRef.value?.validate()
    } catch (_) {
      return
    }
    const missing = missingRequiredParameter(publishedDefinition.value, scheduleForm.parameters)
    if (missing) {
      ElMessage.warning(`请填写${missing.label}`)
      return
    }
    const recipients = scheduleForm.recipientText
      .split(/[\s,;]+/)
      .map((item) => item.trim())
      .filter(Boolean)
    const res = await saveSchedule({
      ID: scheduleForm.ID || 0,
      reportID: current.value.ID,
      name: scheduleForm.name,
      spec: scheduleForm.spec,
      timezone: scheduleForm.timezone,
      format: scheduleForm.format,
      parameters: cloneValue(scheduleForm.parameters),
      recipients,
      enabled: scheduleForm.enabled
    })
    if (res.code === 0) {
      ElMessage.success('调度已保存')
      scheduleEditorVisible.value = false
      refreshSchedules()
    }
  }
  const removeSchedule = async (schedule) => {
    await ElMessageBox.confirm(`确认删除调度“${schedule.name}”吗？`, '删除调度', {
      type: 'warning'
    })
    const res = await deleteSchedule({ id: schedule.ID })
    if (res.code === 0) {
      refreshSchedules()
    }
  }
  const openRevisions = () => {
    revisionsPage.value = 1
    revisionsVisible.value = true
    refreshRevisions()
  }
  const refreshRevisions = async () => {
    revisionsLoading.value = true
    try {
      const res = await getRevisionList({
        page: revisionsPage.value,
        pageSize: revisionsPageSize,
        reportID: current.value.ID
      })
      if (res.code === 0) {
        revisions.value = res.data.list || []
        revisionsTotal.value = res.data.total || 0
      }
    } finally {
      revisionsLoading.value = false
    }
  }
  const restoreRevision = async (revision) => {
    await ElMessageBox.confirm(
      `确认将 Revision ${revision.revision} 恢复为新草稿吗？`,
      '恢复版本',
      { type: 'warning' }
    )
    const res = await rollbackReport({
      reportID: current.value.ID,
      revision: revision.revision,
      version: current.value.version
    })
    if (res.code === 0) {
      current.value = hydrateReport(res.data)
      dirty.value = false
      revisionsVisible.value = false
      initializeParameters()
      ElMessage.success('已恢复为新草稿')
      const reportID = current.value.ID
      await loadList()
      await loadReport(reportID)
    }
  }
  const openCopy = () => {
    copyForm.name = `${current.value.name} 副本`
    copyForm.code = `${current.value.code}_copy`
    copyVisible.value = true
  }
  const submitCopy = async () => {
    try {
      await copyRef.value?.validate()
    } catch (_) {
      return
    }
    const res = await copyReport({
      reportID: current.value.ID,
      name: copyForm.name,
      code: copyForm.code
    })
    if (res.code === 0) {
      copyVisible.value = false
      ElMessage.success('报表已复制')
      await loadList()
      await router.push(reportRouteLocation(res.data.report.ID, 'edit'))
    }
  }

  const flattenAuthorities = (nodes, result = []) => {
    for (const node of nodes || []) {
      const id = Number(node.authorityId || node.ID || node.id)
      if (id) {
        result.push({ id, name: node.authorityName || node.name || `角色 #${id}` })
      }
      flattenAuthorities(node.children, result)
    }
    return result
  }
  const loadAuthorities = async () => {
    if (authorities.value.length) {
      return
    }
    const res = await getAuthorityList()
    if (res.code === 0) {
      authorities.value = flattenAuthorities(res.data)
    }
  }
  const authorityName = (id) =>
    authorities.value.find((item) => item.id === Number(id))?.name || `角色 #${id}`
  const normalizeGrant = (grant) => {
    if (grant.canManage) {
      Object.assign(grant, { canView: true, canEdit: true, canExport: true, canSchedule: true })
    }
    if (grant.canEdit || grant.canExport || grant.canSchedule) {
      grant.canView = true
    }
  }
  const addGrant = () => {
    const authorityID = Number(selectedAuthorityID.value)
    if (!authorityID) {
      return
    }
    settingsForm.grants.push({
      authorityID,
      canView: true,
      canEdit: false,
      canManage: false,
      canExport: false,
      canSchedule: false
    })
    selectedAuthorityID.value = undefined
  }
  const statusLabel = (status) =>
    ({ draft: '草稿', enabled: '已发布', disabled: '已停用' })[status] || status
  const runStatusLabel = (status) =>
    ({
      queued: '排队中',
      running: '生成中',
      success: '已完成',
      failed: '失败',
      canceled: '已取消'
    })[status] || status
  const runTagType = (status) =>
    ({ success: 'success', failed: 'danger', canceled: 'info', running: 'warning' })[status] ||
    'info'
  const failedDeliveries = computed(() =>
    runs.value.flatMap((run) =>
      (run.deliveries || [])
        .filter((item) => item.status === 'failed')
        .map((item) => ({ ...item, runID: run.ID }))
    )
  )
  const deliverySummary = (run) => {
    const deliveries = run.deliveries || []
    const success = deliveries.filter((item) => item.status === 'success').length
    const failed = deliveries.filter((item) => item.status === 'failed').length
    if (failed) {
      return { type: 'danger', label: `${success}/${deliveries.length} 成功` }
    }
    if (success === deliveries.length) {
      return { type: 'success', label: `${success}/${deliveries.length} 成功` }
    }
    return { type: 'warning', label: `${success}/${deliveries.length} 投递中` }
  }
  const formatTime = (value) =>
    value ? new Date(value).toLocaleString('zh-CN', { hour12: false }) : '-'

  onMounted(syncReportRoute)
  watch(
    () => [route.name, route.params.id],
    () => syncReportRoute()
  )
  onBeforeUnmount(() => {
    cancelPreview()
    clearInterval(runTimer)
    clearTimeout(reportSearchTimer)
  })
</script>
