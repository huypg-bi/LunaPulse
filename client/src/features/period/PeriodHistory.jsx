'use client';

import { ArrowRight, Droplet } from 'lucide-react';
import { useState } from 'react';
import Popup from '@/shared/ui/Popup';
import { fullDate, shortDate } from '@/shared/lib/date';

export default function PeriodHistory({ periods, onDelete }) {
  const [target, setTarget] = useState(null);
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState('');

  if (!periods.length) return null;

  async function remove() {
    setError('');
    try {
      await onDelete(target.id);
      setConfirming(false);
    } catch (cause) {
      setError(cause.message);
    }
  }

  return (
    <section className="card p-5" aria-labelledby="history-title">
      <h2 id="history-title" className="font-extrabold">
        Nhật ký mùa dâu
      </h2>
      <ul className="mt-2 divide-y divide-[#f7e3e9]">
        {periods.map((period) => (
          <li key={period.id} className="flex items-center gap-3 py-1">
            <Droplet className="size-5 shrink-0 fill-[#e0605a] text-[#e0605a]" />
            <span className="flex-1 font-bold">
              {shortDate(period.start_date)}
              <span className="font-semibold text-muted">
                <ArrowRight className="mx-1 inline size-4 align-text-bottom" aria-label="đến" />
                {period.end_date ? shortDate(period.end_date) : 'chưa ghi ngày kết thúc'}
              </span>
            </span>
            <button
              type="button"
              className="min-h-11 cursor-pointer px-2 text-sm font-bold text-muted"
              onClick={() => {
                setTarget(period);
                setError('');
                setConfirming(true);
              }}
            >
              Xóa
            </button>
          </li>
        ))}
      </ul>

      <Popup open={confirming} onClose={() => setConfirming(false)} title="Xóa mùa dâu này?">
        <p className="text-sm text-muted">
          Mùa dâu bắt đầu ngày {target && fullDate(target.start_date)} sẽ bị xóa và dự đoán được tính lại.
        </p>
        {error && (
          <p role="alert" className="mt-2 text-sm font-bold text-[#c62828]">
            {error}
          </p>
        )}
        <div className="mt-4 grid grid-cols-2 gap-3">
          <button type="button" className="btn btn-soft" onClick={() => setConfirming(false)}>
            Giữ lại
          </button>
          <button type="button" className="btn btn-primary" onClick={remove}>
            Xóa
          </button>
        </div>
      </Popup>
    </section>
  );
}
