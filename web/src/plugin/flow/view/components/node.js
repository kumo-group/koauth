import { register } from '@antv/x6-vue-shape'

import start from '@/plugin/flow/view/components/nodes/start.vue'
import endSuccess from '@/plugin/flow/view/components/nodes/endSuccess.vue'
import endFail from '@/plugin/flow/view/components/nodes/endFail.vue'
import event from '@/plugin/flow/view/components/nodes/event.vue'
import http from '@/plugin/flow/view/components/nodes/http.vue'
import script from '@/plugin/flow/view/components/nodes/script.vue'
import decision from '@/plugin/flow/view/components/nodes/decision.vue'
// import auto from '@/plugin/flow/view/components/nodes/auto.vue'
import parallel from '@/plugin/flow/view/components/nodes/parallel.vue'
import merge from '@/plugin/flow/view/components/nodes/merge.vue'

const createNodeBaseData = () => ({
    title: '',
    decision: '',
    logic: '',
    assigneeMode: 'start',
    assignee: [],
    allowRollback: true,
    formSchema: {},
    formRef: {},
    httpConfig: {},
    scriptConfig: {}
})

const ports = {
    groups: {
        top: {
            position: 'top',
            attrs: {
                circle: {
                    r: 4,
                    magnet: true,
                    stroke: '#5F95FF',
                    strokeWidth: 1,
                    fill: '#fff',
                    style: {
                        visibility: 'hidden',
                    },
                },
            },
        },
        right: {
            position: 'right',
            attrs: {
                circle: {
                    r: 4,
                    magnet: true,
                    stroke: '#5F95FF',
                    strokeWidth: 1,
                    fill: '#fff',
                    style: {
                        visibility: 'hidden',
                    },
                },
            },
        },
        bottom: {
            position: 'bottom',
            attrs: {
                circle: {
                    r: 4,
                    magnet: true,
                    stroke: '#5F95FF',
                    strokeWidth: 1,
                    fill: '#fff',
                    style: {
                        visibility: 'hidden',
                    },
                },
            },
        },
        left: {
            position: 'left',
            attrs: {
                circle: {
                    r: 4,
                    magnet: true,
                    stroke: '#5F95FF',
                    strokeWidth: 1,
                    fill: '#fff',
                    style: {
                        visibility: 'hidden',
                    },
                },
            },
        },
    },
    items: [
        {
            group: 'top',
        },
        {
            group: 'right',
        },
        {
            group: 'bottom',
        },
        {
            group: 'left',
        },
    ],
}

register({
    shape: 'start-node',
    width: 56,
    height: 56,
    component: start,
    data: createNodeBaseData(),
    ports
})

register({
    shape: 'end-node',
    width: 56,
    height: 56,
    component: endSuccess,
    data: createNodeBaseData(),
    ports
})

register({
    shape: 'end-success-node',
    width: 56,
    height: 56,
    component: endSuccess,
    data: createNodeBaseData(),
    ports
})

register({
    shape: 'end-fail-node',
    width: 56,
    height: 56,
    component: endFail,
    data: createNodeBaseData(),
    ports
})

register({
    shape: 'event-node',
    width: 80,
    height: 56,
    component: event,
    data: createNodeBaseData(),
    ports
})

register({
    shape: 'http-node',
    width: 80,
    height: 56,
    component: http,
    data: createNodeBaseData(),
    ports
})

register({
    shape: 'script-node',
    width: 80,
    height: 56,
    component: script,
    data: createNodeBaseData(),
    ports
})


// register({
//     shape: 'auto-node',
//     width: 66,
//     height: 36,
//     data:nodeBaseData,
//     component: auto,
//     ports
// })

register({
    shape: 'decision-node',
    width: 56,
    height: 56,
    data: createNodeBaseData(),
    component: decision,
    ports:ports
})

register({
    shape: 'parallel-node',
    width: 56,
    height: 56,
    data: createNodeBaseData(),
    component: parallel,
    ports:ports
})


register({
    shape: 'merge-node',
    width: 56,
    height: 56,
    data: createNodeBaseData(),
    component: merge,
    ports:ports
})


export const RegisterNodes = (graph,stencil) => {
    const decision = graph.createNode({
        shape: 'decision-node',
        data: {
            ...createNodeBaseData(),
            name: 'decision'
        },
        label: '决策',
    })

    const parallel = graph.createNode({
        shape: 'parallel-node',
        data: {
            ...createNodeBaseData(),
            name: 'parallel'
        },
        label: '并行',
    })

    const marge = graph.createNode({
        shape: 'merge-node',
        data: {
            ...createNodeBaseData(),
            name: 'merge'
        },
        label: '合并',
    })

    const fun = graph.createNode({
        shape: 'event-node',
        label: '事件',
        data: {
            ...createNodeBaseData(),
            name: 'fun',
        },
    })

    const httpNode = graph.createNode({
        shape: 'http-node',
        label: 'HTTP请求',
        data: {
            ...createNodeBaseData(),
            name: 'http',
        },
    })

    const scriptNode = graph.createNode({
        shape: 'script-node',
        label: '脚本节点',
        data: {
            ...createNodeBaseData(),
            name: 'script',
        },
    })
    const endSuccessNode = graph.createNode({
        shape: 'end-success-node',
        data: {
            ...createNodeBaseData(),
            name: 'end_success',
        },
        label: '成功结束',
    })

    const endFailNode = graph.createNode({
        shape: 'end-fail-node',
        data: {
            ...createNodeBaseData(),
            name: 'end_fail',
        },
        label: '失败结束',
    })


    // const auto = graph.createNode({
    //     shape: 'auto-node',
    //     data:{
    //         name: 'dataSource'
    //     },
    //     attrs: {
    //         body: {
    //             refPoints: '10,0 40,0 30,20 0,20',
    //         },
    //     },
    //     label: '自动',
    // })


    const start = graph.createNode({
        shape: 'start-node',
        label: '开始',
        data:{
            ...createNodeBaseData(),
            name: 'start'
        },
    })

    stencil.load([start, fun, httpNode, scriptNode, endSuccessNode, endFailNode], 'node')
    stencil.load([decision,parallel,marge], 'ctrl')

}
