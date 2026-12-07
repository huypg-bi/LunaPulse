'use client';

import { TrendingUp } from 'lucide-react';
import { useEffect, useState } from 'react';
import { api } from '@/shared/lib/api';
import AdviceList from './AdviceList';

/** `version` changes whenever the underlying data does. */
export default function AdviceCard({ version }) {
  const [state, setState] = useState({ advice: null, failed: false });

  useEffect(() => {
    let active = true;
    api
      .advice()
      .then((advice) => active && setState({ advice, failed: false }))
      .catch(() => active && setState({ advice: null, failed: true }));
    return () => {
      active = false;
    };
  }, [version]);

  const { advice, failed } = state;

  return (
    <section className="card p-5" aria-labelledby="advice-title">
      <div className="mb-3 flex items-center justify-between gap-2">
        <h2 id="advice-title" className="font-extrabold">
          Gợi ý chăm sóc hôm nay
        </h2>
        {advice && (
          <span className="rounded-full bg-lavender/50 px-2 py-0.5 text-xs font-bold">
            {advice.source === 'gemini' ? 'AI Gemini' : 'Gợi ý theo quy tắc'}
          </span>
        )}
      </div>
      {failed && <p className="text-sm text-muted">Chưa tải được gợi ý.</p>}
      {!advice && !failed && <div className="skeleton h-28 rounded-2xl" />}
      {advice && (
        <>
          <AdviceList advice={advice} />
          {advice.trend_insight && (
            <p className="mt-3 rounded-2xl border-2 border-lavender p-3 text-sm">
              <TrendingUp className="mr-1 inline size-4 align-text-bottom" />
              <strong>Nhận xét qua các chu kỳ:</strong> {advice.trend_insight}
            </p>
          )}
        </>
      )}
    </section>
  );
}
