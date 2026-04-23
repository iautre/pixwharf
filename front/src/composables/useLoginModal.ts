import { ref } from 'vue'

export const showLoginModal = ref(false)

// 登录成功后要执行的回调队列（每个 callback 拿到新 token）
const waitQueue: Array<(token: string) => void> = []

/**
 * 触发登录弹层，返回 Promise，登录成功后 resolve 新 token
 */
export function requireLogin(): Promise<string> {
  showLoginModal.value = true
  return new Promise((resolve) => {
    waitQueue.push(resolve)
  })
}

/**
 * 登录成功后调用，通知所有等待的请求继续
 */
export function notifyLoginSuccess(token: string) {
  showLoginModal.value = false
  waitQueue.splice(0).forEach((cb) => cb(token))
}
