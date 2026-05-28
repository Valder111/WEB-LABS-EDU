import { useCallback, useEffect, useRef, useState } from 'react'
import { useLocation } from 'react-router-dom'
import { authApi, type MeResponse } from '../api/auth'
import { ApiError } from '../api/http'

type AuthState = {
  me: MeResponse | null
  loading: boolean
  refreshMe: () => Promise<MeResponse | null>
  logout: () => Promise<void>
}

/** Уменьшает «двойные» запросы в StrictMode при одновременных вызовах refreshMe. */
function useDedupedPromiseRef<T>() {
  const inflightRef = useRef<Promise<T> | null>(null)

  const runDeduped = useCallback(async (factory: () => Promise<T>): Promise<T> => {
    if (inflightRef.current) return inflightRef.current
    const promise = factory().finally(() => {
      inflightRef.current = null
    })
    inflightRef.current = promise
    return promise
  }, [])

  return runDeduped
}

export function useAuthState(): AuthState {
  const location = useLocation()

  const [me, setMe] = useState<MeResponse | null>(null)
  const [loading, setLoading] = useState(true)

  const runDeduped = useDedupedPromiseRef<MeResponse | null>()

  const refreshMe = useCallback(async () => {
    return await runDeduped(async () => {
      try {
        const profile = await authApi.me()
        setMe(profile)
        return profile
      } catch (err) {
        // 401/403 считаем, что сессии нет
        if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
          setMe(null)
          return null
        }
        // любые другие ошибки не разлогинивают пользователя, но и не блокируют приложение
        setMe(null)
        return null
      } finally {
        setLoading(false)
      }
    })
  }, [runDeduped])

  const logout = useCallback(async () => {
    await authApi.logout()
    setMe(null)
  }, [])

  useEffect(() => {
    const onAuthRoute = location.pathname === '/auth' || location.pathname.startsWith('/auth/')

    if (onAuthRoute) {
      // На странице входа сессию не пробуем
      setLoading(false)
      return
    }

    void refreshMe()
  }, [location.pathname, refreshMe])

  return { me, loading, refreshMe, logout }
}

