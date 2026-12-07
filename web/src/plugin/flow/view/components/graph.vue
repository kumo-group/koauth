<template>
  <div class="h-full flex flex-col">
    <div class="flex flex-wrap justify-between gap-2 mb-2">
      <div class="kma-flow-tool-bar">
        <span @click="copy">复制(ctrl+c)</span>
        <span @click="cut">剪切(ctrl+x)</span>
        <span @click="paste">粘贴(ctrl+v)</span>
        <span @click="undo">撤销(ctrl+z)</span>
        <span @click="redo">重做(ctrl+shift+z)</span>
        <span @click="del">删除(delete)</span>
        <span @click="selectAll">全选(ctrl+a)</span>
        <span @click="exportSVG">导出SVG</span>
        <span @click="exportPNG">导出PNG</span>
        <span @click="exportJPG">导出JPG</span>
      </div>
      <div class="flex shrink-0">
        <el-button type="primary" :loading="savingGraph" @click="save">
          <svg-icon icon="lucide:save" class="mr-1" />
          保存
        </el-button>
      </div>
    </div>
    <div class="h-full flex gap-2">
      <div ref="stencilRef" class="w-60 shrink-0 h-full relative bg-white border border-solid border-gray-200 py-2" />
      <div ref="graphContainerRef" class="flex-1 h-full bg-white border border-solid border-gray-200" />
      <el-drawer
          :title="drawerType === 'edge' ? '连线属性' : '节点属性'"
          v-model="drawerVisible"
          direction="rtl"
          size="40%"
          :close-on-press-escape="false"
          :show-close="false"
      >
        <el-form v-if="drawerType === 'node'" label-position="top">
          <el-form-item label="节点ID">
            {{nodeData.nodeId}}
          </el-form-item>
          <el-form-item label="节点类型">
            {{nodeData.shape}}
          </el-form-item>
          <el-form-item label="节点名称">
            <el-input v-model="nodeData.title" />
          </el-form-item>
          <el-form-item label="节点描述">
            <el-input v-model="nodeData.description" />
          </el-form-item>
          <template v-if="nodeData.shape === 'start-node'">
            <el-alert
              class="mb-3"
              type="info"
              :closable="false"
              title="发起表单与变量"
              description="申请信息来自开始节点唯一后继人工节点的表单，发起时填写并带入该节点；办理人模式为“发起人办理”时由发起人自动提交，其他模式仍保留为该办理人的待办任务。"
            />
            <el-form-item>
              <el-button type="primary" plain @click="openStartFormNode">
                <svg-icon icon="lucide:list-tree" class="mr-1 h-4 w-4" />
                配置发起表单与变量
              </el-button>
            </el-form-item>
          </template>
          <template v-if="nodeData.shape === 'decision-node'">
            <el-form-item label="一键生成分支">
              <div class="flex gap-2">
                <el-button size="small" type="primary" plain @click="createDecisionBranchNodes('approve')">生成审批分支节点</el-button>
                <el-button size="small" type="primary" plain @click="createDecisionBranchNodes('bool')">生成布尔分支节点</el-button>
                <el-button size="small" type="primary" plain @click="createDecisionBranchNodes('condition')">生成条件分支节点</el-button>
              </div>
            </el-form-item>
            <el-form-item label="分支模板">
              <div class="flex gap-2">
                <el-button size="small" plain @click="applyDecisionTemplate('approve')">审批模板(同意/拒绝)</el-button>
                <el-button size="small" plain @click="applyDecisionTemplate('bool')">布尔模板(true/false)</el-button>
                <el-button size="small" plain @click="applyDecisionTemplate('condition')">条件模板(金额>=1000)</el-button>
              </div>
            </el-form-item>
            <el-form-item>
              <el-text type="info">决策分支配置在连线上，双击连线可编辑“分支名称/逻辑值/条件表达式”。</el-text>
            </el-form-item>
          </template>
          <template v-if="nodeData.shape === 'event-node'">
            <el-form-item label="办理人模式">
              <el-select v-model="nodeData.assigneeMode" style="width:100%">
                <el-option label="发起时指定" value="start" />
                <el-option label="固定办理人" value="fixed" />
                <el-option label="发起人办理" value="initiator" />
              </el-select>
            </el-form-item>
            <el-form-item
              v-if="nodeData.assigneeMode !== 'initiator'"
              :label="nodeData.assigneeMode === 'start' ? '发起时默认办理人(可选)' : '默认办理人'"
            >
              <AssigneePicker v-model="nodeData.assigneeScope" />
            </el-form-item>
            <el-form-item>
              <el-text type="info">
                {{
                  nodeData.assigneeMode === 'start'
                    ? '发起流程时可为该节点指定办理人；未指定时会回退到默认办理人，再回退到发起人。'
                    : (nodeData.assigneeMode === 'fixed'
                      ? '固定办理人默认使用本节点配置，也可在发起流程时通过节点办理人参数覆盖。'
                      : '发起人办理：该节点直接由流程发起人处理。')
                }}
              </el-text>
            </el-form-item>
            <el-form-item label="允许回退">
              <el-switch v-model="nodeData.allowRollback" />
            </el-form-item>
            <template v-if="nodeData.assigneeMode !== 'initiator'">
              <el-divider content-position="left">审批策略</el-divider>
              <el-form-item label="签署模式">
                <el-select v-model="nodeData.signMode" class="w-full">
                  <el-option label="或签（任一人通过）" value="any" />
                  <el-option label="会签（全部通过）" value="all" />
                  <el-option label="比例会签（达到票数）" value="ratio" />
                </el-select>
              </el-form-item>
              <el-form-item v-if="nodeData.signMode === 'ratio'" label="通过票数">
                <el-input-number v-model="nodeData.requiredCount" :min="1" :step="1" controls-position="right" />
              </el-form-item>
              <el-form-item label="拒绝判定">
                <el-select v-model="nodeData.rejectMode" class="w-full">
                  <el-option label="一票否决" value="any" />
                  <el-option label="无法达到通过票数时拒绝" value="impossible" />
                </el-select>
              </el-form-item>
              <el-alert
                v-if="nodeDecisionRouting"
                class="mb-3"
                type="info"
                :closable="false"
                title="驳回走向由下游决策节点决定"
                :description="`下游决策节点「${nodeDecisionRouting.title}」已配置驳回分支，审批驳回会沿该分支执行，本节点的驳回去向不再生效。`"
              />
              <template v-else>
                <el-form-item label="驳回去向">
                  <el-select v-model="nodeData.rejectPolicy" class="w-full">
                    <el-option label="结束并标记驳回" value="terminate" />
                    <el-option label="退回上一人工节点" value="to_prev" />
                    <el-option label="退回发起人" value="to_start" />
                    <el-option label="退回指定节点" value="to_node" />
                  </el-select>
                </el-form-item>
                <el-form-item v-if="nodeData.rejectPolicy === 'to_node'" label="指定节点">
                  <el-select
                    v-model="nodeData.rejectTargetNodeId"
                    class="w-full"
                    filterable
                    placeholder="请选择上游人工节点"
                  >
                    <el-option
                      v-for="node in rejectTargetOptions"
                      :key="node.id"
                      :label="node.data?.title || node.id"
                      :value="node.id"
                    />
                  </el-select>
                </el-form-item>
              </template>
              <el-form-item label="任务超时（分钟）">
                <el-input-number v-model="nodeData.timeoutMinutes" :min="0" :step="30" controls-position="right" />
              </el-form-item>
            </template>
            <el-divider content-position="left">协作能力</el-divider>
            <el-form-item label="抄送人来源">
              <AssigneePicker v-model="nodeData.ccScope" />
            </el-form-item>
            <div class="grid grid-cols-2 gap-x-4 max-sm:grid-cols-1">
              <el-form-item label="抄送允许留言">
                <el-switch v-model="nodeData.ccCanComment" />
              </el-form-item>
              <el-form-item label="允许加签">
                <el-switch v-model="nodeData.allowAddSign" />
              </el-form-item>
              <el-form-item label="允许转办">
                <el-switch v-model="nodeData.allowTransfer" />
              </el-form-item>
            </div>
            <el-form-item label="节点表单配置">
              <el-radio-group
                v-model="nodeData.formSchemaMode"
                @change="handleFormSchemaModeChange"
              >
                <el-radio-button value="customform">表单中心</el-radio-button>
                <el-radio-button value="designer">可视化配置</el-radio-button>
                <el-radio-button value="json">JSON高级模式</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <div class="mb-3">
            <el-alert
              :type="formModeMeta.type"
              :closable="false"
              :title="formModeMeta.title"
              :description="formModeMeta.description"
            />
            </div>
            <template v-if="nodeData.formSchemaMode === 'customform'">
              <el-form-item label="已发布表单版本">
                <el-select
                  v-model="nodeData.customFormKey"
                  class="w-full"
                  filterable
                  remote
                  clearable
                  :remote-method="loadPublishedForms"
                  :loading="publishedFormsLoading"
                  placeholder="搜索并选择已发布表单"
                  @visible-change="handlePublishedFormsVisible"
                  @change="handleCustomFormChange"
                >
                  <el-option
                    v-for="item in publishedForms"
                    :key="`${item.ID}:${item.currentVersionID}`"
                    :label="`${item.name} (${item.code}) · v${item.currentVersionNumber}`"
                    :value="`${item.ID}:${item.currentVersionID}`"
                  />
                </el-select>
              </el-form-item>
              <el-alert
                v-if="customFormPreviewError"
                class="mt-3"
                type="error"
                :closable="false"
                :title="customFormPreviewError"
              />
              <el-skeleton
                v-else-if="customFormPreviewLoading"
                class="mt-3"
                :rows="5"
                animated
              />
              <div
                v-else-if="customFormPreviewRules.length"
                class="mt-3 rounded border border-solid border-gray-200 p-3"
              >
                <div class="mb-2 flex items-center justify-between gap-2">
                  <span class="font-medium">已发布表单展示示例</span>
                  <el-tag v-if="customFormPreview" size="small" effect="plain">
                    v{{ customFormPreview.version.version }}
                  </el-tag>
                </div>
                <div class="pointer-events-none">
                  <form-create
                    v-model:api="customFormPreviewApi"
                    :rule="customFormPreviewRules"
                    :option="customFormPreviewOptions"
                  />
                </div>
              </div>
              <el-empty
                v-else
                class="mt-3"
                description="请选择已发布表单版本查看展示示例"
                :image-size="72"
              />
              <el-alert
                v-if="!customFormPreviewError && !customFormPreviewLoading"
                type="info"
                :closable="false"
                title="流程保存后固定引用所选发布版本；表单后续发布不会改变该节点。"
              />
            </template>
            <template v-if="nodeData.formSchemaMode === 'designer'">
              <div class="mb-2 flex gap-2">
                <el-button type="primary" plain size="small" @click="addFormField">新增字段</el-button>
                <el-button size="small" @click="clearFormFields">清空字段</el-button>
              </div>
              <el-empty v-if="nodeData.formFields.length === 0" description="未配置字段，点击“新增字段”开始" :image-size="80" />
              <el-table v-else :data="nodeData.formFields" size="small" border>
                <el-table-column label="字段键" min-width="120">
                  <template #default="scope">
                    <el-input v-model="scope.row.key" placeholder="如 reason" />
                  </template>
                </el-table-column>
                <el-table-column label="字段名" min-width="120">
                  <template #default="scope">
                    <el-input v-model="scope.row.label" placeholder="如 请假原因" />
                  </template>
                </el-table-column>
                <el-table-column label="类型" min-width="120">
                  <template #default="scope">
                    <el-select v-model="scope.row.type" style="width:100%">
                      <el-option
                        v-for="item in fieldTypeOptions"
                        :key="item.value"
                        :label="item.label"
                        :value="item.value"
                      />
                    </el-select>
                  </template>
                </el-table-column>
                <el-table-column label="必填" width="70" align="center">
                  <template #default="scope">
                    <el-switch v-model="scope.row.required" />
                  </template>
                </el-table-column>
                <el-table-column label="占位提示" min-width="140">
                  <template #default="scope">
                    <el-input v-model="scope.row.placeholder" placeholder="placeholder" />
                  </template>
                </el-table-column>
                <el-table-column label="默认值" min-width="120">
                  <template #default="scope">
                    <el-input v-model="scope.row.defaultValue" placeholder="默认值" />
                  </template>
                </el-table-column>
                <el-table-column label="选项(逗号分隔)" min-width="160">
                  <template #default="scope">
                    <el-input
                      v-model="scope.row.optionsText"
                      :disabled="!needOptions(scope.row.type)"
                      placeholder="如 同意,拒绝"
                    />
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="70" align="center" fixed="right">
                  <template #default="scope">
                    <el-button link type="danger" @click="removeFormField(scope.$index)">删除</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </template>
            <el-form-item v-if="nodeData.formSchemaMode === 'json'" label="节点表单(JSON)">
              <el-input
                v-model="nodeData.formSchemaText"
                type="textarea"
                :rows="10"
                placeholder='例如：{"fields":[{"key":"reason","label":"请假原因","type":"text","required":true}]}'
              />
            </el-form-item>
          </template>
          <template v-if="nodeData.shape === 'http-node'">
            <el-form-item label="请求方法">
              <el-select v-model="nodeData.httpMethod" style="width:100%">
                <el-option label="GET" value="GET" />
                <el-option label="POST" value="POST" />
                <el-option label="PUT" value="PUT" />
                <el-option label="PATCH" value="PATCH" />
                <el-option label="DELETE" value="DELETE" />
              </el-select>
            </el-form-item>
            <el-form-item label="请求URL">
              <el-input v-model="nodeData.httpURL" placeholder="如 https://api.example.com/user/{{userId}}" />
            </el-form-item>
            <el-form-item label="超时(ms)">
              <el-input-number v-model="nodeData.httpTimeoutMs" :min="1000" :step="1000" />
            </el-form-item>
            <el-form-item label="Headers(JSON对象)">
              <el-input v-model="nodeData.httpHeadersText" type="textarea" :rows="4" placeholder='如 {"Authorization":"Bearer {{token}}"}' />
            </el-form-item>
            <el-form-item label="Query参数(JSON对象)">
              <el-input v-model="nodeData.httpQueryText" type="textarea" :rows="4" placeholder='如 {"uid":"{{userId}}"}' />
            </el-form-item>
            <el-form-item label="Body类型">
              <el-select v-model="nodeData.httpBodyType" style="width:100%">
                <el-option label="无" value="none" />
                <el-option label="JSON" value="json" />
                <el-option label="文本" value="text" />
              </el-select>
            </el-form-item>
            <el-form-item v-if="nodeData.httpBodyType !== 'none'" label="Body内容">
              <el-input
                v-model="nodeData.httpBodyText"
                type="textarea"
                :rows="6"
                :placeholder="httpBodyPlaceholder"
              />
            </el-form-item>
            <el-form-item label="结果提取路径(resultPath)">
              <el-input v-model="nodeData.httpResultPath" placeholder="如 body.data.token (留空默认返回body)" />
            </el-form-item>
            <el-form-item label="结果存储键(resultKey)">
              <el-input v-model="nodeData.httpResultKey" placeholder="如 httpResult" />
            </el-form-item>
            <el-form-item>
              <el-text type="info">支持模板变量: `&#123;&#123;field&#125;&#125;`、`&#123;&#123;nested.field&#125;&#125;`，提取路径支持 `body.data.0.id`。</el-text>
            </el-form-item>
          </template>
          <template v-if="nodeData.shape === 'script-node'">
            <el-form-item label="执行器">
              <el-select v-model="nodeData.scriptRunner" style="width:100%">
                <el-option label="auto(自动)" value="auto" />
                <el-option label="powershell" value="powershell" />
                <el-option label="pwsh" value="pwsh" />
                <el-option label="cmd" value="cmd" />
                <el-option label="bash" value="bash" />
                <el-option label="sh" value="sh" />
              </el-select>
            </el-form-item>
            <el-form-item label="超时(ms)">
              <el-input-number v-model="nodeData.scriptTimeoutMs" :min="1000" :step="1000" />
            </el-form-item>
            <el-form-item label="输出格式">
              <el-select v-model="nodeData.scriptOutputType" style="width:100%">
                <el-option label="auto" value="auto" />
                <el-option label="json" value="json" />
                <el-option label="text" value="text" />
              </el-select>
            </el-form-item>
            <el-form-item label="脚本内容">
              <el-input v-model="nodeData.scriptContent" type="textarea" :rows="8" placeholder='如 echo "{\"ok\":true,\"name\":\"{{userName}}\"}"' />
            </el-form-item>
            <el-form-item label="环境变量(JSON对象)">
              <el-input v-model="nodeData.scriptEnvText" type="textarea" :rows="4" placeholder='如 {"TOKEN":"{{token}}"}' />
            </el-form-item>
            <el-form-item label="工作目录(可选)">
              <el-input v-model="nodeData.scriptWorkDir" placeholder="如 /app/workdir 或 C:\\workdir" />
            </el-form-item>
            <el-form-item label="结果提取路径(resultPath)">
              <el-input v-model="nodeData.scriptResultPath" placeholder="如 data.value (留空返回完整输出)" />
            </el-form-item>
            <el-form-item label="结果存储键(resultKey)">
              <el-input v-model="nodeData.scriptResultKey" placeholder="如 scriptResult" />
            </el-form-item>
            <el-form-item>
              <el-text type="info">脚本可读取环境变量 `FLOW_INPUT_JSON`，也支持 `&#123;&#123;field&#125;&#125;` 模板替换。</el-text>
            </el-form-item>
          </template>
        </el-form>
        <el-form v-else label-position="top">
          <el-form-item label="连线ID">
            {{ edgeData.edgeId }}
          </el-form-item>
          <el-form-item label="来源节点">
            {{ edgeData.sourceTitle || edgeData.sourceId }} ({{ edgeData.sourceId }})
          </el-form-item>
          <el-form-item label="目标节点">
            {{ edgeData.targetId }}
          </el-form-item>
          <el-form-item label="分支名称(可选)">
            <el-input v-model="edgeData.title" placeholder="如 同意分支" />
          </el-form-item>
          <el-form-item label="分支逻辑值">
            <el-input v-model="edgeData.logic" placeholder="如 approve / reject / true / false" />
          </el-form-item>
          <el-form-item label="条件表达式(可选)">
            <el-input v-model="edgeData.expression" placeholder="如 (amount >= 1000 AND days > 3) OR urgent == true" />
            <el-text type="info">支持 AND/OR、括号与比较符: ==、!=、&gt;、&gt;=、&lt;、&lt;=，表达式用于自动分支匹配。</el-text>
            <div v-if="edgeData.sourceShape === 'decision-node'" class="mt-2 w-full rounded border border-solid border-gray-200 p-3">
              <div class="mb-2 flex items-center justify-between gap-2">
                <span class="font-medium">上游表单字段</span>
                <el-tag size="small" effect="plain">表达式可使用 previous.&lt;字段&gt;</el-tag>
              </div>
              <el-skeleton v-if="conditionFieldLoading" :rows="2" animated />
              <el-alert
                v-else-if="conditionFieldError"
                type="warning"
                :closable="false"
                :title="conditionFieldError"
              />
              <div v-else-if="conditionFields.length" class="flex flex-wrap gap-2">
                <el-button
                  v-for="field in conditionFields"
                  :key="field.key"
                  size="small"
                  plain
                  @click="insertConditionField(field)"
                >
                  {{ field.expressionPath }} · {{ field.label }}
                </el-button>
              </div>
              <el-empty
                v-else
                :image-size="52"
                description="上游节点暂未配置可引用的表单字段"
              />
              <el-text v-if="conditionFields.length" type="info" class="mt-2 block">
                点击字段会插入表达式；例如 previous.amount &gt;= 1000。也兼容直接使用 amount 等旧写法。
              </el-text>
            </div>
          </el-form-item>
          <el-form-item v-if="edgeData.sourceShape === 'decision-node'">
            <div class="flex gap-2">
              <el-button size="small" plain @click="quickSetEdgeLogic('approve', '同意')">同意</el-button>
              <el-button size="small" plain @click="quickSetEdgeLogic('reject', '拒绝')">拒绝</el-button>
              <el-button size="small" plain @click="quickSetEdgeLogic('true', '是')">是</el-button>
              <el-button size="small" plain @click="quickSetEdgeLogic('false', '否')">否</el-button>
              <el-button size="small" plain @click="quickSetEdgeExpression('(amount >= 1000 AND days > 3) OR urgent == true', '复杂条件')">条件示例</el-button>
            </div>
          </el-form-item>
          <el-form-item label="描述">
            <el-input v-model="edgeData.description" type="textarea" :rows="3" />
          </el-form-item>
        </el-form>

        <template #header>
          <div class="flex justify-between items-center">
            <span class="text-lg">{{ drawerType === 'edge' ? '连线属性' : '节点属性' }}</span>
            <div>
              <el-button @click="closeDialog">取 消</el-button>
              <el-button
                  type="primary"
                  @click="enterDialog"
              >确 定</el-button>
            </div>
          </div>
        </template>


      </el-drawer>
    </div>
  </div>

</template>

<script setup>

import {RegisterNodes} from "@/plugin/flow/view/components/node";

defineOptions({
  name: 'FlowGraph'
})


const props = defineProps({
  flowUUID: {
    type: String,
    required: true
  },
  templateKey: {
    type: String,
    default: ''
  },
  focusNode: {
    type: String,
    default: ''
  }
})

import {computed, nextTick, onMounted, ref} from "vue";
import {Graph, Shape} from "@antv/x6";
import {Selection} from "@antv/x6-plugin-selection";
import {Snapline} from "@antv/x6-plugin-snapline";
import {Keyboard} from "@antv/x6-plugin-keyboard";
import {Clipboard} from "@antv/x6-plugin-clipboard";
import {History} from "@antv/x6-plugin-history";
import {Stencil} from "@antv/x6-plugin-stencil";
import { Export } from '@antv/x6-plugin-export'
import {RegisterEvent} from "@/plugin/flow/view/components/event";
import {findGraph, saveGraph} from "@/plugin/flow/api/flow";
import {getDefinitionList, getRuntimeForm} from "@/plugin/customform/api/form";
import {cloneSchemaValue} from "@/plugin/customform/utils/schema";
import {getFlowGraphTemplate} from "@/plugin/flow/view/components/graph-templates";
import {buildEdgeLabels} from "@/plugin/flow/view/components/edge-label";
import {
  buildFlowEdgeConfig,
  findUpstreamArtificialNodes,
  getPortIdByGroup,
  isRejectReturnEdge,
  syncRejectReturnEdges,
  restoreFlowEdges
} from '@/plugin/flow/utils/graph-edge'
import {ElMessage, ElMessageBox} from "element-plus";
import AssigneePicker from "@/plugin/flow/view/components/assigneePicker.vue";

const graphContainerRef = ref()

const graphRef = ref()

const stencilRef = ref()

const drawerVisible = ref(false)
const savingGraph = ref(false)
const publishedForms = ref([])
const publishedFormsLoading = ref(false)
const conditionFields = ref([])
const conditionFieldLoading = ref(false)
const conditionFieldError = ref('')
let conditionFieldSequence = 0

const customFormPreview = ref(null)
const customFormPreviewApi = ref()
const customFormPreviewRules = ref([])
const customFormPreviewOptions = ref({
  submitBtn: false,
  resetBtn: false
})
const customFormPreviewLoading = ref(false)
const customFormPreviewError = ref('')
let customFormPreviewSequence = 0

const loadPublishedForms = async (keyword = '') => {
  publishedFormsLoading.value = true
  try {
    const res = await getDefinitionList({
      page: 1,
      pageSize: 100,
      status: 'published',
      keyword
    })
    if (res.code === 0) {
      const currentSelection = publishedForms.value.find(
        item => `${item.ID}:${item.currentVersionID}` === nodeData.value.customFormKey
      )
      const nextForms = (res.data?.list || []).filter(item => item.currentVersionID)
      if (
        currentSelection &&
        !nextForms.some(item => item.ID === currentSelection.ID && item.currentVersionID === currentSelection.currentVersionID)
      ) {
        nextForms.push(currentSelection)
      }
      publishedForms.value = nextForms
    }
  } finally {
    publishedFormsLoading.value = false
  }
}

const handlePublishedFormsVisible = (visible) => {
  if (visible && publishedForms.value.length === 0) {
    loadPublishedForms()
  }
}

const handleCustomFormChange = (formKey) => {
  const selected = publishedForms.value.find(item => `${item.ID}:${item.currentVersionID}` === formKey)
  nodeData.value.formRef = selected
    ? {
        source: 'customform',
        formID: selected.ID,
        versionID: selected.currentVersionID,
        version: selected.currentVersionNumber
      }
    : {}
  nodeData.value.formSchemaText = ''
  if (selected) {
    loadCustomFormPreview(nodeData.value.formRef)
  } else {
    resetCustomFormPreview()
  }
}

const fieldTypeOptions = [
  { label: '单行文本', value: 'text' },
  { label: '多行文本', value: 'textarea' },
  { label: '数字', value: 'number' },
  { label: '下拉选择', value: 'select' },
  { label: '单选', value: 'radio' },
  { label: '多选', value: 'checkbox' },
  { label: '开关', value: 'switch' },
  { label: '日期', value: 'date' }
]

const needOptions = (type) => ['select', 'radio', 'checkbox'].includes(type)

const createEmptyFormField = () => ({
  key: '',
  label: '',
  type: 'text',
  required: false,
  placeholder: '',
  defaultValue: '',
  optionsText: ''
})

const normalizeOptionText = (options) => {
  if (!Array.isArray(options)) {
    return ''
  }
  return options.map(item => {
    if (item && typeof item === 'object') {
      return `${item.label ?? item.value ?? ''}`
    }
    return `${item ?? ''}`
  }).filter(Boolean).join(',')
}

const normalizeFieldFromSchema = (field) => ({
  key: `${field?.key ?? ''}`,
  label: `${field?.label ?? ''}`,
  type: `${field?.type ?? 'text'}`,
  required: !!field?.required,
  placeholder: `${field?.placeholder ?? ''}`,
  defaultValue: field?.defaultValue ?? '',
  optionsText: normalizeOptionText(field?.options)
})

const parseOptionsText = (text) => {
  const value = `${text ?? ''}`.trim()
  if (!value) {
    return []
  }
  return value.split(',').map(item => item.trim()).filter(Boolean).map(item => ({
    label: item,
    value: item
  }))
}

const normalizeFormSchema = (rawSchema) => {
  if (!rawSchema) {
    return {}
  }
  if (typeof rawSchema === 'string') {
    try {
      return JSON.parse(rawSchema)
    } catch (e) {
      return {}
    }
  }
  return rawSchema
}

const normalizeObject = (rawValue) => {
  if (!rawValue) {
    return {}
  }
  if (typeof rawValue === 'string') {
    try {
      const parsed = JSON.parse(rawValue)
      return parsed && typeof parsed === 'object' ? parsed : {}
    } catch (e) {
      return {}
    }
  }
  return typeof rawValue === 'object' ? rawValue : {}
}

// 未选择任何抄送人时保存为空对象，避免把设计器默认值
// { type: 'user', ids: [] } 落库后影响后续发布校验与运行时抄送解析。
const normalizeCcScopeForSave = (scope) => {
  const normalized = normalizeObject(scope)
  const type = `${normalized.type ?? ''}`.trim()
  if (!type) {
    return {}
  }
  const ids = Array.isArray(normalized.ids) ? normalized.ids : []
  if (type === 'user' && ids.length === 0) {
    return {}
  }
  return { ...normalized, type, ids }
}

const conditionFieldType = (type) => {
  const value = `${type ?? ''}`.trim().toLowerCase()
  if (['inputnumber', 'number', 'slider', 'rate'].includes(value)) {
    return 'number'
  }
  if (['switch', 'checkbox', 'radio', 'select', 'cascader', 'date', 'datepicker'].includes(value)) {
    return value === 'datepicker' ? 'date' : value
  }
  return 'string'
}

const joinConditionPath = (prefix, key) => {
  const normalizedPrefix = `${prefix ?? ''}`.trim()
  const normalizedKey = `${key ?? ''}`.trim()
  if (!normalizedKey) {
    return normalizedPrefix
  }
  return normalizedPrefix ? `${normalizedPrefix}.${normalizedKey}` : normalizedKey
}

const getJSONFieldKey = (value) => {
  if (!value || typeof value !== 'object' || Array.isArray(value)) {
    return ''
  }
  for (const key of ['key', 'field', 'prop', 'model', 'valueKey']) {
    const candidate = `${value[key] ?? ''}`.trim()
    if (candidate) {
      return candidate
    }
  }
  const name = `${value.name ?? ''}`.trim()
  if (name && (value.type || value.component || value.label || value.title || value.props)) {
    return name
  }
  return ''
}

const isJSONFieldDescriptor = (value) => {
  if (!value || typeof value !== 'object' || Array.isArray(value)) {
    return false
  }
  return ['type', 'component', 'label', 'title', 'props', 'options', 'defaultValue'].some(
    key => Object.prototype.hasOwnProperty.call(value, key)
  )
}

const isJSONLayoutDescriptor = (value) => {
  const type = `${value?.type ?? ''}`.trim().toLowerCase()
  return ['row', 'col', 'layout', 'container', 'group', 'form'].includes(type)
}

const pushConditionField = (result, field, source) => {
  const path = `${field?.path ?? field?.key ?? field?.field ?? ''}`.trim()
  if (!path || result.some(item => item.path === path && item.sourceNodeId === source.nodeId)) {
    return
  }
  result.push({
    key: `${source.nodeId}:${path}`,
    path,
    expressionPath: `previous.${path}`,
    label: `${field?.label ?? field?.title ?? path}`.trim() || path,
    type: conditionFieldType(field?.type),
    sourceNodeId: source.nodeId,
    sourceTitle: source.title
  })
}

const extractJSONFieldPaths = (value, prefix = '', result = [], depth = 0) => {
  if (depth > 8 || value === null || value === undefined) {
    return result
  }
  if (Array.isArray(value)) {
    value.forEach((item, index) => {
      const itemKey = getJSONFieldKey(item)
      if (itemKey) {
        const fieldPath = joinConditionPath(prefix, itemKey)
        result.push({
          path: fieldPath,
          label: item.label || item.title || item.name || fieldPath,
          type: item.type
        })
        if (item.children) {
          extractJSONFieldPaths(item.children, fieldPath, result, depth + 1)
        }
        return
      }
      extractJSONFieldPaths(item, joinConditionPath(prefix, index), result, depth + 1)
    })
    return result
  }
  if (typeof value !== 'object') {
    if (prefix) {
      result.push({ path: prefix, label: prefix, type: typeof value })
    }
    return result
  }

  const fieldKey = getJSONFieldKey(value)
  if (fieldKey) {
    const fieldPath = joinConditionPath(prefix, fieldKey)
    result.push({
      path: fieldPath,
      label: value.label || value.title || value.name || fieldPath,
      type: value.type
    })
    if (value.children) {
      extractJSONFieldPaths(value.children, fieldPath, result, depth + 1)
    }
    return result
  }

  if (prefix && isJSONFieldDescriptor(value) && !isJSONLayoutDescriptor(value)) {
    result.push({
      path: prefix,
      label: value.label || value.title || prefix,
      type: value.type
    })
    return result
  }

  Object.entries(value).forEach(([key, child]) => {
    if ([
      'type',
      'label',
      'title',
      'required',
      '$required',
      'placeholder',
      'defaultValue',
      'options',
      'component',
      'props',
      'effect',
      'validation',
      'rules'
    ].includes(key)) {
      return
    }
    const childPrefix = ['fields', 'children', 'items', 'columns'].includes(key)
      ? prefix
      : joinConditionPath(prefix, key)
    extractJSONFieldPaths(child, childPrefix, result, depth + 1)
  })
  return result
}

const collectCustomConditionFields = (rules, source, result = []) => {
  if (!Array.isArray(rules)) {
    return result
  }
  rules.forEach(rule => {
    const path = `${rule?.field ?? ''}`.trim()
    if (path) {
      pushConditionField(result, {
        path,
        label: rule?.title || rule?.label || path,
        type: rule?.type
      }, source)
    }
    if (Array.isArray(rule?.children)) {
      collectCustomConditionFields(rule.children, source, result)
    }
  })
  return result
}

const collectDesignerConditionFields = (schema, source, result = []) => {
  const normalized = normalizeFormSchema(schema)
  if (!normalized || typeof normalized !== 'object') {
    return result
  }
  if (Array.isArray(normalized.fields)) {
    normalized.fields.forEach(field => pushConditionField(result, field, source))
    return result
  }
  extractJSONFieldPaths(normalized).forEach(field => pushConditionField(result, field, source))
  return result
}

const getNearestUpstreamFormNodes = (nodeId) => {
  const graph = graphRef.value
  if (!graph || !nodeId) {
    return []
  }
  const queue = [nodeId]
  const visited = new Set([nodeId])
  const result = []
  while (queue.length > 0) {
    const currentId = queue.shift()
    const incoming = graph.getIncomingEdges(currentId) || []
    incoming.forEach(edge => {
      const sourceId = edge?.getSourceCellId?.()
      if (!sourceId || visited.has(sourceId)) {
        return
      }
      visited.add(sourceId)
      const sourceCell = graph.getCellById(sourceId)
      if (!sourceCell) {
        return
      }
      if (sourceCell.shape === 'event-node') {
        result.push(sourceCell)
        return
      }
      queue.push(sourceId)
    })
  }
  return result
}

const resetConditionFieldContext = () => {
  conditionFieldSequence += 1
  conditionFields.value = []
  conditionFieldLoading.value = false
  conditionFieldError.value = ''
}

const loadConditionFieldContext = async (decisionNodeId) => {
  const sequence = ++conditionFieldSequence
  conditionFields.value = []
  conditionFieldError.value = ''
  const sourceCells = getNearestUpstreamFormNodes(decisionNodeId)
  if (sourceCells.length === 0) {
    conditionFieldLoading.value = false
    return
  }

  conditionFieldLoading.value = true
  const fields = []
  const errors = []
  await Promise.all(sourceCells.map(async sourceCell => {
    const data = sourceCell.getData?.() || {}
    const source = {
      nodeId: sourceCell.id,
      title: data.title || sourceCell.id
    }
    const formRef = normalizeObject(data.formRef)
    try {
      if (formRef.source === 'customform' && formRef.formID && formRef.versionID) {
        const res = await getRuntimeForm({ ID: formRef.formID, versionID: formRef.versionID })
        if (res.code !== 0) {
          throw new Error(res.msg || '已发布表单加载失败')
        }
        const rules = cloneSchemaValue(res.data?.version?.schema, [])
        collectCustomConditionFields(rules, source, fields)
        return
      }
      collectDesignerConditionFields(data.formSchema, source, fields)
    } catch (error) {
      errors.push(`${source.title}: ${error?.message || '表单字段加载失败'}`)
    }
  }))

  if (sequence !== conditionFieldSequence) {
    return
  }
  const deduped = []
  fields.forEach(field => {
    const existing = deduped.find(item => item.expressionPath === field.expressionPath)
    if (!existing) {
      deduped.push(field)
      return
    }
    if (existing.sourceTitle !== field.sourceTitle) {
      existing.sourceTitle = `${existing.sourceTitle} / ${field.sourceTitle}`
    }
  })
  conditionFields.value = deduped
  conditionFieldError.value = errors.join('；')
  conditionFieldLoading.value = false
}

const insertConditionField = (field) => {
  const token = `${field?.expressionPath ?? ''}`.trim()
  if (!token) {
    return
  }
  const current = `${edgeData.value.expression ?? ''}`.trim()
  edgeData.value.expression = current ? `${current} ${token}` : token
}

const resetCustomFormPreview = () => {
  customFormPreviewSequence += 1
  customFormPreview.value = null
  customFormPreviewRules.value = []
  customFormPreviewOptions.value = {
    submitBtn: false,
    resetBtn: false
  }
  customFormPreviewLoading.value = false
  customFormPreviewError.value = ''
}

const loadCustomFormPreview = async (formRef) => {
  const normalizedRef = normalizeObject(formRef)
  const formID = Number(normalizedRef.formID)
  const versionID = Number(normalizedRef.versionID)
  const sequence = ++customFormPreviewSequence

  customFormPreview.value = null
  customFormPreviewRules.value = []
  customFormPreviewOptions.value = {
    submitBtn: false,
    resetBtn: false
  }
  customFormPreviewError.value = ''
  if (!formID || !versionID) {
    customFormPreviewLoading.value = false
    return
  }

  customFormPreviewLoading.value = true
  try {
    const res = await getRuntimeForm({ ID: formID, versionID })
    if (sequence !== customFormPreviewSequence) {
      return
    }
    if (res.code !== 0) {
      customFormPreviewError.value = res.msg || '已发布表单加载失败'
      return
    }
    customFormPreview.value = res.data
    customFormPreviewRules.value = cloneSchemaValue(res.data?.version?.schema, [])
    customFormPreviewOptions.value = {
      ...cloneSchemaValue(res.data?.version?.options, {}),
      submitBtn: false,
      resetBtn: false
    }
  } catch (error) {
    if (sequence === customFormPreviewSequence) {
      customFormPreviewError.value = error?.message || '已发布表单加载失败'
    }
  } finally {
    if (sequence === customFormPreviewSequence) {
      customFormPreviewLoading.value = false
    }
  }
}

const toPrettyJSONText = (value, fallback = '{}') => {
  if (value === null || value === undefined || value === '') {
    return fallback
  }
  if (typeof value === 'string') {
    try {
      const parsed = JSON.parse(value)
      return JSON.stringify(parsed, null, 2)
    } catch (e) {
      return value
    }
  }
  try {
    return JSON.stringify(value, null, 2)
  } catch (e) {
    return fallback
  }
}

const parseObjectText = (text, label) => {
  const raw = `${text ?? ''}`.trim()
  if (!raw) {
    return { data: {} }
  }
  try {
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return { error: `${label}必须是JSON对象` }
    }
    return { data: parsed }
  } catch (e) {
    return { error: `${label}JSON格式错误` }
  }
}

const parseJSONText = (text, label) => {
  const raw = `${text ?? ''}`.trim()
  if (!raw) {
    return { data: {} }
  }
  try {
    return { data: JSON.parse(raw) }
  } catch (e) {
    return { error: `${label}JSON格式错误` }
  }
}

const schemaToFormFields = (schema) => {
  const formSchema = normalizeFormSchema(schema)
  if (!formSchema || typeof formSchema !== 'object') {
    return []
  }
  if (!Array.isArray(formSchema.fields)) {
    return []
  }
  return formSchema.fields.map(item => normalizeFieldFromSchema(item))
}

const buildSchemaFromFormFields = (fields) => {
  const cleanFields = []
  const keySet = new Set()
  for (let i = 0; i < fields.length; i++) {
    const field = fields[i]
    const key = `${field.key ?? ''}`.trim()
    const label = `${field.label ?? ''}`.trim()
    if (!key) {
      return { error: `第${i + 1}行字段键不能为空` }
    }
    if (keySet.has(key)) {
      return { error: `字段键重复: ${key}` }
    }
    keySet.add(key)
    const type = `${field.type ?? 'text'}`.trim() || 'text'
    const item = {
      key,
      label: label || key,
      type,
      required: !!field.required,
      placeholder: `${field.placeholder ?? ''}`.trim(),
      defaultValue: field.defaultValue ?? ''
    }
    if (needOptions(type)) {
      const options = parseOptionsText(field.optionsText)
      if (options.length === 0) {
        return { error: `第${i + 1}行为选项类型，必须配置选项` }
      }
      item.options = options
    }
    cleanFields.push(item)
  }
  if (cleanFields.length === 0) {
    return { schema: {} }
  }
  return {
    schema: {
      fields: cleanFields
    }
  }
}

const addFormField = () => {
  nodeData.value.formFields.push(createEmptyFormField())
}

const removeFormField = (index) => {
  nodeData.value.formFields.splice(index, 1)
}

const clearFormFields = () => {
  nodeData.value.formFields = []
}

const quickSetEdgeLogic = (logic, title) => {
  edgeData.value.logic = logic
  edgeData.value.expression = ''
  if (!edgeData.value.title) {
    edgeData.value.title = title
  }
}

const quickSetEdgeExpression = (expression, title) => {
  edgeData.value.logic = ''
  edgeData.value.expression = expression
  if (!edgeData.value.title) {
    edgeData.value.title = title
  }
}

const getDecisionTemplateMap = (template) => {
  if (template === 'condition') {
    return [
      { logic: '', title: '复杂条件', expression: '(amount >= 1000 AND days > 3) OR urgent == true' },
      { logic: '', title: '其他', expression: '' }
    ]
  }
  if (template === 'bool') {
    return [
      { logic: 'true', title: '是', expression: '' },
      { logic: 'false', title: '否', expression: '' }
    ]
  }
  return [
    { logic: 'approve', title: '同意', expression: '' },
    { logic: 'reject', title: '拒绝', expression: '' }
  ]
}

const createEventNodeData = (name, title) => ({
  name,
  title,
  description: '',
  assigneeMode: 'start',
  assignee: [],
  assigneeScope: { type: 'user', ids: [] },
  allowRollback: true,
  signMode: 'any',
  requiredCount: 1,
  rejectMode: 'any',
  rejectPolicy: 'to_prev',
  rejectTargetNodeId: '',
  timeoutMinutes: 0,
  ccScope: { type: 'user', ids: [] },
  ccCanComment: false,
  allowAddSign: true,
  allowTransfer: true,
  formSchema: {},
  formRef: {}
})

const endNodeShapes = new Set(['end-node', 'end-success-node', 'end-fail-node'])
const branchingNodeShapes = new Set(['decision-node', 'parallel-node'])

const buildDefaultEdgeData = (patch = {}) => ({
  name: 'edge',
  edgeId: '',
  title: '',
  description: '',
  logic: '',
  expression: '',
  ...patch
})

const buildDefaultEdgeStyle = (data = {}) => buildFlowEdgeConfig(data)

const syncEdgeLabel = (edge) => {
  if (!edge || typeof edge.setLabels !== 'function') {
    return
  }
  edge.setLabels(buildEdgeLabels(edge.getData?.() || {}))
}

const addTemplateEdge = (edge, nodeMap) => {
  const sourceNode = nodeMap.get(edge.source)
  const targetNode = nodeMap.get(edge.target)
  if (!sourceNode || !targetNode) {
    return
  }
  const sourcePort = getPortIdByGroup(sourceNode, edge.sourcePort || 'right')
  const targetPort = getPortIdByGroup(targetNode, edge.targetPort || 'left')
  const data = buildDefaultEdgeData({
    title: edge.title || '',
    description: edge.description || '',
    logic: edge.logic || '',
    expression: edge.expression || ''
  })
  graphRef.value.addEdge({
    shape: 'edge',
    ...buildDefaultEdgeStyle(data),
    source: sourcePort
      ? { cell: sourceNode.id, port: sourcePort }
      : { cell: sourceNode.id },
    target: targetPort
      ? { cell: targetNode.id, port: targetPort }
      : { cell: targetNode.id },
    data
  })
}

const applyFlowTemplate = async (templateKey, options = {}) => {
  const template = getFlowGraphTemplate(templateKey)
  if (!template || !graphRef.value) {
    return
  }
  const currentCells = graphRef.value.getCells() || []
  if (currentCells.length > 0 && options.confirm !== false) {
    try {
      await ElMessageBox.confirm(
        `应用“${template.name}”将覆盖当前画布，是否继续？`,
        '应用流程模板',
        {
          confirmButtonText: '覆盖并应用',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
    } catch (e) {
      return
    }
  }

  closeDialog()
  graphRef.value.cleanSelection()
  graphRef.value.removeCells(currentCells)

  const nodeMap = new Map()
  template.nodes.forEach(item => {
    const node = graphRef.value.createNode({
      shape: item.shape,
      x: item.x,
      y: item.y,
      label: item.label,
      data: item.data
    })
    graphRef.value.addNode(node)
    nodeMap.set(item.key, node)
  })
  template.edges.forEach(edge => addTemplateEdge(edge, nodeMap))
  syncRejectReturnEdges(graphRef.value)
  if (options.notify !== false) {
    ElMessage.success(`已应用${template.name}，请按业务配置办理人和表单`)
  }
}

const createDecisionBranchNodes = (template) => {
  const decisionNodeID = nodeData.value.nodeId
  if (!decisionNodeID) {
    return
  }
  const decisionNode = graphRef.value.getCellById(decisionNodeID)
  if (!decisionNode) {
    return
  }
  const outgoingEdges = graphRef.value.getOutgoingEdges(decisionNodeID) || []
  if (outgoingEdges.length > 0) {
    ElMessage.warning('该决策节点已有外连线，请先清理后再一键生成')
    return
  }
  const templateMap = getDecisionTemplateMap(template)
  const position = decisionNode.getPosition()
  const size = decisionNode.getSize()
  const baseX = position.x + (size?.width || 56) + 140
  const startY = position.y - ((templateMap.length - 1) * 160) / 2
  const suffix = Date.now()
  const createdNodes = templateMap.map((item, index) => {
    const title = `${item.title}节点`
    const eventNode = graphRef.value.createNode({
      shape: 'event-node',
      x: baseX,
      y: startY + index * 160,
      label: title,
      data: createEventNodeData(`event_${template}_${suffix}_${index + 1}`, title)
    })
    graphRef.value.addNode(eventNode)
    return eventNode
  })
  createdNodes.forEach((targetNode, index) => {
    const branch = templateMap[index]
    const sourcePort = getPortIdByGroup(decisionNode, 'right')
    const targetPort = getPortIdByGroup(targetNode, 'left')
    const data = buildDefaultEdgeData({
      title: branch.title,
      logic: branch.logic,
      expression: branch.expression || ''
    })
    graphRef.value.addEdge({
      shape: 'edge',
      ...buildDefaultEdgeStyle(data),
      source: sourcePort ? { cell: decisionNodeID, port: sourcePort } : { cell: decisionNodeID },
      target: targetPort ? { cell: targetNode.id, port: targetPort } : { cell: targetNode.id },
      data
    })
  })
  graphRef.value.cleanSelection()
  graphRef.value.select(createdNodes)
  ElMessage.success('已生成分支节点和连线')
}

const applyDecisionTemplate = (template) => {
  const decisionNodeID = nodeData.value.nodeId
  if (!decisionNodeID) {
    return
  }
  const edges = graphRef.value.getOutgoingEdges(decisionNodeID) || []
  if (edges.length !== 2) {
    ElMessage.warning('模板需要决策节点恰好有两条外连线')
    return
  }
  const sortedEdges = [...edges].sort((a, b) => `${a.id}`.localeCompare(`${b.id}`))
  const templateMap = getDecisionTemplateMap(template)
  sortedEdges.forEach((edge, index) => {
    const source = edge.getData() || {}
    edge.setData({
      ...source,
      logic: templateMap[index].logic,
      title: templateMap[index].title,
      expression: templateMap[index].expression || ''
    })
    syncEdgeLabel(edge)
  })
  ElMessage.success('分支模板应用成功')
}


const save = async () => {
  if (savingGraph.value) return
  savingGraph.value = true
  try {
    const graphJSON = graphRef.value.toJSON()
    const req = {
      flowUUID: props.flowUUID,
      nodes: [],
      edges: []
    }
    graphJSON.cells.forEach((item) => {
      if (item.shape === 'edge') {
        if (isRejectReturnEdge(item)) return
        req.edges.push(item)
      } else {
        req.nodes.push(item)
      }
    })
    const res = await saveGraph(req)
    if (res.code === 0) {
      ElMessage.success('保存成功')
    } else {
      ElMessage.error(res.msg || 'Flow save failed')
    }
  } catch (error) {
    ElMessage.error(error?.message || 'Flow save failed')
  } finally {
    savingGraph.value = false
  }
}

const getGraph = async () => {
  const res = await findGraph({uuid: props.flowUUID})
    const reflow = res.data?.reflow
    if (res.code === 0 && reflow?.ID && reflow.nodes?.length > 0) {
      const jsonData = {
        cells:[]
      }
      reflow.edges.forEach((item) => {
        jsonData.cells.push(item)
      })
      reflow.nodes.forEach((item) => {
        jsonData.cells.push(item)
      })
      graphRef.value.fromJSON(jsonData)
      restoreFlowEdges(graphRef.value)
      syncRejectReturnEdges(graphRef.value)
      await nextTick()
      if (typeof graphRef.value.zoomToFit === 'function') {
        graphRef.value.zoomToFit({ padding: 32, maxScale: 1 })
      }
      if (props.focusNode) {
        const focusCell = graphRef.value.getCellById(props.focusNode)
        if (focusCell) {
          graphRef.value.select(focusCell)
          graphRef.value.centerCell(focusCell)
        }
      }
      if (typeof graphRef.value.centerContent === 'function') {
        graphRef.value.centerContent()
      }
      return
    }

    if (res.code === 0 && props.templateKey) {
      await applyFlowTemplate(props.templateKey, {
        confirm: false
      })
    }
}


const copy= () => {
  const cells = graphRef.value.getSelectedCells()
  if (cells.length) {
    graphRef.value.copy(cells)
  }
}
const cut = () => {
  const cells = graphRef.value.getSelectedCells()
  if (cells.length) {
    graphRef.value.cut(cells)
  }
}
const paste = () => {
  if (!graphRef.value.isClipboardEmpty()) {
    const cells = graphRef.value.paste({ offset: 32 })
    graphRef.value.cleanSelection()
    graphRef.value.select(cells)
  }
}

const selectAll = () => {
  const nodes = graphRef.value.getNodes()
  if (nodes) {
    graphRef.value.select(nodes)
  }
}
const undo = () => {
  if (graphRef.value.canUndo()) {
    graphRef.value.undo()
  }
}
const redo = () => {
  if (graphRef.value.canRedo()) {
    graphRef.value.redo()
  }
}
const del = () =>{
  const cells = graphRef.value.getSelectedCells()
  if (cells.length) {
    graphRef.value.removeCells(cells)
  }
}

const buildDefaultNodeData = () => ({
  nodeId: '',
  shape: '',
  name: '',
  title: '',
  description: '',
  assigneeMode: 'start',
  assignee: [],
  assigneeScope: { type: 'user', ids: [] },
  allowRollback: true,
  signMode: 'any',
  requiredCount: 1,
  rejectMode: 'any',
  rejectPolicy: 'to_prev',
  rejectTargetNodeId: '',
  timeoutMinutes: 0,
  ccScope: { type: 'user', ids: [] },
  ccCanComment: false,
  allowAddSign: true,
  allowTransfer: true,
  formSchemaMode: 'designer',
  formSchemaText: '',
  formFields: [],
  customFormKey: '',
  formRef: {},
  httpMethod: 'GET',
  httpURL: '',
  httpTimeoutMs: 15000,
  httpHeadersText: '{}',
  httpQueryText: '{}',
  httpBodyType: 'json',
  httpBodyText: '{}',
  httpResultPath: '',
  httpResultKey: 'httpResult',
  scriptRunner: 'auto',
  scriptTimeoutMs: 15000,
  scriptOutputType: 'auto',
  scriptContent: '',
  scriptEnvText: '{}',
  scriptWorkDir: '',
  scriptResultPath: '',
  scriptResultKey: 'scriptResult'
})

const buildDefaultEdgeDialogData = () => ({
  edgeId: '',
  sourceId: '',
  targetId: '',
  sourceShape: '',
  sourceTitle: '',
  title: '',
  description: '',
  logic: '',
  expression: ''
})

const nodeData = ref(buildDefaultNodeData())
const edgeData = ref(buildDefaultEdgeDialogData())
const drawerType = ref('node')

const rejectTargetOptions = computed(() => {
  if (!graphRef.value || nodeData.value.shape !== 'event-node') return []
  const nodes = (graphRef.value.getNodes?.() || []).map((node) => node.toJSON?.() || node)
  const edges = (graphRef.value.getEdges?.() || [])
    .filter((edge) => !isRejectReturnEdge(edge))
    .map((edge) => edge.toJSON?.() || edge)
  return findUpstreamArtificialNodes(nodes, edges, nodeData.value.nodeId)
})

// nodeDecisionRouting 判断当前人工节点的驳回走向是否已交给下游决策节点：
// 唯一后继是决策节点且该决策节点配置了 reject 分支时返回该决策节点。
const nodeDecisionRouting = computed(() => {
  if (!graphRef.value || nodeData.value.shape !== 'event-node') return null
  const edges = (graphRef.value.getEdges?.() || [])
    .filter((edge) => !isRejectReturnEdge(edge))
    .map((edge) => edge.toJSON?.() || edge)
  const outgoing = edges.filter((edge) => (
    `${edge.source?.cell || ''}` === `${nodeData.value.nodeId || ''}`
  ))
  if (outgoing.length !== 1) return null
  const decisionID = `${outgoing[0].target?.cell || ''}`
  const decision = (graphRef.value.getNodes?.() || [])
    .map((node) => node.toJSON?.() || node)
    .find((node) => `${node.id || ''}` === decisionID && node.shape === 'decision-node')
  if (!decision) return null
  const hasRejectBranch = edges.some((edge) => (
    `${edge.source?.cell || ''}` === decisionID
    && `${edge.data?.logic || ''}`.trim().toLowerCase() === 'reject'
  ))
  return hasRejectBranch
    ? { id: decisionID, title: decision.data?.title || decisionID }
    : null
})

const formModeMeta = computed(() => {
  if (nodeData.value.formSchemaMode === 'customform') {
    return {
      type: 'success',
      title: '最终来源：表单中心（已发布版本）',
      description: '运行时使用下方选择的表单版本；可视化配置和高级 JSON 不会参与本节点运行。'
    }
  }
  if (nodeData.value.formSchemaMode === 'json') {
    return {
      type: 'warning',
      title: '最终来源：高级 JSON 模式',
      description: '运行时使用下方 JSON 内容；表单中心和可视化配置不会参与本节点运行。'
    }
  }
  return {
    type: 'info',
    title: '最终来源：可视化配置',
    description: '运行时使用下方字段配置生成的节点表单。'
  }
})

const handleFormSchemaModeChange = (mode) => {
  if (mode === 'customform') {
    nodeData.value.formSchemaText = ''
    loadCustomFormPreview(nodeData.value.formRef)
    return
  }
  resetCustomFormPreview()
}

const openStartFormNode = async () => {
  const startNode = graphRef.value?.getCellById(nodeData.value.nodeId)
  const outgoing = graphRef.value?.getOutgoingEdges(startNode) || []
  if (outgoing.length !== 1) {
    ElMessage.warning('开始节点需要且只能连接一个后继节点')
    return
  }
  const targetID = outgoing[0].getTargetCellId?.() || ''
  const targetNode = targetID ? graphRef.value.getCellById(targetID) : null
  if (!targetNode || targetNode.shape !== 'event-node') {
    ElMessage.warning('开始节点的直接后继必须是人工节点，才能定义发起表单与变量')
    return
  }
  await cellDoubleClick({ cell: targetNode })
}

const httpBodyPlaceholder = computed(() => {
  return nodeData.value.httpBodyType === 'json'
    ? '如 {"name":"{{userName}}"}'
    : '如 hello {{userName}}'
})

const cellDoubleClick = async (e) => {
  const cell = e?.cell
  if (!cell) {
    return
  }

  if (cell.shape === 'edge') {
    if (isRejectReturnEdge(cell)) return
    const sourceId = cell.getSourceCellId?.() || ''
    const targetId = cell.getTargetCellId?.() || ''
    const sourceCell = sourceId ? graphRef.value.getCellById(sourceId) : null
    const sourceData = sourceCell?.getData?.() || {}
    const edge = cell.getData() || {}
    drawerType.value = 'edge'
    edgeData.value = {
      ...buildDefaultEdgeDialogData(),
      ...edge,
      edgeId: cell.id,
      sourceId,
      targetId,
      sourceShape: sourceCell?.shape || '',
      sourceTitle: sourceData?.title || sourceId
    }
    resetConditionFieldContext()
    drawerVisible.value = true
    if (sourceCell?.shape === 'decision-node') {
      await loadConditionFieldContext(sourceId)
    }
    window.getSelection().removeAllRanges()
    return
  }

  const node = cell
  const data = node.getData() || {}
  let assignee = []
  if (Array.isArray(data.assignee)) {
    assignee = data.assignee
  }
  // 办理人来源：优先用 assigneeScope；老数据无此字段时退化为 {type:user, ids:assignee}
  let assigneeScope = data.assigneeScope
  if (!assigneeScope || typeof assigneeScope !== 'object' || !assigneeScope.type) {
    assigneeScope = { type: 'user', ids: [...assignee] }
  }
  let ccScope = data.ccScope
  if (!ccScope || typeof ccScope !== 'object' || !ccScope.type) {
    ccScope = { type: 'user', ids: [] }
  }
  let formSchemaText = ''
  const formSchema = normalizeFormSchema(data.formSchema)
  const formRef = normalizeObject(data.formRef)
  const formFields = schemaToFormFields(formSchema)
  let formSchemaMode = 'designer'
  if (formRef.source === 'customform' && formRef.formID && formRef.versionID) {
    formSchemaMode = 'customform'
    await loadPublishedForms()
    if (!publishedForms.value.some(item => item.ID === formRef.formID && item.currentVersionID === formRef.versionID)) {
      publishedForms.value.push({
        ID: formRef.formID,
        name: `表单 #${formRef.formID}`,
        code: '已固定版本',
        currentVersionID: formRef.versionID,
        currentVersionNumber: formRef.version
      })
    }
    await loadCustomFormPreview(formRef)
  } else if (Object.keys(formSchema).length > 0 && formFields.length === 0) {
    formSchemaMode = 'json'
    resetCustomFormPreview()
  } else {
    resetCustomFormPreview()
  }
  if (formSchemaMode !== 'customform' && formSchema && Object.keys(formSchema).length > 0) {
    formSchemaText = JSON.stringify(formSchema, null, 2)
  }
  const httpConfig = normalizeObject(data.httpConfig)
  const scriptConfig = normalizeObject(data.scriptConfig)
  const httpBodyTypeRaw = `${httpConfig.bodyType ?? 'json'}`.toLowerCase()
  const httpBodyType = ['none', 'text', 'json'].includes(httpBodyTypeRaw) ? httpBodyTypeRaw : 'json'
  let httpBodyText = '{}'
  if (httpBodyType === 'none') {
    httpBodyText = ''
  } else if (httpBodyType === 'text') {
    httpBodyText = `${httpConfig.body ?? ''}`
  } else {
    httpBodyText = toPrettyJSONText(httpConfig.body ?? {}, '{}')
  }

  drawerType.value = 'node'
  nodeData.value = {
    ...buildDefaultNodeData(),
    ...data,
    nodeId: node.id,
    shape: node.shape,
    assigneeMode: `${data.assigneeMode ?? 'fixed'}`,
    assignee,
    assigneeScope,
    ccScope,
    formSchemaText,
    formSchemaMode,
    formFields,
    customFormKey: formRef.formID && formRef.versionID ? `${formRef.formID}:${formRef.versionID}` : '',
    formRef,
    httpMethod: `${httpConfig.method ?? 'GET'}`.toUpperCase(),
    httpURL: `${httpConfig.url ?? ''}`,
    httpTimeoutMs: Number(httpConfig.timeoutMs || 15000),
    httpHeadersText: toPrettyJSONText(httpConfig.headers ?? {}, '{}'),
    httpQueryText: toPrettyJSONText(httpConfig.query ?? {}, '{}'),
    httpBodyType,
    httpBodyText,
    httpResultPath: `${httpConfig.resultPath ?? ''}`,
    httpResultKey: `${httpConfig.resultKey ?? 'httpResult'}`,
    scriptRunner: `${scriptConfig.runner ?? 'auto'}`,
    scriptTimeoutMs: Number(scriptConfig.timeoutMs || 15000),
    scriptOutputType: `${scriptConfig.outputType ?? 'auto'}`,
    scriptContent: `${scriptConfig.script ?? ''}`,
    scriptEnvText: toPrettyJSONText(scriptConfig.env ?? {}, '{}'),
    scriptWorkDir: `${scriptConfig.workDir ?? ''}`,
    scriptResultPath: `${scriptConfig.resultPath ?? ''}`,
    scriptResultKey: `${scriptConfig.resultKey ?? 'scriptResult'}`
  }
  drawerVisible.value = true
  // 清除所有的文本选择
  window.getSelection().removeAllRanges()
}

const closeDialog = () => {
  drawerVisible.value = false
  drawerType.value = 'node'
  nodeData.value = buildDefaultNodeData()
  edgeData.value = buildDefaultEdgeDialogData()
  resetConditionFieldContext()
  resetCustomFormPreview()
}

const enterDialog = () => {
  if (drawerType.value === 'edge') {
    const edge = graphRef.value.getCellById(edgeData.value.edgeId)
    if (!edge) {
      drawerVisible.value = false
      return
    }
    edge.setData({
      ...edge.getData(),
      title: edgeData.value.title,
      description: edgeData.value.description,
      logic: edgeData.value.logic,
      expression: edgeData.value.expression
    })
    syncEdgeLabel(edge)
    drawerVisible.value = false
    return
  }
  const rejectPolicyApplies = nodeData.value.assigneeMode !== 'initiator' && !nodeDecisionRouting.value
  if (nodeData.value.shape === 'event-node' && rejectPolicyApplies && nodeData.value.rejectPolicy === 'to_node') {
    const targetNodeID = `${nodeData.value.rejectTargetNodeId || ''}`.trim()
    if (!targetNodeID || !rejectTargetOptions.value.some((node) => `${node.id}` === targetNodeID)) {
      ElMessage.error('请选择当前节点的上游人工节点作为驳回目标')
      return
    }
  }

  let formSchema = {}
  let formRef = {}
  let httpConfig = {}
  let scriptConfig = {}
  if (nodeData.value.shape === 'event-node') {
    if (nodeData.value.formSchemaMode === 'customform') {
      formRef = normalizeObject(nodeData.value.formRef)
      if (!formRef.formID || !formRef.versionID) {
        ElMessage.error('请选择已发布的自定义表单')
        return
      }
    } else if (nodeData.value.formSchemaMode === 'designer') {
      const { schema, error } = buildSchemaFromFormFields(nodeData.value.formFields || [])
      if (error) {
        ElMessage.error(error)
        return
      }
      formSchema = schema || {}
      nodeData.value.formSchemaText = JSON.stringify(formSchema, null, 2)
    } else if (nodeData.value.formSchemaText?.trim()) {
      try {
        formSchema = JSON.parse(nodeData.value.formSchemaText)
      } catch (e) {
        ElMessage.error('节点表单JSON格式错误')
        return
      }
    }
  }
  if (nodeData.value.shape === 'http-node') {
    const method = `${nodeData.value.httpMethod ?? 'GET'}`.toUpperCase().trim() || 'GET'
    const url = `${nodeData.value.httpURL ?? ''}`.trim()
    if (!url) {
      ElMessage.error('HTTP节点URL不能为空')
      return
    }
    const { data: headers, error: headersError } = parseObjectText(nodeData.value.httpHeadersText, 'HTTP Headers')
    if (headersError) {
      ElMessage.error(headersError)
      return
    }
    const { data: query, error: queryError } = parseObjectText(nodeData.value.httpQueryText, 'HTTP Query')
    if (queryError) {
      ElMessage.error(queryError)
      return
    }
    const bodyType = `${nodeData.value.httpBodyType ?? 'json'}`.toLowerCase()
    let body = null
    if (bodyType === 'text') {
      body = `${nodeData.value.httpBodyText ?? ''}`
    } else if (bodyType === 'json') {
      const { data: parsedBody, error: bodyError } = parseJSONText(nodeData.value.httpBodyText, 'HTTP Body')
      if (bodyError) {
        ElMessage.error(bodyError)
        return
      }
      body = parsedBody
    }
    const timeoutMs = Number(nodeData.value.httpTimeoutMs)
    httpConfig = {
      method,
      url,
      headers,
      query,
      bodyType,
      body,
      timeoutMs: Number.isFinite(timeoutMs) && timeoutMs > 0 ? timeoutMs : 15000,
      resultPath: `${nodeData.value.httpResultPath ?? ''}`.trim(),
      resultKey: `${nodeData.value.httpResultKey ?? 'httpResult'}`.trim() || 'httpResult'
    }
  }
  if (nodeData.value.shape === 'script-node') {
    const script = `${nodeData.value.scriptContent ?? ''}`
    if (!script.trim()) {
      ElMessage.error('脚本内容不能为空')
      return
    }
    const { data: env, error: envError } = parseObjectText(nodeData.value.scriptEnvText, '脚本环境变量')
    if (envError) {
      ElMessage.error(envError)
      return
    }
    const timeoutMs = Number(nodeData.value.scriptTimeoutMs)
    scriptConfig = {
      runner: `${nodeData.value.scriptRunner ?? 'auto'}`.trim() || 'auto',
      script,
      timeoutMs: Number.isFinite(timeoutMs) && timeoutMs > 0 ? timeoutMs : 15000,
      outputType: `${nodeData.value.scriptOutputType ?? 'auto'}`.trim() || 'auto',
      env,
      workDir: `${nodeData.value.scriptWorkDir ?? ''}`.trim(),
      resultPath: `${nodeData.value.scriptResultPath ?? ''}`.trim(),
      resultKey: `${nodeData.value.scriptResultKey ?? 'scriptResult'}`.trim() || 'scriptResult'
    }
  }
  const node = graphRef.value.getCellById(nodeData.value.nodeId)
  if (!node) {
    drawerVisible.value = false
    return
  }
  const oldData = node.getData() || {}
  // 办理人来源：assigneeScope 优先；user 类型时同步回写 assignee 字段，兼容老前端/老数据读取
  const scope = nodeData.value.assigneeScope || { type: 'user', ids: [] }
  const assigneeValue = scope.type === 'user' ? (scope.ids || []) : []
  node.setData({
    ...oldData,
    title: nodeData.value.title,
    description: nodeData.value.description,
    assigneeMode: nodeData.value.assigneeMode,
    assignee: assigneeValue,
    assigneeScope: scope,
    allowRollback: nodeData.value.allowRollback,
    signMode: nodeData.value.signMode,
    requiredCount: nodeData.value.signMode === 'ratio' ? nodeData.value.requiredCount : 0,
    rejectMode: nodeData.value.rejectMode,
    rejectPolicy: nodeData.value.rejectPolicy,
    rejectTargetNodeId: nodeData.value.rejectPolicy === 'to_node'
      ? `${nodeData.value.rejectTargetNodeId || ''}`.trim()
      : '',
    timeoutMinutes: nodeData.value.timeoutMinutes,
    ccScope: normalizeCcScopeForSave(nodeData.value.ccScope),
    ccCanComment: nodeData.value.ccCanComment,
    allowAddSign: nodeData.value.allowAddSign,
    allowTransfer: nodeData.value.allowTransfer,
    formSchema: nodeData.value.shape === 'event-node' ? formSchema : (oldData.formSchema || {}),
    formRef: nodeData.value.shape === 'event-node' ? formRef : (oldData.formRef || {}),
    httpConfig: nodeData.value.shape === 'http-node' ? httpConfig : (oldData.httpConfig || {}),
    scriptConfig: nodeData.value.shape === 'script-node' ? scriptConfig : (oldData.scriptConfig || {})
  })
  syncRejectReturnEdges(graphRef.value)
  drawerVisible.value = false
}

const exportSVG = () => {
  graphRef.value.exportSVG()
}

const exportPNG = () => {
  graphRef.value.exportPNG()
}

const exportJPG = () => {
  graphRef.value.exportJPEG()
}


onMounted(()=>{
  const graph = new Graph({
    container: graphContainerRef.value,
    grid: true,
    mousewheel: {
      enabled: true,
      zoomAtMousePosition: true,
      modifiers: 'ctrl',
      minScale: 0.5,
      maxScale: 3,
    },
      connecting: {
      router: 'manhattan',
      connector: {
        name: 'rounded',
        args: {
          radius: 8,
        },
      },
      anchor: 'center',
      connectionPoint: 'anchor',
      allowBlank: false,
      snap: {
        radius: 20,
      },
      createEdge() {
        const data = buildDefaultEdgeData()
        return new Shape.Edge({
          ...buildDefaultEdgeStyle(data),
          data
        })
      },
      validateConnection({ sourceCell, targetCell, targetMagnet, edge }) {
        if (!sourceCell || !targetCell || !targetMagnet || sourceCell.id === targetCell.id) {
          return false
        }
        if (endNodeShapes.has(sourceCell.shape) || targetCell.shape === 'start-node') {
          return false
        }
        if (!branchingNodeShapes.has(sourceCell.shape)) {
          const outgoingEdges = (graph.getOutgoingEdges(sourceCell.id) || [])
            .filter((outgoingEdge) => outgoingEdge.id !== edge?.id && !isRejectReturnEdge(outgoingEdge))
          if (outgoingEdges.length > 0) {
            return false
          }
        }
        return true
      },
    },
  })

  graphRef.value = graph

  const stencil = new Stencil({
    title: '节点',
    target: graph,
    stencilGraphWidth: 220,
    stencilGraphHeight: 320,
    groups: [
      {
        title: '节点',
        name: 'node',
      },
      {
        title: "逻辑控制",
        name: 'ctrl',
      }
    ],
    layoutOptions: {
      columns: 2,
      columnWidth: 104,
      rowHeight: 92,
    },
  })

  // #region 使用插件
  graph
      .use(
          new Selection({
            rubberband: true,
            showNodeSelectionBox: true,
            showEdgeSelectionBox: true,
          }),
      )
      .use(new Snapline())
      .use(new Keyboard())
      .use(new Clipboard())
      .use(new History())
      .use(new Export())
// #endregion
  stencilRef.value.appendChild(stencil.container)



  // #region 快捷键与事件
  RegisterEvent(graph,graphContainerRef,{
    'cell:dblclick':cellDoubleClick,
    'copy':copy,
    'cut':cut,
    'paste':paste,
    'selectAll':selectAll,
    'undo':undo,
    'redo':redo,
    'delete':del
  })
// #endregion

  // #region 初始化图形
  RegisterNodes(graph, stencil)

  // graph.fromJSON(obj); 给与默认属性

  getGraph()

})

</script>

<style lang="scss">
.x6-widget-stencil-content{
  @apply bg-white;
}
.x6-widget-stencil-group-content {
  @apply px-2 pb-3;
}
.kma-flow-tool-bar{
  @apply flex flex-wrap gap-1;
  span{
    @apply border border-solid px-2 py-1 rounded cursor-pointer text-sm flex items-center leading-3;
  }
}

@keyframes ant-line {
  to {
    stroke-dashoffset: -1000
  }
}
</style>
