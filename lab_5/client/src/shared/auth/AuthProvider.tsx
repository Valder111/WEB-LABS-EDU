import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react'
import { useLocation } from 'react-router-dom'
import { ApiError } from '../api/http'
import { authApi, type MeResponse } from '../api/auth'

type AuthState = {
  me: MeResponse | null
  loading: boolean
  refreshMe: () => Promise<MeResponse | null>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthState | null>(null)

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

export function AuthProvider({ children }: { children: React.ReactNode }) {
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
    const onAuthRoute =
      location.pathname === '/auth' || location.pathname.startsWith('/auth/')

    if (onAuthRoute) {
      // На странице входа сессию не пробуем: без cookie это всегда 401 и лишний шум в логах.
      setLoading(false)
      return
    }

    void refreshMe()
  }, [location.pathname, refreshMe])

  const value = useMemo<AuthState>(() => ({ me, loading, refreshMe, logout }), [me, loading, refreshMe, logout])

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}

