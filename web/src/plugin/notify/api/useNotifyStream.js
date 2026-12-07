import { onBeforeUnmount, onMounted } from 'vue'

/**
 * 订阅站内信实时推送(SSE)。
 *
 * 鉴权走同源 cookie x-token（服务端 utils/claims.go GetToken 支持 cookie 回退），
 * EventSource 不支持自定义 header，因此不能用 Authorization。
 *
 * 推送只做在线加速：消息已经落库，断线期间漏掉的事件由列表接口补齐，
 * 所以这里失败三次就放弃重连，不做无限重试刷请求。
 *
 * @param {{ onMessage?: (payload: object) => void, onRecall?: (payload: object) => void }} handlers
 */
export const useNotifyStream = (handlers = {}) => {
  let source = null
  let failures = 0

  const parse = (event, handler) => {
    if (!handler) return
    try {
      handler(JSON.parse(event.data))
    } catch {
      /* 忽略非法负载 */
    }
  }

  const connect = () => {
    const base = import.meta.env.VITE_BASE_API
    source = new EventSource(`${base}/notify/stream`)
    source.addEventListener('notify:message', (event) =>
      parse(event, handlers.onMessage)
    )
    source.addEventListener('notify:recall', (event) =>
      parse(event, handlers.onRecall)
    )
    source.onopen = () => {
      failures = 0
    }
    source.onerror = () => {
      failures += 1
      if (failures >= 3 && source) {
        source.close()
        source = null
      }
    }
  }

  onMounted(connect)
  onBeforeUnmount(() => {
    if (source) source.close()
  })
}
