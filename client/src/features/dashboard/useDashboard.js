'use client';

import { useCallback, useEffect, useState } from 'react';
import { api } from '@/shared/lib/api';

export function useDashboard() {
  const [data, setData] = useState(null);
  const [error, setError] = useState('');
  const [version, setVersion] = useState(0);

  const refresh = useCallback(async () => {
    try {
      setData(await api.dashboard());
      setError('');
      setVersion((value) => value + 1);
    } catch (cause) {
      setError(cause.message);
    }
  }, []);

  useEffect(() => {
    refresh();
    // The date may have changed while the tab was in the background.
    const onVisible = () => document.visibilityState === 'visible' && refresh();
    document.addEventListener('visibilitychange', onVisible);
    return () => document.removeEventListener('visibilitychange', onVisible);
  }, [refresh]);

  return { data, error, version, refresh };
}
