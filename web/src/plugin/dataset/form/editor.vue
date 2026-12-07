<template>
  <div class="kma-form-box">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <div>
        <div class="text-lg font-semibold">{{ form.ID ? '编辑数据集' : '新增数据集' }}</div>
      </div>
      <div class="flex gap-2">
        <el-button @click="back">
          <svg-icon icon="lucide:arrow-left" class="mr-1 h-4 w-4" />
          返回
        </el-button>
        <el-button type="primary" :loading="saving" @click="saveDataset()">
          <svg-icon icon="lucide:save" class="mr-1 h-4 w-4" />
          保存草稿
        </el-button>
        <el-button
          type="success"
          :loading="publishing"
          :disabled="!form.ID"
          @click="publishCurrent"
        >
          <svg-icon icon="lucide:send" class="mr-1 h-4 w-4" />
          发布
        </el-button>
      </div>
    </div>

    <el-steps :active="activeStep" finish-status="success" align-center class="mb-2">
      <el-step title="基本信息" />
      <el-step title="数据配置" />
      <el-step title="字段" />
      <el-step title="参数" />
      <el-step title="权限" />
      <el-step title="测试" />
    </el-steps>

    <el-form
      ref="elFormRef"
      :model="form"
      :rules="rules"
      label-position="top"
      @submit.prevent
    >
      <el-tabs v-model="activeTab" type="border-card" @tab-change="handleTabChange">
        <el-tab-pane label="基本信息" name="basic" class="pt-4">
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <el-form-item label="名称" prop="name">
              <el-input v-model="form.name" clearable maxlength="128" placeholder="例如：订单销售统计" />
            </el-form-item>
            <el-form-item label="Code" prop="code">
              <el-input
                v-model="form.code"
                clearable
                maxlength="64"
                :disabled="Boolean(form.ID)"
                placeholder="稳定标识，例如 sales_statistics"
              />
            </el-form-item>
          </div>
          <el-form-item label="描述">
            <el-input
              v-model="form.description"
              type="textarea"
              :rows="3"
              maxlength="1024"
              show-word-limit
              placeholder="描述数据集的业务含义和使用边界"
            />
          </el-form-item>
          <el-form-item label="状态">
            <el-radio-group v-model="form.status">
              <el-radio-button label="enabled">启用</el-radio-button>
              <el-radio-button label="disabled">停用</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </el-tab-pane>

        <el-tab-pane label="数据配置" name="source" class="pt-4">
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <el-form-item label="数据类型">
              <el-radio-group v-model="form.type" @change="handleTypeChange">
                <el-radio-button label="table">Table</el-radio-button>
                <el-radio-button label="sql">SQL</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="GORM 连接别名">
              <el-select v-model="form.source.connectionAlias" class="w-full" @change="handleConnectionChange">
                <el-option
                  v-for="connection in connections"
                  :key="connection"
                  :label="connection"
                  :value="connection"
                />
              </el-select>
            </el-form-item>
          </div>

          <template v-if="form.type === 'table'">
            <el-form-item label="主表">
              <el-select
                v-model="form.source.tableName"
                class="w-full"
                filterable
                remote
                clearable
                :remote-method="loadTables"
                :loading="tablesLoading"
                placeholder="选择当前 GORM 连接中的表"
                @change="handleTableChange"
              >
                <el-option
                  v-for="table in tableOptions"
                  :key="table.name"
                  :label="table.name"
                  :value="table.name"
                />
              </el-select>
            </el-form-item>
          </template>

          <template v-else>
            <el-form-item label="只读 SQL">
              <div class="w-full">
                <div class="mb-3 border-l-3 border-primary bg-primary/5 px-3 py-2 text-sm leading-6 text-base-text">
                  <div>动态条件中的参数有值才生成 WHERE；未填写时，整个条件块不会进入执行 SQL。条件块应放在 FROM/JOIN 后、GROUP BY/ORDER BY 前。</div>
                  <pre class="mt-1 whitespace-pre-wrap font-mono text-xs text-muted-foreground">/* @filter username */
username = :username
/* @end */</pre>
                </div>
                <VAceEditor
                  v-model:value="form.source.sql"
                  lang="sql"
                  theme="github_dark"
                  class="w-full h-96"
                  :options="aceOptions"
                  @init="handleAceInit"
                />
                <div class="mt-2 flex flex-wrap items-center gap-2">
                  <el-button type="primary" plain :loading="parsing" @click="parseSQL">
                    <svg-icon icon="lucide:braces" class="mr-1 h-4 w-4" />
                    解析参数
                  </el-button>
                  <el-button
                    type="primary"
                    :loading="inspectingSQL"
                    @click="inspectSQLAndGenerateFields"
                  >
                    <svg-icon icon="lucide:list-checks" class="mr-1 h-4 w-4" />
                    检测 SQL 并生成字段
                  </el-button>
                  <el-button plain @click="insertSQLDynamicFilterExample">
                    <svg-icon icon="lucide:square-code" class="mr-1 h-4 w-4" />
                    插入动态条件示例
                  </el-button>
                  <el-button plain @click="dynamicFilterExampleVisible = true">
                    <svg-icon icon="lucide:book-open" class="mr-1 h-4 w-4" />
                    查看详细示例
                  </el-button>
                </div>
              </div>
            </el-form-item>
          </template>

          <el-divider content-position="left">查询保护</el-divider>
          <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
            <el-form-item label="超时（秒）">
              <el-input-number v-model="form.source.timeout" :min="1" :max="120" class="w-full" />
            </el-form-item>
            <el-form-item label="最大返回行数">
              <el-input-number v-model="form.source.maxRows" :min="1" :max="10000" class="w-full" />
            </el-form-item>
            <el-form-item label="缓存">
              <div class="flex h-8 items-center gap-3">
                <el-switch v-model="form.source.cacheEnabled" />
                <el-input-number
                  v-if="form.source.cacheEnabled"
                  v-model="form.source.cacheTTL"
                  :min="1"
                  :max="86400"
                  class="w-32"
                />
                <span v-if="form.source.cacheEnabled" class="text-xs text-gray-500">秒</span>
              </div>
            </el-form-item>
          </div>
        </el-tab-pane>

        <el-tab-pane label="字段" name="fields" class="pt-4">
          <template v-if="form.type === 'table'">
            <div class="mb-4 flex flex-wrap items-start justify-between gap-3">
              <div>
                <div class="font-medium text-base-text">多表关联</div>
                <div class="mt-1 text-sm leading-6 text-muted-foreground">
                  关联表使用当前 GORM 连接，选中的表字段会统一进入下方字段列表。
                </div>
              </div>
              <el-button :disabled="!form.source.tableName || form.source.joins.length >= 8" @click="addJoin">
                <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
                添加关联表
              </el-button>
            </div>
            <el-table :data="form.source.joins" border class="mb-5 w-full" empty-text="当前仅查询主表">
              <el-table-column label="关联方式" width="120">
                <template #default="scope">
                  <el-select v-model="scope.row.type" class="w-full" @change="clearPreviewResult">
                    <el-option label="LEFT JOIN" value="left" />
                    <el-option label="INNER JOIN" value="inner" />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="关联表" min-width="210">
                <template #default="scope">
                  <el-select
                    v-model="scope.row.tableName"
                    class="w-full"
                    filterable
                    remote
                    :remote-method="loadTables"
                    :loading="tablesLoading"
                    placeholder="选择同连接下的数据表"
                    @change="handleJoinTableChange(scope.$index)"
                  >
                    <el-option
                      v-for="table in tableOptions"
                      :key="table.name"
                      :label="table.name"
                      :value="table.name"
                    />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="表别名" min-width="150">
                <template #default="scope">
                  <el-input
                    v-model="scope.row.alias"
                    placeholder="例如 api_groups"
                    @focus="rememberJoinAlias(scope.$index)"
                    @change="handleJoinAliasChange(scope.$index)"
                  />
                </template>
              </el-table-column>
              <el-table-column label="左侧来源" min-width="150">
                <template #default="scope">
                  <el-select
                    v-model="scope.row.leftSource"
                    class="w-full"
                    @change="handleJoinLeftSourceChange(scope.row)"
                  >
                    <el-option
                      v-for="source in joinLeftSourceOptions(scope.$index)"
                      :key="source.value"
                      :label="source.label"
                      :value="source.value"
                    />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="左侧字段" min-width="160">
                <template #default="scope">
                  <el-select v-model="scope.row.leftField" filterable class="w-full" @change="clearPreviewResult">
                    <el-option
                      v-for="column in sourceColumns(scope.row.leftSource)"
                      :key="column.name"
                      :label="column.name"
                      :value="column.name"
                    />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="关联表字段" min-width="160">
                <template #default="scope">
                  <el-select v-model="scope.row.rightField" filterable class="w-full" @change="clearPreviewResult">
                    <el-option
                      v-for="column in sourceColumns(scope.row.alias)"
                      :key="column.name"
                      :label="column.name"
                      :value="column.name"
                    />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="操作" width="100" align="center" fixed="right">
                <template #default="scope">
                  <el-tooltip content="刷新此关联表字段" placement="top">
                    <el-button
                      link
                      type="primary"
                      :disabled="!scope.row.tableName || !scope.row.alias"
                      @click="refreshJoinFields(scope.$index)"
                    >
                      <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
                    </el-button>
                  </el-tooltip>
                  <el-tooltip content="删除关联" placement="top">
                    <el-button link type="danger" @click="removeJoin(scope.$index)">
                      <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
                    </el-button>
                  </el-tooltip>
                </template>
              </el-table-column>
            </el-table>
          </template>

          <el-alert type="info" :closable="false" show-icon class="mb-4">
            <template #title>字段页定义“数据可以怎样查询”，不会在这里直接生成统计结果。</template>
            <div class="mt-1 leading-6">
              “来源”决定真实读取哪张表的哪一列；“结果字段”是查询、筛选和聚合时使用的稳定名称。维度用于分组（GROUP BY），指标用于计算。
            </div>
          </el-alert>
          <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div></div>
            <div class="flex gap-2 pt-4">
              <el-button @click="refreshTableColumns" :disabled="form.type !== 'table' || !form.source.tableName">
                <svg-icon icon="lucide:refresh-cw" class="mr-1 h-4 w-4" />
                重新读取全部表结构
              </el-button>
              <el-button v-if="form.type === 'sql'" @click="addField">
                <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
                添加字段
              </el-button>
            </div>
          </div>
          <el-table :data="form.fields" border class="w-full">
            <el-table-column v-if="form.type === 'table'" label="来源" min-width="170">
              <template #default="scope">
                <el-tag effect="plain">{{ sourceDisplayName(scope.row.sourceAlias) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column v-if="form.type === 'table'" label="物理字段" min-width="150">
              <template #default="scope">
                <span class="font-mono text-sm">{{ scope.row.sourceField }}</span>
              </template>
            </el-table-column>
            <el-table-column label="结果字段" min-width="160">
              <template #default="scope">
                <el-input v-model="scope.row.name" placeholder="查询结果中的唯一字段名" />
              </template>
            </el-table-column>
            <el-table-column label="显示名称" min-width="150">
              <template #default="scope">
                <el-input v-model="scope.row.label" placeholder="字段标签" />
              </template>
            </el-table-column>
            <el-table-column label="类型" width="130">
              <template #default="scope">
                <el-select v-model="scope.row.type" class="w-full" @change="handleFieldTypeChange(scope.row)">
                  <el-option v-for="type in fieldTypes" :key="type" :label="type" :value="type" />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="角色" width="120">
              <template #default="scope">
                <el-select v-model="scope.row.role" class="w-full" @change="handleFieldRoleChange(scope.row)">
                  <el-option label="维度" value="dimension" />
                  <el-option label="指标" value="measure" />
                  <el-option label="时间" value="time" />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="默认聚合" width="130">
              <template #default="scope">
                <el-select v-model="scope.row.defaultAggregation" class="w-full" :disabled="!scope.row.aggregatable">
                  <el-option label="无" value="" />
                  <el-option
                    v-for="option in aggregationOptionsForField(scope.row)"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value"
                  />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="可见" width="80" align="center">
              <template #default="scope"><el-switch v-model="scope.row.visible" /></template>
            </el-table-column>
            <el-table-column label="可筛选" width="90" align="center">
              <template #default="scope"><el-switch v-model="scope.row.filterable" /></template>
            </el-table-column>
            <el-table-column label="可排序" width="90" align="center">
              <template #default="scope"><el-switch v-model="scope.row.sortable" /></template>
            </el-table-column>
            <el-table-column label="可聚合" width="90" align="center">
              <template #default="scope">
                <el-switch v-model="scope.row.aggregatable" @change="handleAggregatableChange(scope.row)" />
              </template>
            </el-table-column>
            <el-table-column label="格式" min-width="140">
              <template #default="scope"><el-input v-model="scope.row.format" placeholder="格式表达式" /></template>
            </el-table-column>
            <el-table-column label="操作" width="80" align="center">
              <template #default="scope">
                <el-button link type="danger" @click="removeField(scope.$index)">
                  <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
                </el-button>
              </template>
            </el-table-column>
          </el-table>
          <el-empty v-if="!form.fields.length" description="暂无字段" />
        </el-tab-pane>

        <el-tab-pane label="参数" name="parameters" class="pt-4">
          <el-alert
            :title="form.type === 'table'
              ? 'Table 参数会转换成过滤条件：测试时输入的值将按绑定字段和过滤方式参与查询。'
              : '普通 SQL 参数始终绑定 :name；动态条件参数无值时会移除整个条件块和对应的 WHERE。'"
            type="info"
            :closable="false"
            show-icon
            class="mb-4"
          />
          <div class="my-3 flex items-center justify-between">
            <div />
            <el-button @click="addParameter">
              <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
              添加参数
            </el-button>
          </div>
          <el-table :data="form.parameters" border class="w-full">
            <el-table-column label="参数名" min-width="150">
              <template #default="scope"><el-input v-model="scope.row.name" placeholder="例如 start_date" /></template>
            </el-table-column>
            <el-table-column v-if="form.type === 'table'" label="绑定字段" min-width="210">
              <template #default="scope">
                <el-select
                  v-model="scope.row.field"
                  class="w-full"
                  filterable
                  placeholder="选择可过滤字段"
                  @change="handleParameterFieldChange(scope.row)"
                >
                  <el-option
                    v-for="field in filterableFields"
                    :key="field.name"
                    :label="`${field.label || field.name} (${field.name})`"
                    :value="field.name"
                  />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column v-if="form.type === 'table'" label="过滤方式" min-width="130">
              <template #default="scope">
                <el-select v-model="scope.row.operator" class="w-full">
                  <el-option
                    v-for="operator in parameterOperatorOptionsForType(scope.row.type)"
                    :key="operator.value"
                    :label="operator.label"
                    :value="operator.value"
                  />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="标签" min-width="140">
              <template #default="scope"><el-input v-model="scope.row.label" placeholder="显示标签" /></template>
            </el-table-column>
            <el-table-column label="类型" width="130">
              <template #default="scope">
                <el-select v-model="scope.row.type" class="w-full" @change="handleParameterTypeChange(scope.row)">
                  <el-option label="string" value="string" />
                  <el-option label="integer" value="integer" />
                  <el-option label="number" value="number" />
                  <el-option label="boolean" value="boolean" />
                  <el-option label="date" value="date" />
                  <el-option label="datetime" value="datetime" />
                  <el-option label="date_range" value="date_range" />
                  <el-option label="select" value="select" />
                  <el-option label="multi_select" value="multi_select" />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="必填" width="80" align="center">
              <template #default="scope"><el-switch v-model="scope.row.required" /></template>
            </el-table-column>
            <el-table-column label="默认值" min-width="150">
              <template #default="scope"><el-input v-model="scope.row.defaultValue" /></template>
            </el-table-column>
            <el-table-column label="选项 JSON" min-width="180">
              <template #default="scope"><el-input v-model="scope.row.optionsJSON" placeholder='["A","B"]' /></template>
            </el-table-column>
            <el-table-column label="说明" min-width="160">
              <template #default="scope"><el-input v-model="scope.row.description" /></template>
            </el-table-column>
            <el-table-column label="操作" width="80" align="center">
              <template #default="scope">
                <el-button link type="danger" @click="removeParameter(scope.$index)">
                  <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
                </el-button>
              </template>
            </el-table-column>
          </el-table>
          <el-empty
            v-if="!form.parameters.length"
            :description="form.type === 'table' ? '当前表数据集还没有查询参数' : '当前 SQL 没有命名参数'"
          />
        </el-tab-pane>

        <el-tab-pane label="权限" name="permissions" class="pt-4">
          <el-alert
            title="非系统身份测试前，需要先为当前角色开启“可执行查询”。进入测试页执行时会先保存这里的授权。"
            type="info"
            :closable="false"
            show-icon
            class="mb-4"
          />
          <el-table :data="form.grants" border class="w-full">
            <el-table-column label="角色 ID" prop="authorityID" width="120" />
            <el-table-column label="角色名称" min-width="180">
              <template #default="scope">{{ authorityName(scope.row.authorityID) }}</template>
            </el-table-column>
            <el-table-column label="可查看描述" width="140" align="center">
              <template #default="scope"><el-switch v-model="scope.row.canDescribe" /></template>
            </el-table-column>
            <el-table-column label="可执行查询" width="140" align="center">
              <template #default="scope"><el-switch v-model="scope.row.canExecute" /></template>
            </el-table-column>
            <el-table-column label="操作" width="90" align="center">
              <template #default="scope">
                <el-button link type="danger" @click="removeGrant(scope.$index)">
                  <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
                </el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="mt-4 flex flex-wrap items-center gap-2">
            <el-select v-model="selectedAuthorityID" placeholder="选择角色" class="w-72" filterable>
              <el-option
                v-for="authority in authorities"
                :key="authority.id"
                :label="`${authority.name} (#${authority.id})`"
                :value="authority.id"
              />
            </el-select>
            <el-button @click="addGrant">
              <svg-icon icon="lucide:user-plus" class="mr-1 h-4 w-4" />
              添加授权
            </el-button>
          </div>
        </el-tab-pane>

        <el-tab-pane label="测试" name="preview" class="pt-4">
          <div v-if="!form.ID" class="mb-4">
            <el-alert title="请先保存草稿，后端才会为本次测试绑定 Dataset ID。" type="warning" :closable="false" />
          </div>
          <div v-if="form.type === 'table'" class="mb-4">
            <el-form-item label="查询方式">
              <el-radio-group v-model="previewMode" @change="clearPreviewResult">
                <el-radio-button label="detail">明细查询</el-radio-button>
                <el-radio-button label="aggregate">聚合查询</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </div>

          <div v-if="form.type === 'table' && previewMode === 'aggregate'" class="mb-5 border-y border-border py-4">
            <div class="mb-4 flex flex-wrap items-start justify-between gap-3">
              <div>
                <div class="font-medium text-base-text">聚合查询配置</div>
                <div class="mt-1 text-sm leading-6 text-muted-foreground">
                  维度决定按什么分组，指标决定每组计算什么。只想统计总数时可以不选维度。
                </div>
              </div>
              <el-button :disabled="!aggregatableFields.length" @click="addPreviewMeasure">
                <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
                添加指标
              </el-button>
            </div>

            <el-form-item label="分组维度">
              <el-select
                v-model="previewDimensions"
                multiple
                filterable
                collapse-tags
                collapse-tags-tooltip
                class="w-full"
                placeholder="例如：api_group"
                @change="clearPreviewResult"
              >
                <el-option
                  v-for="field in dimensionFields"
                  :key="field.name"
                  :label="field.label || field.name"
                  :value="field.name"
                >
                  <span>{{ field.label || field.name }}</span>
                  <span class="ml-2 text-xs text-muted-foreground">{{ field.name }}</span>
                </el-option>
              </el-select>
            </el-form-item>

            <el-table :data="previewMeasures" border empty-text="请添加指标，例如：COUNT(id)" class="w-full">
              <el-table-column label="指标字段" min-width="180">
                <template #default="scope">
                  <el-select
                    v-model="scope.row.field"
                    filterable
                    class="w-full"
                    placeholder="选择可聚合字段"
                    @change="handlePreviewMeasureFieldChange(scope.row)"
                  >
                    <el-option
                      v-for="field in aggregatableFields"
                      :key="field.name"
                      :label="field.label || field.name"
                      :value="field.name"
                    >
                      <span>{{ field.label || field.name }}</span>
                      <span class="ml-2 text-xs text-muted-foreground">{{ field.name }}</span>
                    </el-option>
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="计算方式" min-width="150">
                <template #default="scope">
                  <el-select
                    v-model="scope.row.aggregation"
                    class="w-full"
                    placeholder="选择聚合函数"
                    @change="handlePreviewAggregationChange(scope.row)"
                  >
                    <el-option
                      v-for="option in aggregationOptionsForField(previewMeasureField(scope.row))"
                      :key="option.value"
                      :label="option.label"
                      :value="option.value"
                    />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="技术别名" min-width="180">
                <template #default="scope">
                  <el-input
                    v-model="scope.row.alias"
                    maxlength="128"
                    placeholder="例如：api_count"
                    @input="clearPreviewResult"
                  />
                </template>
              </el-table-column>
              <el-table-column label="显示名称" min-width="180">
                <template #default="scope">
                  <el-input
                    v-model="scope.row.label"
                    maxlength="128"
                    placeholder="例如：接口数量"
                    @input="clearPreviewResult"
                  />
                </template>
              </el-table-column>
              <el-table-column label="操作" width="80" align="center">
                <template #default="scope">
                  <el-button link type="danger" title="删除指标" @click="removePreviewMeasure(scope.$index)">
                    <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
                  </el-button>
                </template>
              </el-table-column>
            </el-table>

            <div class="mt-5">
              <div class="mb-2 flex flex-wrap items-center gap-2">
                <span class="font-medium text-base-text">近似 SQL</span>
                <el-tag effect="plain" type="info">帮助理解，不直接执行</el-tag>
              </div>
              <el-input
                :model-value="aggregateSQLPreview"
                type="textarea"
                :autosize="{ minRows: 5, maxRows: 12 }"
                readonly
                placeholder="选择维度并添加指标后，这里会显示近似 SQL"
                class="font-mono"
              />
              <div class="mt-2 text-sm leading-6 text-muted-foreground">
                实际查询由后端根据字段白名单安全构造；这里仅展示与当前配置大致等价的 SQL。
              </div>
            </div>
          </div>

          <div v-if="form.parameters.length" class="mb-4 grid grid-cols-1 gap-4 md:grid-cols-3">
            <el-form-item v-for="parameter in form.parameters" :key="parameter.name" :label="parameter.label || parameter.name">
              <el-switch v-if="parameter.type === 'boolean'" v-model="previewParameters[parameter.name]" />
              <el-input-number
                v-else-if="parameter.type === 'integer' || parameter.type === 'number'"
                v-model="previewParameters[parameter.name]"
                :precision="parameter.type === 'integer' ? 0 : undefined"
                class="w-full"
              />
              <el-date-picker
                v-else-if="parameter.type === 'date'"
                v-model="previewParameters[parameter.name]"
                type="date"
                value-format="YYYY-MM-DD"
                class="w-full"
              />
              <el-date-picker
                v-else-if="parameter.type === 'datetime'"
                v-model="previewParameters[parameter.name]"
                type="datetime"
                value-format="YYYY-MM-DD HH:mm:ss"
                class="w-full"
              />
              <el-date-picker
                v-else-if="parameter.type === 'date_range'"
                v-model="previewParameters[parameter.name]"
                type="daterange"
                value-format="YYYY-MM-DD"
                class="w-full"
              />
              <el-select
                v-else-if="parameter.type === 'select' || parameter.type === 'multi_select'"
                v-model="previewParameters[parameter.name]"
                :multiple="parameter.type === 'multi_select'"
                filterable
                allow-create
                class="w-full"
              >
                <el-option
                  v-for="option in parameterOptions(parameter)"
                  :key="option.value"
                  :label="option.label"
                  :value="option.value"
                />
              </el-select>
              <el-input v-else v-model="previewParameters[parameter.name]" :placeholder="parameter.defaultValue || parameter.name" />
            </el-form-item>
          </div>
          <div class="mb-4 flex flex-wrap items-center gap-2">
            <el-button type="primary" :loading="previewLoading" @click="runPreview">
              <svg-icon icon="lucide:play" class="mr-1 h-4 w-4" />
              执行测试
            </el-button>
            <span v-if="previewResult" class="text-sm text-gray-500">
              {{ previewResult.duration }}ms · {{ previewResult.rows.length }} 行
              <span v-if="previewResult.truncated" class="text-warning">· 已截断</span>
            </span>
          </div>
          <el-table v-if="previewResult" :data="previewResult.rows" border max-height="420" class="w-full">
            <el-table-column v-for="column in previewResult.columns" :key="column.name" :prop="column.name" :label="column.label || column.name" min-width="140" show-overflow-tooltip />
          </el-table>
          <el-empty v-else description="暂无测试结果" />
        </el-tab-pane>
      </el-tabs>
    </el-form>

    <el-dialog
      v-model="dynamicFilterDialogVisible"
      title="插入动态条件"
      width="min(440px, calc(100vw - 32px))"
      destroy-on-close
      append-to-body
    >
      <el-form label-position="top" @submit.prevent>
        <el-form-item label="字段 Key">
          <el-input
            v-model="dynamicFilterFieldKey"
            clearable
            maxlength="64"
            placeholder="例如：api_group"
            @keyup.enter="confirmSQLDynamicFilterInsertion"
          />
        </el-form-item>
      </el-form>
      <div class="text-sm leading-6 text-muted-foreground">
        字段 Key 会同时作为参数名，只能包含字母、数字和下划线，并且不能以数字开头。
      </div>
      <pre class="mt-3 overflow-x-auto whitespace-pre rounded border border-base bg-page p-3 font-mono text-xs leading-5 text-base-text">{{ dynamicFilterBlockPreview }}</pre>
      <template #footer>
        <el-button @click="dynamicFilterDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmSQLDynamicFilterInsertion">插入</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="dynamicFilterExampleVisible"
      title="动态条件完整示例"
      width="min(760px, calc(100vw - 32px))"
      top="5vh"
      append-to-body
    >
      <div class="max-h-[70vh] overflow-y-auto pr-1">
        <div class="text-base font-medium text-base-text">API 分组接口统计</div>
        <div class="mt-1 text-sm leading-6 text-muted-foreground">
          统计 sys_apis 每个分组的接口数量，并按分组名称和请求方法动态筛选。
        </div>

        <el-descriptions :column="2" border class="mt-4">
          <el-descriptions-item label="名称">API 分组接口统计</el-descriptions-item>
          <el-descriptions-item label="Code">system_api_group_count</el-descriptions-item>
          <el-descriptions-item label="类型">SQL</el-descriptions-item>
          <el-descriptions-item label="数据源">system</el-descriptions-item>
        </el-descriptions>

        <el-divider content-position="left">完整 SQL</el-divider>
        <pre class="overflow-x-auto whitespace-pre rounded border border-base bg-page p-3 font-mono text-xs leading-5 text-base-text">{{ dynamicFilterFullExampleSQL }}</pre>

        <el-divider content-position="left">参数配置</el-divider>
        <el-table :data="dynamicFilterExampleParameters" border class="w-full">
          <el-table-column prop="name" label="参数名" min-width="130" />
          <el-table-column prop="type" label="类型" width="100" />
          <el-table-column prop="required" label="必填" width="80" />
          <el-table-column prop="description" label="说明" min-width="180" />
        </el-table>

        <el-divider content-position="left">执行效果</el-divider>
        <div class="mb-2 font-medium text-base-text">空参数时不会生成 WHERE</div>
        <pre class="overflow-x-auto whitespace-pre rounded border border-base bg-page p-3 font-mono text-xs leading-5 text-base-text">{{ dynamicFilterEmptyExampleSQL }}</pre>

        <div class="mb-2 mt-5 font-medium text-base-text">填写 group_name 和 method 后</div>
        <pre class="overflow-x-auto whitespace-pre rounded border border-base bg-page p-3 font-mono text-xs leading-5 text-base-text">{{ dynamicFilterActiveExampleSQL }}</pre>
      </div>
      <template #footer>
        <el-button type="primary" @click="dynamicFilterExampleVisible = false">知道了</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
  import { computed, onMounted, reactive, ref } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { ElMessage } from 'element-plus'
  import { VAceEditor } from 'vue3-ace-editor'
  import 'ace-builds/src-noconflict/mode-sql'
  import 'ace-builds/src-noconflict/theme-github_dark'
  import { getAuthorityList } from '@/api/authority'
  import {
    createDataset,
    findDataset,
    getDatasetColumns,
    getDatasetConnections,
    getDatasetTables,
    parseDatasetSQL,
    publishDataset,
    testDataset,
    updateDataset
  } from '@/plugin/dataset/api/dataset'
  import {
    aggregationOptionsForField,
    appendSQLDynamicFilterTemplate,
    buildAggregateSQLPreview,
    buildDatasetPreviewQuery,
    createEmptyDataset,
    datasetEditorSteps,
    defaultParameterOperator,
    fieldFromColumn,
    hydrateDataset,
    mergeSQLParameterDefinitions,
    normalizeSQLDynamicFilterKey,
    parameterOperatorOptionsForType,
    replaceSQLFieldsFromColumns,
    replaceFieldsForSource,
    replaceFieldsForSources
  } from '@/plugin/dataset/utils/dataset'
  import {
    formatDatasetPreviewSuccess,
    resolveDatasetValidationFailure
  } from '@/plugin/dataset/utils/preview-feedback'
  import {
    buildMeasureAlias,
    createQueryMeasure,
    defaultMeasureLabel,
    isValidMeasureAlias
  } from '@/plugin/dataset/utils/measure'

  defineOptions({ name: 'DatasetEditor' })

  const route = useRoute()
  const router = useRouter()
  const form = reactive(createEmptyDataset())
  const elFormRef = ref()
  const activeTab = ref('basic')
  const activeStep = computed(() => datasetEditorSteps.indexOf(activeTab.value))
  const saving = ref(false)
  const publishing = ref(false)
  const parsing = ref(false)
  const inspectingSQL = ref(false)
  const dynamicFilterDialogVisible = ref(false)
  const dynamicFilterExampleVisible = ref(false)
  const dynamicFilterFieldKey = ref('')
  const previewLoading = ref(false)
  const connections = ref([])
  const tableOptions = ref([])
  const tablesLoading = ref(false)
  const sourceColumnsByAlias = reactive({})
  const joinAliasSnapshots = new Map()
  const authorities = ref([])
  const selectedAuthorityID = ref()
  const previewParameters = reactive({})
  const previewResult = ref(null)
  const previewMode = ref('detail')
  const previewDimensions = ref([])
  const previewMeasures = ref([])
  const fieldTypes = ['string', 'integer', 'number', 'boolean', 'date', 'datetime', 'json']
  const dimensionFields = computed(() => form.fields.filter((field) => field.role === 'dimension' || field.role === 'time'))
  const aggregatableFields = computed(() => form.fields.filter((field) => field.aggregatable))
  const filterableFields = computed(() => form.fields.filter((field) => field.filterable))
  const aggregateSQLPreview = computed(() => buildAggregateSQLPreview({
    tableName: form.source.tableName,
    joins: form.source.joins,
    fields: form.fields,
    dimensions: previewDimensions.value,
    measures: previewMeasures.value
  }))
  const aceOptions = {
    showPrintMargin: false,
    tabSize: 2,
    useSoftTabs: true,
    fontSize: 14,
    wrap: true
  }
  const dynamicFilterFullExampleSQL = `SELECT
  api_group AS group_name,
  COUNT(*) AS api_count,
  COUNT(DISTINCT method) AS method_count
FROM sys_apis
/* @filter group_name */
api_group LIKE CONCAT('%', :group_name, '%')
/* @end */
/* @filter method */
method = :method
/* @end */
GROUP BY api_group
ORDER BY api_count DESC, api_group ASC`
  const dynamicFilterEmptyExampleSQL = `SELECT
  api_group AS group_name,
  COUNT(*) AS api_count,
  COUNT(DISTINCT method) AS method_count
FROM sys_apis
GROUP BY api_group
ORDER BY api_count DESC, api_group ASC`
  const dynamicFilterActiveExampleSQL = `SELECT
  api_group AS group_name,
  COUNT(*) AS api_count,
  COUNT(DISTINCT method) AS method_count
FROM sys_apis
WHERE (api_group LIKE CONCAT('%', :group_name, '%'))
  AND (method = :method)
GROUP BY api_group
ORDER BY api_count DESC, api_group ASC`
  const dynamicFilterExampleParameters = [
    { name: 'group_name', type: 'string', required: '否', description: '模糊匹配 API 分组名称' },
    { name: 'method', type: 'select', required: '否', description: 'GET、POST、PUT、DELETE 等请求方法' }
  ]
  const dynamicFilterBlockPreview = computed(() => {
    const fieldKey = normalizeSQLDynamicFilterKey(dynamicFilterFieldKey.value) || 'field_key'
    return [
      `/* @filter ${fieldKey} */`,
      `${fieldKey} = :${fieldKey}`,
      '/* @end */'
    ].join('\n')
  })
  const rules = {
    name: [{ required: true, message: '请输入数据集名称', trigger: 'blur' }],
    code: [
      { required: true, message: '请输入 Dataset Code', trigger: 'blur' },
      { pattern: /^[a-z][a-z0-9_]{1,63}$/, message: 'Code 需为 2-64 位小写字母、数字或下划线', trigger: 'blur' }
    ]
  }

  const authorityName = (id) => authorities.value.find((authority) => authority.id === id)?.name || `角色 #${id}`

  const sourceDisplayName = (sourceAlias) => {
    if (!sourceAlias || sourceAlias === 'base') return `主表 · ${form.source.tableName || '未选择'}`
    const join = form.source.joins.find((item) => item.alias === sourceAlias)
    return join ? `${join.alias} · ${join.tableName}` : sourceAlias
  }

  const sourceColumns = (sourceAlias) => sourceColumnsByAlias[sourceAlias || 'base'] || []

  const joinLeftSourceOptions = (index) => [
    { label: `主表 · ${form.source.tableName}`, value: 'base' },
    ...form.source.joins.slice(0, index).map((join) => ({
      label: `${join.alias || '未命名'} · ${join.tableName || '未选择表'}`,
      value: join.alias
    })).filter((source) => source.value)
  ]

  const clearPreviewResult = () => {
    previewResult.value = null
  }

  const resetAggregatePreview = () => {
    previewDimensions.value = []
    previewMeasures.value = []
    clearPreviewResult()
  }

  const previewMeasureField = (measure) => form.fields.find((field) => field.name === measure.field) || {}

  const defaultAggregationForField = (field) => {
    const options = aggregationOptionsForField(field)
    if (options.some((option) => option.value === field.defaultAggregation)) {
      return field.defaultAggregation
    }
    return options[0]?.value || ''
  }

  const syncPreviewMeasureAlias = (measure) => {
    measure.alias = buildMeasureAlias(measure.field, measure.aggregation)
  }

  const addPreviewMeasure = () => {
    const field = aggregatableFields.value[0]
    if (!field) {
      ElMessage.warning('请先在字段页开启至少一个字段的“可聚合”')
      return
    }
    const measure = createQueryMeasure(field, defaultAggregationForField(field))
    previewMeasures.value.push(measure)
    clearPreviewResult()
  }

  const removePreviewMeasure = (index) => {
    previewMeasures.value.splice(index, 1)
    clearPreviewResult()
  }

  const handlePreviewMeasureFieldChange = (measure) => {
    const field = previewMeasureField(measure)
    measure.aggregation = defaultAggregationForField(field)
    syncPreviewMeasureAlias(measure)
    measure.label = defaultMeasureLabel(field)
    clearPreviewResult()
  }

  const handlePreviewAggregationChange = (measure) => {
    syncPreviewMeasureAlias(measure)
    clearPreviewResult()
  }

  const handleAggregatableChange = (field) => {
    if (!field.aggregatable) {
      field.defaultAggregation = ''
      previewMeasures.value = previewMeasures.value.filter((measure) => measure.field !== field.name)
    } else if (!field.defaultAggregation) {
      field.defaultAggregation = defaultAggregationForField(field)
    }
    clearPreviewResult()
  }

  const handleFieldTypeChange = (field) => {
    if (!field.aggregatable) return
    field.defaultAggregation = defaultAggregationForField(field)
    for (const measure of previewMeasures.value.filter((item) => item.field === field.name)) {
      measure.aggregation = defaultAggregationForField(field)
      syncPreviewMeasureAlias(measure)
    }
    clearPreviewResult()
  }

  const handleFieldRoleChange = (field) => {
    if (field.role !== 'dimension' && field.role !== 'time') {
      previewDimensions.value = previewDimensions.value.filter((name) => name !== field.name)
    }
    clearPreviewResult()
  }

  const parameterInitialValue = (parameter) => {
    if (parameter.type === 'boolean') return parameter.defaultValue === 'true'
    if (parameter.type === 'integer' || parameter.type === 'number') {
      return parameter.defaultValue === '' ? undefined : Number(parameter.defaultValue)
    }
    if (parameter.type === 'multi_select' || parameter.type === 'date_range') {
      if (!parameter.defaultValue) return []
      try {
        const value = JSON.parse(parameter.defaultValue)
        return Array.isArray(value) ? value : []
      } catch {
        return []
      }
    }
    return parameter.defaultValue || ''
  }

  const parameterOptions = (parameter) => {
    if (!parameter.optionsJSON) return []
    try {
      const options = JSON.parse(parameter.optionsJSON)
      if (!Array.isArray(options)) return []
      return options.map((option) => {
        if (option && typeof option === 'object') {
          return { label: option.label ?? String(option.value), value: option.value }
        }
        return { label: String(option), value: option }
      })
    } catch {
      return []
    }
  }

  const syncPreviewParameters = () => {
    const names = new Set(form.parameters.map((parameter) => parameter.name))
    for (const name of Object.keys(previewParameters)) {
      if (!names.has(name)) delete previewParameters[name]
    }
    for (const parameter of form.parameters) {
      if (!(parameter.name in previewParameters)) {
        previewParameters[parameter.name] = parameterInitialValue(parameter)
      }
    }
  }

  const flattenAuthorities = (nodes, result = []) => {
    for (const node of nodes || []) {
      const id = Number(node.authorityId || node.ID || node.id)
      if (id) result.push({ id, name: node.authorityName || node.name || `角色 #${id}` })
      flattenAuthorities(node.children, result)
    }
    return result
  }

  const loadAuthorities = async () => {
    const res = await getAuthorityList()
    if (res.code === 0) authorities.value = flattenAuthorities(res.data)
  }

  const loadConnections = async () => {
    const res = await getDatasetConnections()
    if (res.code === 0) connections.value = res.data || ['system']
    if (!connections.value.includes(form.source.connectionAlias)) connections.value.unshift(form.source.connectionAlias)
  }

  const loadTables = async (keyword = '') => {
    tablesLoading.value = true
    try {
      const res = await getDatasetTables({
        connectionAlias: form.source.connectionAlias,
        keyword,
        page: 1,
        pageSize: 100
      })
      if (res.code === 0) tableOptions.value = res.data.list || []
    } finally {
      tablesLoading.value = false
    }
  }

  const fetchTableColumns = async (tableName) => {
    if (!tableName) return []
    const res = await getDatasetColumns({
      connectionAlias: form.source.connectionAlias,
      tableName
    })
    return res.code === 0 ? res.data || [] : []
  }

  const readTableColumns = async () => {
    if (form.type !== 'table' || !form.source.tableName) return
    const columns = await fetchTableColumns(form.source.tableName)
    sourceColumnsByAlias.base = columns
    form.fields = replaceFieldsForSource(form.fields, 'base', columns)
  }

  const loadJoinColumns = async (join) => {
    if (!join?.tableName || !join.alias) return []
    const columns = await fetchTableColumns(join.tableName)
    sourceColumnsByAlias[join.alias] = columns
    return columns
  }

  const loadConfiguredSourceColumns = async () => {
    if (form.type !== 'table' || !form.source.tableName) return
    const baseColumns = await fetchTableColumns(form.source.tableName)
    sourceColumnsByAlias.base = baseColumns
    const joinSources = await Promise.all(
      form.source.joins
        .filter((join) => join.tableName && join.alias)
        .map(async (join) => ({
          sourceAlias: join.alias,
          columns: await loadJoinColumns(join)
        }))
    )
    form.fields = replaceFieldsForSources(form.fields, [
      { sourceAlias: 'base', columns: baseColumns },
      ...joinSources
    ])
  }

  const handleTableChange = async () => {
    resetAggregatePreview()
    form.source.joins = []
    for (const alias of Object.keys(sourceColumnsByAlias)) delete sourceColumnsByAlias[alias]
    form.fields = []
    await readTableColumns()
  }

  const handleConnectionChange = () => {
    if (form.type !== 'table') return
    form.source.tableName = ''
    form.source.joins = []
    form.fields = []
    tableOptions.value = []
    for (const alias of Object.keys(sourceColumnsByAlias)) delete sourceColumnsByAlias[alias]
    resetAggregatePreview()
    loadTables()
  }

  const refreshTableColumns = async () => {
    resetAggregatePreview()
    await loadConfiguredSourceColumns()
    ElMessage.success('主表和全部关联表结构已刷新')
  }

  const handleTypeChange = () => {
    form.fields = []
    form.parameters = []
    form.source.joins = []
    for (const alias of Object.keys(sourceColumnsByAlias)) delete sourceColumnsByAlias[alias]
    previewMode.value = 'detail'
    resetAggregatePreview()
    if (form.type === 'table') loadTables()
  }

  const mergeParameters = (names, optionalNames = []) => {
    form.parameters = mergeSQLParameterDefinitions(names, optionalNames, form.parameters)
  }

  const parseSQL = async (showMessage = true) => {
    if (!form.source.sql.trim()) {
      ElMessage.warning('请先输入 SQL')
      return false
    }
    parsing.value = true
    try {
      const res = await parseDatasetSQL({ sql: form.source.sql })
      if (res.code === 0) {
        mergeParameters(res.data.parameters || [], res.data.optionalParameters || [])
        syncPreviewParameters()
        if (showMessage) ElMessage.success('SQL 参数解析完成')
        return true
      }
      return false
    } finally {
      parsing.value = false
    }
  }

  const inspectSQLAndGenerateFields = async () => {
    if (!form.source.sql.trim()) {
      ElMessage.warning('请先输入 SQL')
      return
    }
    inspectingSQL.value = true
    try {
      const res = await parseDatasetSQL({
        sql: form.source.sql,
        connectionAlias: form.source.connectionAlias,
        inspect: true
      })
      if (res.code !== 0) return
      mergeParameters(res.data.parameters || [], res.data.optionalParameters || [])
      form.fields = replaceSQLFieldsFromColumns(form.fields, res.data.columns || [])
      syncPreviewParameters()
      clearPreviewResult()
      ElMessage.success(`SQL 有效，已生成 ${form.fields.length} 个返回字段`)
    } finally {
      inspectingSQL.value = false
    }
  }

  const insertSQLDynamicFilterExample = () => {
    if (!form.source.sql.trim()) {
      ElMessage.warning('请先输入主体 SQL')
      return
    }
    dynamicFilterFieldKey.value = ''
    dynamicFilterDialogVisible.value = true
  }

  const confirmSQLDynamicFilterInsertion = () => {
    const fieldKey = normalizeSQLDynamicFilterKey(dynamicFilterFieldKey.value)
    if (!fieldKey) {
      ElMessage.warning('字段 Key 只能以字母或下划线开头，并且只包含字母、数字和下划线')
      return
    }
    form.source.sql = appendSQLDynamicFilterTemplate(form.source.sql, fieldKey, fieldKey)
    dynamicFilterDialogVisible.value = false
    clearPreviewResult()
  }

  const handleAceInit = (editor) => {
    editor.commands.addCommand({
      name: 'runDatasetPreview',
      bindKey: { win: 'Ctrl-Enter', mac: 'Command-Enter' },
      exec: () => runSQLPreview()
    })
  }

  const addField = () => {
    form.fields.push({
      ...fieldFromColumn({ name: `field_${form.fields.length + 1}`, databaseType: 'varchar' }, form.fields.length),
      label: '',
      sourceAlias: '',
      sourceField: ''
    })
  }

  const nextJoinAlias = (tableName = 'related') => {
    const base = tableName.split('.').pop().replace(/[^a-zA-Z0-9_]/g, '_').toLowerCase() || 'related'
    const used = new Set(['base', ...form.source.joins.map((join) => join.alias).filter(Boolean)])
    if (!used.has(base)) return base
    let suffix = 2
    while (used.has(`${base}_${suffix}`)) suffix += 1
    return `${base}_${suffix}`
  }

  const addJoin = () => {
    if (form.source.joins.length >= 8) {
      ElMessage.warning('单个数据集版本最多配置 8 个关联表')
      return
    }
    form.source.joins.push({
      type: 'left',
      tableName: '',
      alias: `join_${form.source.joins.length + 1}`,
      leftSource: 'base',
      leftField: '',
      rightField: ''
    })
    clearPreviewResult()
  }

  const renameJoinSource = (oldAlias, newAlias) => {
    if (!oldAlias || oldAlias === newAlias) return
    if (sourceColumnsByAlias[oldAlias]) {
      sourceColumnsByAlias[newAlias] = sourceColumnsByAlias[oldAlias]
      delete sourceColumnsByAlias[oldAlias]
    }
    form.fields.forEach((field) => {
      if (field.sourceAlias === oldAlias) field.sourceAlias = newAlias
    })
    form.source.joins.forEach((join) => {
      if (join.leftSource === oldAlias) join.leftSource = newAlias
    })
  }

  const rememberJoinAlias = (index) => {
    joinAliasSnapshots.set(index, form.source.joins[index]?.alias || '')
  }

  const handleJoinAliasChange = (index) => {
    const join = form.source.joins[index]
    if (!join) return
    const oldAlias = joinAliasSnapshots.get(index) || ''
    const aliasUsed = form.source.joins.some((item, itemIndex) => itemIndex !== index && item.alias === join.alias)
    if (!/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(join.alias) || join.alias === 'base' || aliasUsed) {
      ElMessage.warning('表别名必须唯一，且只能包含字母、数字和下划线，不能使用 base')
      join.alias = oldAlias
      return
    }
    renameJoinSource(oldAlias, join.alias)
    joinAliasSnapshots.set(index, join.alias)
    clearPreviewResult()
  }

  const handleJoinTableChange = async (index) => {
    const join = form.source.joins[index]
    if (!join) return
    const oldAlias = join.alias
    form.fields = form.fields.filter((field) => field.sourceAlias !== oldAlias)
    delete sourceColumnsByAlias[oldAlias]
    if (!join.tableName) {
      join.leftField = ''
      join.rightField = ''
      clearPreviewResult()
      return
    }
    if (!join.alias || /^join_\d+$/.test(join.alias)) {
      join.alias = nextJoinAlias(join.tableName)
      renameJoinSource(oldAlias, join.alias)
    }
    join.rightField = ''
    const columns = await loadJoinColumns(join)
    form.fields = replaceFieldsForSource(form.fields, join.alias, columns)
    clearPreviewResult()
  }

  const handleJoinLeftSourceChange = (join) => {
    join.leftField = ''
    clearPreviewResult()
  }

  const refreshJoinFields = async (index) => {
    const join = form.source.joins[index]
    if (!join?.tableName || !join.alias) return
    const columns = await loadJoinColumns(join)
    form.fields = replaceFieldsForSource(form.fields, join.alias, columns)
    clearPreviewResult()
    ElMessage.success(`已刷新 ${join.alias} 的 ${columns.length} 个字段`)
  }

  const removeJoin = (index) => {
    const join = form.source.joins[index]
    if (!join) return
    if (form.source.joins.some((item, itemIndex) => itemIndex > index && item.leftSource === join.alias)) {
      ElMessage.warning('后续关联仍在使用此表，请先调整后续关联的左侧来源')
      return
    }
    form.source.joins.splice(index, 1)
    form.fields = form.fields.filter((field) => field.sourceAlias !== join.alias)
    delete sourceColumnsByAlias[join.alias]
    clearPreviewResult()
  }

  const removeField = (index) => {
    const [field] = form.fields.splice(index, 1)
    if (!field) return
    previewDimensions.value = previewDimensions.value.filter((name) => name !== field.name)
    previewMeasures.value = previewMeasures.value.filter((measure) => measure.field !== field.name)
    clearPreviewResult()
  }

  const addParameter = () => {
    const field = filterableFields.value.find((candidate) => (
      !form.parameters.some((parameter) => parameter.field === candidate.name)
    ))
    const type = fieldTypes.includes(field?.type) && field.type !== 'json' ? field.type : 'string'
    form.parameters.push({
      name: form.type === 'table' && field ? field.name : `parameter_${form.parameters.length + 1}`,
      field: form.type === 'table' ? field?.name || '' : '',
      operator: form.type === 'table' ? defaultParameterOperator(type) : '',
      label: form.type === 'table' && field ? field.label || field.name : '',
      type,
      required: false,
      defaultValue: '',
      optionsJSON: '',
      description: '',
      sort: form.parameters.length
    })
  }

  const handleParameterFieldChange = (parameter) => {
    const field = form.fields.find((candidate) => candidate.name === parameter.field)
    if (!field) return
    if (!parameter.name || /^parameter_\d+$/.test(parameter.name)) parameter.name = field.name
    if (!parameter.label) parameter.label = field.label || field.name
    if (fieldTypes.includes(field.type) && field.type !== 'json') parameter.type = field.type
    parameter.operator = defaultParameterOperator(parameter.type)
    syncPreviewParameters()
    clearPreviewResult()
  }

  const handleParameterTypeChange = (parameter) => {
    if (form.type === 'table') parameter.operator = defaultParameterOperator(parameter.type)
    previewParameters[parameter.name] = parameterInitialValue(parameter)
    clearPreviewResult()
  }

  const removeParameter = (index) => form.parameters.splice(index, 1)

  const addGrant = () => {
    const authorityID = Number(selectedAuthorityID.value)
    if (!authorityID || form.grants.some((grant) => grant.authorityID === authorityID)) {
      ElMessage.warning('请选择未授权的角色')
      return
    }
    form.grants.push({ authorityID, canDescribe: true, canExecute: true })
    selectedAuthorityID.value = undefined
  }

  const removeGrant = (index) => form.grants.splice(index, 1)

  const buildPayload = () => ({
    ID: form.ID,
    name: form.name,
    code: form.code,
    description: form.description,
    type: form.type,
    status: form.status,
    source: {
      ...form.source,
      tableName: form.source.tableName || '',
      joins: form.source.joins.map((join) => ({
        type: join.type,
        tableName: join.tableName,
        alias: join.alias,
        leftSource: join.leftSource,
        leftField: join.leftField,
        rightField: join.rightField
      }))
    },
    fields: form.fields.map((field, index) => ({ ...field, sort: index })),
    parameters: form.parameters.map((parameter, index) => ({ ...parameter, sort: index })),
    grants: form.grants.map((grant) => ({ ...grant }))
  })

  const loadDetail = async (id) => {
    const res = await findDataset({ id })
    if (res.code === 0) {
      Object.assign(form, hydrateDataset(res.data))
      if (form.type === 'table') {
        await loadTables()
        await loadConfiguredSourceColumns()
      }
      syncPreviewParameters()
    }
  }

  const validateSourceBeforeSave = () => {
    if (form.type === 'table' && !form.source.tableName) {
      activeTab.value = 'source'
      ElMessage.warning('请先在“数据配置”选择主表')
      return false
    }
    return true
  }

  const validateDatasetForm = async () => {
    if (!elFormRef.value) {
      ElMessage.warning('数据集表单尚未准备完成')
      return false
    }
    try {
      await elFormRef.value.validate()
      return true
    } catch (invalidFields) {
      const feedback = resolveDatasetValidationFailure(invalidFields)
      if (feedback.tab) activeTab.value = feedback.tab
      ElMessage.warning(feedback.message)
      return false
    }
  }

  const saveDataset = async (showMessage = true) => {
    if (!(await validateDatasetForm())) return false
    if (!validateSourceBeforeSave()) return false
    saving.value = true
    try {
      const res = form.ID ? await updateDataset(buildPayload()) : await createDataset(buildPayload())
      if (res.code !== 0) return false
      if (!form.ID && res.data?.ID) form.ID = res.data.ID
      if (showMessage) ElMessage.success('草稿已保存')
      return true
    } finally {
      saving.value = false
    }
  }

  const publishCurrent = async () => {
    if (!(await saveDataset(false))) return
    publishing.value = true
    try {
      const res = await publishDataset({ ID: form.ID })
      if (res.code === 0) {
        ElMessage.success('数据集已发布')
        await loadDetail(form.ID)
      }
    } finally {
      publishing.value = false
    }
  }

  const validateAggregatePreview = () => {
    const availableDimensions = new Set(dimensionFields.value.map((field) => field.name))
    if (previewDimensions.value.some((name) => !availableDimensions.has(name))) {
      ElMessage.warning('分组维度已经失效，请重新选择')
      return false
    }
    if (!previewMeasures.value.length) {
      ElMessage.warning('聚合查询至少需要一个指标')
      return false
    }
    const aliases = new Set()
    for (const measure of previewMeasures.value) {
      const field = previewMeasureField(measure)
      const aggregationAllowed = aggregationOptionsForField(field)
        .some((option) => option.value === measure.aggregation)
      if (!field.name || !field.aggregatable || !aggregationAllowed || !measure.alias) {
        ElMessage.warning('请完整配置每个指标的字段、计算方式和技术别名')
        return false
      }
      if (!isValidMeasureAlias(measure.alias)) {
        ElMessage.warning('技术别名只能以字母或下划线开头，并且只包含字母、数字和下划线')
        return false
      }
      if (aliases.has(measure.alias)) {
        ElMessage.warning(`技术别名 ${measure.alias} 不能重复`)
        return false
      }
      aliases.add(measure.alias)
    }
    return true
  }

  const runPreview = async () => {
    previewLoading.value = true
    try {
      syncPreviewParameters()
      if (form.type === 'table' && previewMode.value === 'aggregate' && !validateAggregatePreview()) return
      if (!(await saveDataset(false))) return
      const res = await testDataset({
        datasetID: form.ID,
        query: buildDatasetPreviewQuery({
          datasetCode: form.code,
          type: form.type,
          mode: previewMode.value,
          parameters: { ...previewParameters },
          dimensions: previewDimensions.value,
          measures: previewMeasures.value
        })
      })
      if (res.code === 0) {
        previewResult.value = res.data
        if (!form.fields.length && res.data.columns?.length) {
          form.fields = res.data.columns.map((column, index) => ({
            ...fieldFromColumn({ name: column.name, databaseType: column.type }, index),
            label: column.label || column.name,
            type: column.type || 'string',
            role: column.role || 'dimension'
          }))
        }
        ElMessage.success(formatDatasetPreviewSuccess(res.data))
      }
    } finally {
      previewLoading.value = false
    }
  }

  const runSQLPreview = async () => {
    if (!(await parseSQL(false))) return
    activeTab.value = 'preview'
    await runPreview()
  }

  const handleTabChange = (name) => {
    if (name === 'source' && form.type === 'table') loadTables()
    if (name === 'permissions') loadAuthorities()
  }

  const back = () => router.push({ name: 'dataset' })

  onMounted(async () => {
    await Promise.all([loadConnections(), loadAuthorities()])
    if (route.query.id) await loadDetail(Number(route.query.id))
  })
</script>
