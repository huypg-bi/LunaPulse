'use client';

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { api, SESSION_EVENT } from '@/shared/lib/api';
import Loading from '@/shared/ui/Loading';
import CreatePinScreen from './CreatePinScreen';
import LockScreen from './LockScreen';

const LockContext = createContext({ hasPin: false, lock: () => {} });

/** `lock()` locks right away, or asks for a new PIN if there is none yet. */
export const useLock = () => useContext(LockContext);

/**
 * Anyone can use the app until they create a PIN. The PIN screens replace the
 * app, so no health data stays on screen or in the page while locked.
 */
export default function AuthGate({ children }) {
  const [view, setView] = useState('loading'); // loading | error | open | create | locked
  const [hasPin, setHasPin] = useState(false);
  const [message, setMessage] = useState('');

  const check = useCallback(async () => {
    try {
      const status = await api.session();
      setHasPin(status.has_pin);
      setMessage('');
      setView(status.locked ? 'locked' : 'open');
    } catch (cause) {
      setMessage(cause.message);
      setView('error');
    }
  }, []);

  useEffect(() => {
    check();
    window.addEventListener(SESSION_EVENT, check);
    return () => window.removeEventListener(SESSION_EVENT, check);
  }, [check]);

  const lock = useCallback(async () => {
    setMessage('');
    if (!hasPin) {
      setView('create');
      return;
    }
    setView('locked');
    try {
      await api.lock();
    } catch {
      setMessage('Đã ẩn dữ liệu, nhưng chưa khóa được trên máy chủ.');
    }
  }, [hasPin]);

  const value = useMemo(() => ({ hasPin, lock }), [hasPin, lock]);

  const opened = useCallback(() => {
    setHasPin(true);
    setMessage('');
    setView('open');
  }, []);

  if (view === 'loading') {
    return (
      <div className="grid min-h-dvh place-content-center p-6">
        <Loading />
      </div>
    );
  }
  if (view === 'error') {
    return (
      <main className="mx-auto grid min-h-dvh max-w-md place-content-center gap-4 p-6 text-center">
        <p role="alert" className="font-bold">
          {message}
        </p>
        <button type="button" className="btn btn-primary" onClick={check}>
          Thử lại
        </button>
      </main>
    );
  }
  if (view === 'locked') {
    return (
      <LockScreen
        notice={message}
        onUnlock={opened}
        onReset={() => {
          setHasPin(false);
          setView('create');
        }}
      />
    );
  }
  if (view === 'create') return <CreatePinScreen onDone={opened} onCancel={() => setView('open')} />;
  return <LockContext.Provider value={value}>{children}</LockContext.Provider>;
}
