export const datasetGuideLocation = Object.freeze({
  name: 'datasetGuide'
})

export const workflowSteps = [
  {
    key: 'basic',
    title: '填写基本信息',
    description: '确定数据集名称、稳定 Code、业务描述和启停状态。Code 发布后由 Dashboard、报表和导出任务长期引用。',
    result: '形成可识别、可稳定引用的数据集草稿'
  },
  {
    key: 'source',
    title: '配置数据来源',
    description: 'Table 类型选择 GORM 连接和数据表；SQL 类型填写当前数据库方言支持的单条只读 SELECT 或 WITH 查询。',
    result: '明确查询所使用的连接、表或只读 SQL'
  },
  {
    key: 'fields',
    title: '定义字段语义',
    description: 'Table 类型可先配置同连接的 LEFT/INNER 关联，再从主表和关联表导入字段；随后配置结果字段、标签、维度或指标角色及查询能力。这里只声明查询能力，不会在字段页执行查询。',
    result: '形成上层组件可以直接理解的字段契约'
  },
  {
    key: 'parameters',
    title: '配置查询参数',
    description: '为 SQL 命名参数设置类型、必填规则、默认值和可选项；参数值始终通过数据库绑定传入。',
    result: '形成安全、可校验的参数输入契约'
  },
  {
    key: 'permissions',
    title: '配置角色权限',
    description: '分别授予角色查看描述和执行查询的权限；非系统身份需要先获得执行权限，才能进入下一步测试草稿。',
    result: '明确哪些角色能够发现、测试和使用数据集'
  },
  {
    key: 'preview',
    title: '执行测试查询',
    description: 'Table 类型可选择明细或聚合查询；聚合时配置维度、指标和计算方式，并通过近似 SQL 理解实际查询。',
    result: '确认数据结构和查询结果符合预期'
  },
  {
    key: 'publish',
    title: '发布数据集',
    description: '发布后生成不可变 Revision，并自动创建下一版草稿。消费者默认读取最新已发布版本，也可固定 Revision。',
    result: '向 Dashboard、报表和导出任务提供稳定版本'
  }
]

export const datasetTypes = [
  {
    type: 'table',
    name: 'Table Dataset',
    bestFor: ['业务明细查询', '同连接多表联查', '维度与指标聚合', '需要 DataScope 的数据'],
    configuration: '选择 GORM 连接和主表，在字段页配置结构化关联、字段来源和字段白名单',
    limitations: ['关联只支持同连接的 LEFT/INNER 等值关联', '只能查询已配置字段', '过滤、排序和聚合必须使用字段契约']
  },
  {
    type: 'sql',
    name: 'SQL Dataset',
    bestFor: ['复杂关联条件', '窗口函数', '数据库原生统计 SQL'],
    configuration: '填写只读 SQL，并配置命名参数和返回字段',
    limitations: ['仅允许单条 SELECT/WITH', '第一阶段不支持外部动态过滤、分页和二次聚合', '仅系统身份或全局数据范围角色可执行']
  }
]

export const capabilityMatrix = [
  {
    type: 'Table',
    detail: true,
    parameters: false,
    pagination: true,
    filter: true,
    sort: true,
    aggregate: true,
    dataScope: true
  },
  {
    type: 'SQL',
    detail: true,
    parameters: true,
    pagination: false,
    filter: false,
    sort: false,
    aggregate: false,
    dataScope: false
  }
]

export const consumerModules = [
  {
    name: 'Dashboard',
    purpose: '绑定维度、指标和过滤参数，驱动图表与指标组件。',
    binding: '保存 datasetCode；需要结果可重现时同时保存 revision。'
  },
  {
    name: 'Report',
    purpose: '生成明细表、分组统计和参数化报表。',
    binding: '先 Describe 获取字段和参数，再按 capabilities 生成 Execute 请求。'
  },
  {
    name: 'Export',
    purpose: '复用相同查询契约生成受权限控制的数据导出。',
    binding: '透传请求 Context，不直接访问来源表或 Dataset 持久化模型。'
  }
]

export const safetyRules = [
  '消费者只能提交 Dataset Code、Revision 和结构化查询条件，不能提交 SQL。',
  '草稿仅供管理员测试，Dashboard、报表和导出只能执行已发布 Revision。',
  '字段、过滤、排序、维度、指标和聚合函数必须来自 Describe 返回的白名单。',
  'SQL Dataset 仅允许单条只读 SELECT/WITH，并通过命名参数绑定输入值。',
  '查询受到角色授权、DataScope、超时、最大返回行数、缓存隔离和审计日志保护。'
]
