import { reactive } from 'vue'
import { api, setCsrf, type User } from '../api/client'

export const auth = reactive({
  user: null as User | null,
  loaded: false,
  async fetch() {
    try {
      const d = await api.me()
      this.user = d.user
      setCsrf(d.csrf)
    } catch {
      this.user = null
    } finally { this.loaded = true }
  },
  async logout() { try { await api.logout() } catch {} this.user = null }
})
