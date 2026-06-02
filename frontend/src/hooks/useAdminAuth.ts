import { useMemo, useState } from 'react'

import type { AuthUser } from '../lib/types'

const tokenKey = 'qumra-admin-token'
const userKey = 'qumra-admin-user'
let memoryToken =
  typeof window === 'undefined'
    ? ''
    : (window.sessionStorage.getItem(tokenKey) ?? '')

export function useAdminAuth() {
  const [token, setToken] = useState(() => memoryToken || window.sessionStorage.getItem(tokenKey) || '')
  const [user, setUser] = useState<AuthUser | undefined>(() => {
    try {
      const raw = window.sessionStorage.getItem(userKey)
      return raw ? (JSON.parse(raw) as AuthUser) : undefined
    } catch {
      return undefined
    }
  })

  return useMemo(
    () => ({
      isAuthenticated: token.length > 0,
      login: (nextToken: string, nextUser: AuthUser) => {
        memoryToken = nextToken
        window.sessionStorage.setItem(tokenKey, nextToken)
        window.sessionStorage.setItem(userKey, JSON.stringify(nextUser))
        setToken(nextToken)
        setUser(nextUser)
      },
      logout: () => {
        memoryToken = ''
        window.sessionStorage.removeItem(tokenKey)
        window.sessionStorage.removeItem(userKey)
        setToken('')
        setUser(undefined)
      },
      token,
      user,
    }),
    [token, user],
  )
}
