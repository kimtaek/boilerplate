import { createContext, ReactNode, useCallback, useContext, useEffect, useState } from 'react';
import { authClient, clearToken, rbacClient, SESSION_CLEARED, TOKEN_KEY } from './grpcweb';
import type { User } from './types/proto/api/v1/user_service';

type Session = { user: User | null; permissions: string[]; loading: boolean; failed: boolean };
const empty: Session = { user: null, permissions: [], loading: false, failed: false };
const SessionContext = createContext<{
  session: Session;
  refresh: () => Promise<boolean>;
  signIn: (email: string, password: string) => Promise<boolean>;
  signOut: () => Promise<void>;
} | null>(null);

export function SessionProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session>({ ...empty, loading: !!localStorage.getItem(TOKEN_KEY) });
  const refresh = useCallback(async () => {
    if (!localStorage.getItem(TOKEN_KEY)) { setSession(empty); return false; }
    setSession(previous => ({ ...previous, loading: true, failed: false }));
    try {
      const [status, context] = await Promise.all([authClient.getAuthStatus({}), rbacClient.getCurrentPermissionContext({})]);
      if (!status.user || context.userId !== status.user.id) throw new Error('Invalid session response');
      // A logout or 401 while loading must not restore an old in-flight session.
      if (!localStorage.getItem(TOKEN_KEY)) return false;
      setSession({ user: status.user, permissions: context.permissions, loading: false, failed: false });
      return true;
    } catch {
      if (localStorage.getItem(TOKEN_KEY)) setSession({ ...empty, failed: true });
      else setSession(empty);
      return false;
    }
  }, []);
  useEffect(() => {
    const reset = () => setSession(empty);
    window.addEventListener(SESSION_CLEARED, reset);
    void refresh();
    return () => window.removeEventListener(SESSION_CLEARED, reset);
  }, [refresh]);
  async function signIn(email: string, password: string) {
    const result = await authClient.signIn({ email, password });
    if (!result.token) throw new Error('Missing token');
    localStorage.setItem(TOKEN_KEY, result.token);
    return refresh();
  }
  async function signOut() {
    try { if (localStorage.getItem(TOKEN_KEY)) await authClient.signOut({}); }
    finally { clearToken(); }
  }
  return <SessionContext.Provider value={{ session, refresh, signIn, signOut }}>{children}</SessionContext.Provider>;
}
export function useSession() {
  const value = useContext(SessionContext);
  if (!value) throw new Error('SessionProvider is required');
  return value;
}
