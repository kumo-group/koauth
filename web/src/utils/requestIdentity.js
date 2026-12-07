/** JWT 解码只用于关联请求与会话，不验证签名，也不参与授权决策。 */
const tokenIdentity = (token) => {
  try {
    const parts = String(token || '').split('.')
    if (parts.length !== 3) return null
    const encoded = parts[1].replace(/-/g, '+').replace(/_/g, '/')
    const bytes = Uint8Array.from(atob(encoded.padEnd(Math.ceil(encoded.length / 4) * 4, '=')), (char) => char.charCodeAt(0))
    const claims = JSON.parse(new TextDecoder().decode(bytes))
    const userId = claims.ID ?? claims.id ?? claims.userId
    const authorityId = claims.AuthorityId ?? claims.authorityId
    const userType = claims.UserType ?? claims.userType
    if (!Number.isSafeInteger(Number(userId)) || Number(userId) <= 0 ||
      !Number.isSafeInteger(Number(authorityId)) || Number(authorityId) <= 0 ||
      userType === undefined || userType === null) return null
    return [String(Number(userId)), String(Number(authorityId)), String(userType)].join(':')
  } catch {
    return null
  }
}

export const captureRequestIdentity = (state) => ({
  token: String(state.token || ''),
  identity: tokenIdentity(state.token)
})

export const isCurrentRequestIdentity = (snapshot, state) => {
  if (!snapshot) return true
  const current = captureRequestIdentity(state)
  if (snapshot.identity && current.identity) return snapshot.identity === current.identity
  // 无法识别的凭证采用原 token 一致校验，不能凭用户资料猜测续签身份。
  return snapshot.token === current.token
}

export const staleRequestIdentityError = () => {
  const error = new Error('请求所属会话已变化')
  error.staleIdentity = true
  return error
}

export const assertCurrentRequestIdentity = (snapshot, state) => {
  if (!isCurrentRequestIdentity(snapshot, state)) throw staleRequestIdentityError()
}
