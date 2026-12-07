'use client';

import { useState } from 'react';
import Popup from '@/shared/ui/Popup';
import { addDays, shortDate } from '@/shared/lib/date';

/**
 * Three quick choices to start or end a period.
 * Remount (change `key`) to reset it.
 */
export default function PeriodModal({ open, onClose, mode, today, minDate, onConfirm }) {
  const [picking, setPicking] = useState(false);
  const [date, setDate] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const ending = mode === 'end';
  const yesterday = addDays(today, -1);
  const earliest = minDate ?? addDays(today, -365);

  async function confirm(value) {
    setSaving(true);
    setError('');
    try {
      await onConfirm(value);
    } catch (cause) {
      setError(cause.message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <Popup
      open={open}
      onClose={onClose}
      title={ending ? 'Hết mùa dâu' : 'Dâu tới rồi'}
      subtitle={ending ? 'Ngày cuối còn đèn đỏ là ngày nào?' : 'Đèn đỏ bật từ ngày nào?'}
    >
      <div className="grid gap-3 pb-1">
        <button type="button" className="btn btn-primary" disabled={saving} onClick={() => confirm(today)}>
          Hôm nay · {shortDate(today)}
        </button>
        <button
          type="button"
          className="btn btn-soft"
          disabled={saving || yesterday < earliest}
          onClick={() => confirm(yesterday)}
        >
          Hôm qua · {shortDate(yesterday)}
        </button>
        <button type="button" className="btn btn-soft" aria-expanded={picking} onClick={() => setPicking(true)}>
          Chọn ngày khác
        </button>

        {picking && (
          <div className="flex gap-2">
            <input
              type="date"
              aria-label="Chọn ngày"
              value={date}
              min={earliest}
              max={today}
              onChange={(event) => setDate(event.target.value)}
              className="min-h-12 min-w-0 flex-1 rounded-full bg-[#faf3f6] px-4 text-base"
            />
            <button
              type="button"
              className="btn btn-primary"
              disabled={!date || date < earliest || date > today || saving}
              onClick={() => confirm(date)}
            >
              Lưu
            </button>
          </div>
        )}
        {error && (
          <p role="alert" className="text-sm font-bold text-[#c62828]">
            {error}
          </p>
        )}
      </div>
    </Popup>
  );
}
