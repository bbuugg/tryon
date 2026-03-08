/* eslint-disable react-refresh/only-export-components */

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react"

import {
  getCurrentSession,
  type CurrentSessionResponse,
  type SessionUser,
} from "../api/session"

const emptySession: CurrentSessionResponse = {
  loggedIn: false,
  isRoot: false,
  isDisabled: false,
  hasAcceptedAgreement: false,
  user: null,
}

type SessionStoreValue = {
  session: CurrentSessionResponse
  sessionUser: SessionUser | null
  isLoggedIn: boolean
  isRoot: boolean
  isDisabled: boolean
  hasAcceptedAgreement: boolean
  isSessionLoading: boolean
  sessionError: string | null
  refreshSession: () => Promise<CurrentSessionResponse>
}

const SessionStoreContext = createContext<SessionStoreValue | null>(null)

export function SessionProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<CurrentSessionResponse>(emptySession)
  const [isSessionLoading, setIsSessionLoading] = useState(true)
  const [sessionError, setSessionError] = useState<string | null>(null)

  const refreshSession = useCallback(async () => {
    try {
      const nextSession = await getCurrentSession()
      setSession(nextSession)
      setSessionError(null)
      return nextSession
    } catch (error) {
      setSession(emptySession)
      setSessionError(error instanceof Error ? error.message : "登录态读取失败，请稍后重试")
      return emptySession
    } finally {
      setIsSessionLoading(false)
    }
  }, [])

  useEffect(() => {
    void refreshSession()
  }, [refreshSession])

  const value = useMemo<SessionStoreValue>(() => {
    const sessionUser = session.user ?? null
    const isLoggedIn = session.loggedIn && !!sessionUser
    const isRoot = isLoggedIn && session.isRoot
    const isDisabled = isLoggedIn && session.isDisabled
    const hasAcceptedAgreement = isLoggedIn && session.hasAcceptedAgreement

    return {
      session,
      sessionUser,
      isLoggedIn,
      isRoot,
      isDisabled,
      hasAcceptedAgreement,
      isSessionLoading,
      sessionError,
      refreshSession,
    }
  }, [isSessionLoading, refreshSession, session, sessionError])

  return <SessionStoreContext.Provider value={value}>{children}</SessionStoreContext.Provider>
}

export function useSessionStore() {
  const context = useContext(SessionStoreContext)
  if (!context) {
    throw new Error("useSessionStore must be used within SessionProvider")
  }

  return context
}