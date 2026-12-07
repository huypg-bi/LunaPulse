'use client';

import { useEffect, useState } from 'react';

const SLOW_MS = 6000;

/** Loading text that explains the wait when the sleeping server takes its time. */
export default function Loading() {
  const [slow, setSlow] = useState(false);

  useEffect(() => {
    const timer = setTimeout(() => setSlow(true), SLOW_MS);
    return () => clearTimeout(timer);
  }, []);

  return (
    <div role="status" className="grid gap-1 text-center font-bold text-muted">
      <p>Đang tải LunaPulse…</p>
      {slow && <p className="text-sm">Mèo đang ngủ dậy, chờ khoảng 1 phút nhé.</p>}
    </div>
  );
}
