export type User = { id?: number; username: string; role: string; roles?: string[]; role_ids?: number[]; permissions?: string[] }
let csrf = ''

export function setCsrf(t: string) { csrf = t }
export function getCsrf() { return csrf }

async function req(path: string, opts: RequestInit = {}) {
  const headers = new Headers(opts.headers || {})
  const method = (opts.method || 'GET').toUpperCase()
  if (!headers.has('Content-Type') && opts.body && typeof opts.body === 'string') headers.set('Content-Type', 'application/json')
  if (csrf && method !== 'GET' && method !== 'HEAD') headers.set('X-CSRF-Token', csrf)
  const res = await fetch(path, { ...opts, method, headers, credentials: 'same-origin' })
  const text = await res.text()
  let data: any = null
  try { data = text ? JSON.parse(text) : null } catch { data = text }
  if (!res.ok) {
    const msg = data?.error || (typeof data === 'string' ? data : '请求失败')
    const err: any = new Error(msg); err.status = res.status; err.data = data; throw err
  }
  return data
}

export const api = {
  me: () => req('/api/me'),
  login: (username: string, password: string) => req('/api/login', { method: 'POST', body: JSON.stringify({ username, password }) }),
  logout: () => req('/api/logout', { method: 'POST' }),
  resources: (q = '') => req('/api/resources' + q),
  resource: (id: any) => req(`/api/resources/${id}`),
  createResource: (d: any) => req('/api/resources', { method: 'POST', body: JSON.stringify(d) }),
  updateResource: (id: any, d: any) => req(`/api/resources/${id}`, { method: 'PUT', body: JSON.stringify(d) }),
  deleteResource: (id: any) => req(`/api/resources/${id}`, { method: 'DELETE' }),
  releaseResource: (id: any) => req(`/api/resources/${id}/release`, { method: 'POST' }),
  runAction: (id: any, actionID: string) => req(`/api/resources/${id}/actions/${actionID}`, { method: 'POST' }),
  syncAliyun: (cloudAccountID?: number) => req('/api/sync/aliyun-ecs', { method: 'POST', body: JSON.stringify(cloudAccountID ? { cloud_account_id: cloudAccountID } : {}) }),
  exportUrl: (q: string) => '/api/export' + q,
  importCSV: async (file: File) => {
    const fd = new FormData(); fd.append('file', file)
    const headers: Record<string, string> = {}
    if (csrf) headers['X-CSRF-Token'] = csrf
    const res = await fetch('/api/import', { method: 'POST', body: fd, headers, credentials: 'same-origin' })
    const data = await res.json().catch(() => null)
    if (!res.ok) { const err: any = new Error(data?.error || '导入失败'); err.status = res.status; err.data = data; throw err }
    return data
  },
  tickets: (q = '') => req('/api/tickets' + q),
  ticket: (id: any) => req(`/api/tickets/${id}`),
  createTicket: (d: any) => req('/api/tickets', { method: 'POST', body: JSON.stringify(d) }),
  ticketApprove: (id: any) => req(`/api/tickets/${id}/approve`, { method: 'POST', body: '{}' }),
  ticketReject: (id: any, reason: string) => req(`/api/tickets/${id}/reject`, { method: 'POST', body: JSON.stringify({ reason }) }),
  ticketStart: (id: any) => req(`/api/tickets/${id}/start`, { method: 'POST', body: '{}' }),
  ticketFulfill: (id: any, resource_id?: number) => req(`/api/tickets/${id}/fulfill`, { method: 'POST', body: JSON.stringify({ resource_id }) }),
  ticketCancel: (id: any) => req(`/api/tickets/${id}/cancel`, { method: 'POST', body: '{}' }),
  users: () => req('/api/users'),
  createUser: (d: any) => req('/api/users', { method: 'POST', body: JSON.stringify(d) }),
  updateUser: (id: any, d: any) => req(`/api/users/${id}`, { method: 'PUT', body: JSON.stringify(d) }),
  deleteUser: (id: any) => req(`/api/users/${id}`, { method: 'DELETE' }),
  roles: () => req('/api/roles'),
  createRole: (d: any) => req('/api/roles', { method: 'POST', body: JSON.stringify(d) }),
  updateRole: (id: any, d: any) => req(`/api/roles/${id}`, { method: 'PUT', body: JSON.stringify(d) }),
  deleteRole: (id: any) => req(`/api/roles/${id}`, { method: 'DELETE' }),
  permissions: () => req('/api/permissions'),
  createPermission: (d: any) => req('/api/permissions', { method: 'POST', body: JSON.stringify(d) }),
  updatePermission: (id: any, d: any) => req(`/api/permissions/${id}`, { method: 'PUT', body: JSON.stringify(d) }),
  deletePermission: (id: any) => req(`/api/permissions/${id}`, { method: 'DELETE' }),
  cloudAccounts: () => req('/api/cloud-accounts'),
  createCloudAccount: (d: any) => req('/api/cloud-accounts', { method: 'POST', body: JSON.stringify(d) }),
  updateCloudAccount: (id: any, d: any) => req(`/api/cloud-accounts/${id}`, { method: 'PUT', body: JSON.stringify(d) }),
  deleteCloudAccount: (id: any) => req(`/api/cloud-accounts/${id}`, { method: 'DELETE' }),
  releaseCredentials: () => req('/api/release/credentials'),
  releaseSignRequests: (q='') => req('/api/release/sign-requests' + q),
  releaseSSHCAPubKey: () => req('/api/release/ssh-ca-pubkey'),
  releaseSSHCATrust: (d: any) => req('/api/release/ssh-ca-trust', { method: 'POST', body: JSON.stringify(d) }),
  createReleaseCredential: (d: any) => req('/api/release/credentials', { method: 'POST', body: JSON.stringify(d) }),
  updateReleaseCredential: (id: any, d: any) => req(`/api/release/credentials/${id}`, { method: 'PUT', body: JSON.stringify(d) }),
  deleteReleaseCredential: (id: any) => req(`/api/release/credentials/${id}`, { method: 'DELETE' }),
  releasePlaybooks: () => req('/api/release/playbooks'),
  releasePlaybook: (name: string) => req(`/api/release/playbooks/${encodeURIComponent(name)}`),
  saveReleasePlaybook: (name: string, content: string) => req(`/api/release/playbooks/${encodeURIComponent(name)}`, {method:'PUT', body: JSON.stringify({content})}),
  releaseTasks: () => req('/api/release/tasks'),
  createReleaseTask: (d: any) => req('/api/release/tasks', { method: 'POST', body: JSON.stringify(d) }),
  releaseTask: (id: any) => req(`/api/release/tasks/${id}`),
  updateReleaseTask: (id: any, d: any) => req(`/api/release/tasks/${id}`, { method: 'PUT', body: JSON.stringify(d) }),
  runReleaseTask: (id: any) => req(`/api/release/tasks/${id}/run`, { method: 'POST' }),
  regenerateReleaseTaskWebhook: (id: any) => req(`/api/release/tasks/${id}/webhook/regenerate`, { method: 'POST' }),
  enableReleaseTaskWebhook: (id: any) => req(`/api/release/tasks/${id}/webhook/enable`, { method: 'POST' }),
  disableReleaseTaskWebhook: (id: any) => req(`/api/release/tasks/${id}/webhook/disable`, { method: 'POST' }),
  releaseSettings: () => req('/api/release/settings'),
  updateReleaseSettings: (d: any) => req('/api/release/settings', { method: 'PUT', body: JSON.stringify(d) }),
  diagnosisConnections: () => req('/api/diagnosis/connections'),
  diagnosisCredentialOptions: (type: string) => req(`/api/diagnosis/credential-options?type=${encodeURIComponent(type)}`),
  createDiagnosisConnection: (d: any) => req('/api/diagnosis/connections', { method: 'POST', body: JSON.stringify(d) }),
  updateDiagnosisConnection: (id: any, d: any) => req(`/api/diagnosis/connections/${id}`, { method: 'PUT', body: JSON.stringify(d) }),
  deleteDiagnosisConnection: (id: any) => req(`/api/diagnosis/connections/${id}`, { method: 'DELETE' }),
  diagnosisModel: () => req('/api/diagnosis/model'),
  updateDiagnosisModel: (d: any) => req('/api/diagnosis/model', { method: 'PUT', body: JSON.stringify(d) }),
  testDiagnosisModel: (d: any) => req('/api/diagnosis/model/test', { method: 'POST', body: JSON.stringify(d) }),
  testDiagnosisConnection: (id: any) => req(`/api/diagnosis/connections/${id}/test`, { method: 'POST' }),
  diagnosisRuns: () => req('/api/diagnosis/runs'),
  diagnosisRun: (id: number) => req(`/api/diagnosis/runs/${id}`),
  createDiagnosisRun: (d: any) => req('/api/diagnosis/runs', { method: 'POST', body: JSON.stringify(d) }),
}
