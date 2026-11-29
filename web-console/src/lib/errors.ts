// 从 axios 错误中取出后端返回的 error 字段
export function errMsg(err: unknown): string {
  const e = err as { response?: { data?: { error?: string } }; message?: string }
  return e?.response?.data?.error || e?.message || String(err)
}

// 将 "a,b" 形式的策略字符串拆成数组
export function splitPolicies(s?: string): string[] {
  return (s ?? '')
    .split(',')
    .map((p) => p.trim())
    .filter(Boolean)
}
