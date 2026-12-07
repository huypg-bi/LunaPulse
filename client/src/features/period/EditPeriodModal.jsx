'use client';

import { Trash2 } from 'lucide-react';
import { useState } from 'react';
import { fullDate } from '@/shared/lib/date';
import Popup from '@/shared/ui/Popup';

const INPUT = 'min-h-12 w-full min-w-0 rounded-full bg-[#faf3f6] px-4 text-base';

/** Corrects or removes a recorded period. Remount (change `key`) to reset it. */
export default function EditPeriodModal({ open, onClose, period, today, onSave, onDelete }) {
  const [start, setStart] = useState(period?.start_date ?? '');
  const [end, setEnd] = useState(period?.end_date ?? '');
  const [confirming, setConfirming] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  if (!period) return null;

  async function run(action) {
    setSaving(true);
    setError('');
    try {
      await action();
    } catch (cause) {
      setError(cause.message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <Popup open={open} onClose={onClose} title="Sửa mùa dâu" subtitle={`Đang ghi từ ${fullDate(period.start_date)}`}>
      <div className="grid gap-3 pb-1">
        <label className="grid gap-1">
          <span className="text-sm font-extrabold">Ngày bắt đầu</span>
          <input type="date" value={start} max={today} onChange={(event) => setStart(event.target.value)} className={INPUT} />
        </label>
        <label className="grid gap-1">
          <span className="text-sm font-extrabold">Ngày kết thúc (có thể để trống)</span>
          <input
            type="date"
            value={end}
            min={start}
            max={today}
            onChange={(event) => setEnd(event.target.value)}
            className={INPUT}
          />
        </label>
        {end && (
          <button type="button" className="min-h-11 cursor-pointer text-sm font-bold text-muted" onClick={() => setEnd('')}>
            Bỏ ngày kết thúc
          </button>
        )}

        {error && (
          <p role="alert" className="text-sm font-bold text-[#c62828]">
            {error}
          </p>
        )}

        {confirming ? (
          <>
            <p className="text-sm font-bold">Xóa mùa dâu này? Dự đoán sẽ được tính lại.</p>
            <div className="grid grid-cols-2 gap-3">
              <button type="button" className="btn btn-soft" onClick={() => setConfirming(false)}>
                Giữ lại
              </button>
              <button type="button" className="btn btn-primary" disabled={saving} onClick={() => run(() => onDelete(period.id))}>
                Xóa
              </button>
            </div>
          </>
        ) : (
          <>
            <button
              type="button"
              className="btn btn-primary"
              disabled={saving || !start}
              onClick={() => run(() => onSave(period.id, start, end))}
            >
              Lưu thay đổi
            </button>
            <button
              type="button"
              className="flex min-h-11 cursor-pointer items-center justify-center gap-1.5 text-sm font-bold text-muted"
              onClick={() => setConfirming(true)}
            >
              <Trash2 className="size-4" />
              Xóa mùa dâu này
            </button>
          </>
        )}
      </div>
    </Popup>
  );
}
