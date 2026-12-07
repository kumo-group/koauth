const createField = (key, label, type, required = false, extra = {}) => ({
  key,
  label,
  type,
  required,
  placeholder: '',
  defaultValue: '',
  ...extra
})

const createNodeData = (name, title, patch = {}) => ({
  name,
  title,
  description: '',
  assigneeMode: 'start',
  assignee: [],
  assigneeScope: {
    type: 'user',
    ids: []
  },
  allowRollback: true,
  formSchema: {},
  formRef: {},
  httpConfig: {},
  scriptConfig: {},
  ...patch
})

const approvalTemplate = {
  key: 'approval',
  name: '审批流模板',
  description: '申请人提交，审批人处理后按同意或驳回结束。',
  nodes: [
    {
      key: 'start',
      shape: 'start-node',
      x: 40,
      y: 220,
      label: '开始',
      data: createNodeData('start', '开始', {
        allowRollback: false
      })
    },
    {
      key: 'apply',
      shape: 'event-node',
      x: 190,
      y: 220,
      label: '提交申请',
      data: createNodeData('approval_apply', '提交申请', {
        description: '申请人填写并提交申请信息',
        assigneeMode: 'initiator',
        allowRollback: false,
        formSchema: {
          fields: [
            createField('title', '申请标题', 'text', true, {
              placeholder: '请输入申请标题'
            }),
            createField('reason', '申请说明', 'textarea', true, {
              placeholder: '请输入申请原因和详细说明'
            })
          ]
        }
      })
    },
    {
      key: 'approve',
      shape: 'event-node',
      x: 380,
      y: 220,
      label: '审批',
      data: createNodeData('approval_review', '审批', {
        description: '审批人核对申请并选择审批结果',
        formSchema: {
          fields: [
            createField('approvalComment', '审批意见', 'textarea', false, {
              placeholder: '请输入审批意见'
            })
          ]
        }
      })
    },
    {
      key: 'decision',
      shape: 'decision-node',
      x: 570,
      y: 216,
      label: '审批结果',
      data: createNodeData('approval_decision', '审批结果', {
        allowRollback: false
      })
    },
    {
      key: 'approved',
      shape: 'end-success-node',
      x: 780,
      y: 130,
      label: '审批通过',
      data: createNodeData('approval_success', '审批通过', {
        allowRollback: false
      })
    },
    {
      key: 'rejected',
      shape: 'end-fail-node',
      x: 780,
      y: 310,
      label: '审批驳回',
      data: createNodeData('approval_rejected', '审批驳回', {
        allowRollback: false
      })
    }
  ],
  edges: [
    { source: 'start', target: 'apply' },
    { source: 'apply', target: 'approve' },
    { source: 'approve', target: 'decision' },
    {
      source: 'decision',
      target: 'approved',
      title: '同意',
      logic: 'approve'
    },
    {
      source: 'decision',
      target: 'rejected',
      title: '驳回',
      logic: 'reject'
    }
  ]
}

const workOrderTemplate = {
  key: 'work-order',
  name: '工单流模板',
  description: '工单登记后依次受理、处理和验收，验收不通过时进入返工。',
  nodes: [
    {
      key: 'start',
      shape: 'start-node',
      x: 20,
      y: 220,
      label: '开始',
      data: createNodeData('start', '开始', {
        allowRollback: false
      })
    },
    {
      key: 'register',
      shape: 'event-node',
      x: 150,
      y: 220,
      label: '工单登记',
      data: createNodeData('work_order_register', '工单登记', {
        description: '发起人填写工单基本信息',
        assigneeMode: 'initiator',
        allowRollback: false,
        formSchema: {
          fields: [
            createField('subject', '工单标题', 'text', true, {
              placeholder: '请输入工单标题'
            }),
            createField('description', '问题描述', 'textarea', true, {
              placeholder: '请描述问题现象和期望结果'
            }),
            createField('priority', '优先级', 'select', true, {
              options: [
                { label: '低', value: 'low' },
                { label: '中', value: 'medium' },
                { label: '高', value: 'high' },
                { label: '紧急', value: 'urgent' }
              ]
            })
          ]
        }
      })
    },
    {
      key: 'accept',
      shape: 'event-node',
      x: 310,
      y: 220,
      label: '工单受理',
      data: createNodeData('work_order_accept', '工单受理', {
        description: '受理人确认工单范围和处理计划',
        formSchema: {
          fields: [
            createField('acceptComment', '受理意见', 'textarea', false, {
              placeholder: '请输入受理意见'
            })
          ]
        }
      })
    },
    {
      key: 'handle',
      shape: 'event-node',
      x: 470,
      y: 220,
      label: '工单处理',
      data: createNodeData('work_order_handle', '工单处理', {
        description: '处理人记录解决过程和结果',
        formSchema: {
          fields: [
            createField('resolution', '处理结果', 'textarea', true, {
              placeholder: '请输入处理过程和解决结果'
            })
          ]
        }
      })
    },
    {
      key: 'verify',
      shape: 'event-node',
      x: 630,
      y: 220,
      label: '工单验收',
      data: createNodeData('work_order_verify', '工单验收', {
        description: '发起人确认处理结果是否符合预期',
        assigneeMode: 'initiator',
        formSchema: {
          fields: [
            createField('verifyComment', '验收意见', 'textarea', false, {
              placeholder: '请输入验收意见'
            })
          ]
        }
      })
    },
    {
      key: 'decision',
      shape: 'decision-node',
      x: 790,
      y: 216,
      label: '验收结果',
      data: createNodeData('work_order_decision', '验收结果', {
        allowRollback: false
      })
    },
    {
      key: 'completed',
      shape: 'end-success-node',
      x: 980,
      y: 150,
      label: '工单完成',
      data: createNodeData('work_order_completed', '工单完成', {
        allowRollback: false
      })
    },
    {
      key: 'rework',
      shape: 'event-node',
      x: 630,
      y: 390,
      label: '返工处理',
      data: createNodeData('work_order_rework', '返工处理', {
        description: '处理人根据验收意见进行返工',
        formSchema: {
          fields: [
            createField('reworkResult', '返工结果', 'textarea', true, {
              placeholder: '请输入返工内容和结果'
            })
          ]
        }
      })
    }
  ],
  edges: [
    { source: 'start', target: 'register' },
    { source: 'register', target: 'accept' },
    { source: 'accept', target: 'handle' },
    { source: 'handle', target: 'verify' },
    { source: 'verify', target: 'decision' },
    {
      source: 'decision',
      target: 'completed',
      title: '通过',
      logic: 'approve'
    },
    {
      source: 'decision',
      target: 'rework',
      title: '返工',
      logic: 'rework',
      sourcePort: 'bottom',
      targetPort: 'right'
    },
    {
      source: 'rework',
      target: 'verify',
      sourcePort: 'top',
      targetPort: 'bottom'
    }
  ]
}

const expenseTemplate = {
  key: 'expense',
  name: '费用报销流模板',
  description: '发起人提交报销信息，财务审核后按通过或驳回结束。',
  nodes: [
    {
      key: 'start',
      shape: 'start-node',
      x: 40,
      y: 220,
      label: '开始',
      data: createNodeData('start', '开始', {
        allowRollback: false
      })
    },
    {
      key: 'submit',
      shape: 'event-node',
      x: 210,
      y: 220,
      label: '提交报销',
      data: createNodeData('expense_submit', '提交报销', {
        description: '发起人填写报销金额、类别和票据信息',
        assigneeMode: 'initiator',
        allowRollback: false,
        formSchema: {
          fields: [
            createField('amount', '报销金额', 'number', true, {
              placeholder: '请输入报销金额'
            }),
            createField('category', '费用类别', 'select', true, {
              options: [
                { label: '差旅费', value: 'travel' },
                { label: '办公费', value: 'office' },
                { label: '招待费', value: 'entertainment' },
                { label: '其他', value: 'other' }
              ]
            }),
            createField('description', '费用说明', 'textarea', true, {
              placeholder: '请输入费用用途和说明'
            }),
            createField('invoiceNo', '发票号码', 'text', true, {
              placeholder: '请输入发票号码'
            })
          ]
        }
      })
    },
    {
      key: 'review',
      shape: 'event-node',
      x: 400,
      y: 220,
      label: '财务审核',
      data: createNodeData('expense_review', '财务审核', {
        description: '财务人员核对报销金额、费用类别和发票信息',
        formSchema: {
          fields: [
            createField('reviewComment', '审核意见', 'textarea', false, {
              placeholder: '请输入审核意见'
            })
          ]
        }
      })
    },
    {
      key: 'decision',
      shape: 'decision-node',
      x: 590,
      y: 216,
      label: '审核结果',
      data: createNodeData('expense_decision', '审核结果', {
        allowRollback: false
      })
    },
    {
      key: 'approved',
      shape: 'end-success-node',
      x: 790,
      y: 130,
      label: '报销通过',
      data: createNodeData('expense_approved', '报销通过', {
        allowRollback: false
      })
    },
    {
      key: 'rejected',
      shape: 'end-fail-node',
      x: 790,
      y: 310,
      label: '报销驳回',
      data: createNodeData('expense_rejected', '报销驳回', {
        allowRollback: false
      })
    }
  ],
  edges: [
    { source: 'start', target: 'submit' },
    { source: 'submit', target: 'review' },
    { source: 'review', target: 'decision' },
    {
      source: 'decision',
      target: 'approved',
      title: '通过',
      logic: 'approve'
    },
    {
      source: 'decision',
      target: 'rejected',
      title: '驳回',
      logic: 'reject'
    }
  ]
}

const purchaseTemplate = {
  key: 'purchase',
  name: '采购流程模板',
  description: '申请人提交采购需求，经部门审核后完成采购和到货验收。',
  nodes: [
    {
      key: 'start',
      shape: 'start-node',
      x: 40,
      y: 220,
      label: '开始',
      data: createNodeData('start', '开始', {
        allowRollback: false
      })
    },
    {
      key: 'request',
      shape: 'event-node',
      x: 210,
      y: 220,
      label: '采购申请',
      data: createNodeData('purchase_request', '采购申请', {
        description: '申请人填写采购物品、预算和需求原因',
        assigneeMode: 'initiator',
        allowRollback: false,
        formSchema: {
          fields: [
            createField('itemName', '采购物品', 'text', true, {
              placeholder: '请输入物品或服务名称'
            }),
            createField('quantity', '采购数量', 'number', true, {
              placeholder: '请输入采购数量'
            }),
            createField('estimatedAmount', '预计金额', 'number', true, {
              placeholder: '请输入预计采购金额'
            }),
            createField('reason', '采购原因', 'textarea', true, {
              placeholder: '请输入采购用途和原因'
            }),
            createField('neededBy', '期望到货日期', 'date', true)
          ]
        }
      })
    },
    {
      key: 'review',
      shape: 'event-node',
      x: 400,
      y: 220,
      label: '部门审核',
      data: createNodeData('purchase_review', '部门审核', {
        description: '部门负责人核对采购需求和预算',
        formSchema: {
          fields: [
            createField('reviewComment', '审核意见', 'textarea', false, {
              placeholder: '请输入审核意见'
            })
          ]
        }
      })
    },
    {
      key: 'decision',
      shape: 'decision-node',
      x: 590,
      y: 216,
      label: '审核结果',
      data: createNodeData('purchase_decision', '审核结果', {
        allowRollback: false
      })
    },
    {
      key: 'execute',
      shape: 'event-node',
      x: 780,
      y: 130,
      label: '采购执行',
      data: createNodeData('purchase_execute', '采购执行', {
        description: '采购人员联系供应商并记录采购订单信息',
        formSchema: {
          fields: [
            createField('supplier', '供应商', 'text', true, {
              placeholder: '请输入供应商名称'
            }),
            createField('orderNo', '采购订单号', 'text', true, {
              placeholder: '请输入采购订单号'
            }),
            createField('actualAmount', '实际金额', 'number', true, {
              placeholder: '请输入实际采购金额'
            })
          ]
        }
      })
    },
    {
      key: 'accept',
      shape: 'event-node',
      x: 970,
      y: 130,
      label: '到货验收',
      data: createNodeData('purchase_accept', '到货验收', {
        description: '申请人确认物品数量和质量是否符合需求',
        assigneeMode: 'initiator',
        formSchema: {
          fields: [
            createField('receivedQuantity', '实际到货数量', 'number', true, {
              placeholder: '请输入实际到货数量'
            }),
            createField('acceptComment', '验收意见', 'textarea', false, {
              placeholder: '请输入验收意见'
            })
          ]
        }
      })
    },
    {
      key: 'completed',
      shape: 'end-success-node',
      x: 1160,
      y: 130,
      label: '采购完成',
      data: createNodeData('purchase_completed', '采购完成', {
        allowRollback: false
      })
    },
    {
      key: 'rejected',
      shape: 'end-fail-node',
      x: 780,
      y: 330,
      label: '申请驳回',
      data: createNodeData('purchase_rejected', '申请驳回', {
        allowRollback: false
      })
    }
  ],
  edges: [
    { source: 'start', target: 'request' },
    { source: 'request', target: 'review' },
    { source: 'review', target: 'decision' },
    {
      source: 'decision',
      target: 'execute',
      title: '通过',
      logic: 'approve'
    },
    { source: 'execute', target: 'accept' },
    { source: 'accept', target: 'completed' },
    {
      source: 'decision',
      target: 'rejected',
      title: '驳回',
      logic: 'reject'
    }
  ]
}

const onboardingTemplate = {
  key: 'onboarding',
  name: '员工入职流程模板',
  description: '提交员工入职信息，经 HR 审核后办理入职手续并完成入职。',
  nodes: [
    {
      key: 'start',
      shape: 'start-node',
      x: 40,
      y: 220,
      label: '开始',
      data: createNodeData('start', '开始', {
        allowRollback: false
      })
    },
    {
      key: 'request',
      shape: 'event-node',
      x: 210,
      y: 220,
      label: '入职信息',
      data: createNodeData('onboarding_request', '入职信息', {
        description: '发起人填写员工基本信息和预计入职日期',
        assigneeMode: 'initiator',
        allowRollback: false,
        formSchema: {
          fields: [
            createField('employeeName', '员工姓名', 'text', true, {
              placeholder: '请输入员工姓名'
            }),
            createField('department', '入职部门', 'select', true, {
              options: [
                { label: '研发部', value: 'engineering' },
                { label: '产品部', value: 'product' },
                { label: '运营部', value: 'operations' },
                { label: '销售部', value: 'sales' },
                { label: '行政部', value: 'administration' },
                { label: '财务部', value: 'finance' }
              ]
            }),
            createField('position', '职位', 'text', true, {
              placeholder: '请输入职位名称'
            }),
            createField('startDate', '预计入职日期', 'date', true),
            createField('employmentType', '用工类型', 'select', true, {
              options: [
                { label: '正式员工', value: 'regular' },
                { label: '试用员工', value: 'probation' },
                { label: '实习生', value: 'intern' },
                { label: '劳务人员', value: 'contractor' }
              ]
            })
          ]
        }
      })
    },
    {
      key: 'review',
      shape: 'event-node',
      x: 400,
      y: 220,
      label: 'HR审核',
      data: createNodeData('onboarding_review', 'HR审核', {
        description: 'HR 核对员工信息、编制和入职日期',
        formSchema: {
          fields: [
            createField('reviewComment', '审核意见', 'textarea', false, {
              placeholder: '请输入审核意见'
            })
          ]
        }
      })
    },
    {
      key: 'decision',
      shape: 'decision-node',
      x: 590,
      y: 216,
      label: '审核结果',
      data: createNodeData('onboarding_decision', '审核结果', {
        allowRollback: false
      })
    },
    {
      key: 'setup',
      shape: 'event-node',
      x: 780,
      y: 130,
      label: '办理入职',
      data: createNodeData('onboarding_setup', '办理入职', {
        description: 'HR 完成员工编号、合同和系统账号等入职手续',
        formSchema: {
          fields: [
            createField('employeeNo', '员工编号', 'text', true, {
              placeholder: '请输入员工编号'
            }),
            createField('onboardingDate', '实际入职日期', 'date', true),
            createField('contractSigned', '合同已签署', 'switch', true),
            createField('accountCreated', '账号已开通', 'switch', false)
          ]
        }
      })
    },
    {
      key: 'completed',
      shape: 'end-success-node',
      x: 970,
      y: 130,
      label: '入职完成',
      data: createNodeData('onboarding_completed', '入职完成', {
        allowRollback: false
      })
    },
    {
      key: 'rejected',
      shape: 'end-fail-node',
      x: 780,
      y: 330,
      label: '入职驳回',
      data: createNodeData('onboarding_rejected', '入职驳回', {
        allowRollback: false
      })
    }
  ],
  edges: [
    { source: 'start', target: 'request' },
    { source: 'request', target: 'review' },
    { source: 'review', target: 'decision' },
    {
      source: 'decision',
      target: 'setup',
      title: '通过',
      logic: 'approve'
    },
    { source: 'setup', target: 'completed' },
    {
      source: 'decision',
      target: 'rejected',
      title: '驳回',
      logic: 'reject'
    }
  ]
}

const templates = [
  approvalTemplate,
  workOrderTemplate,
  expenseTemplate,
  purchaseTemplate,
  onboardingTemplate
]

export const FLOW_GRAPH_TEMPLATE_OPTIONS = templates.map(item => ({
  key: item.key,
  name: item.name,
  description: item.description
}))

export const getFlowGraphTemplate = (key) => {
  const template = templates.find(item => item.key === key)
  return template ? JSON.parse(JSON.stringify(template)) : null
}
