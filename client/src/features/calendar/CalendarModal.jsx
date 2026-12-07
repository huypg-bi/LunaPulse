'use client';

import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useEffect, useState } from 'react';
import { api } from '@/shared/lib/api';
import { addDays, shortDate } from '@/shared/lib/date';
import Popup from '@/shared/ui/Popup';

const WEEKDAYS = ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'];

function shiftMonth(month, by) {
  const date = new Date(`${month}-01T00:00:00Z`);
  date.setUTCMonth(date.getUTCMonth() + by);
  return date.toISOString().slice(0, 7);
}

function daysOf(month) {
  const days = [];
  for (let day = `${month}-01`; day.startsWith(month); day = addDays(day, 1)) days.push(day);
  return days;
}

/** Blank cells before day 1 in a Monday-first week. */
const offsetOf = (month) => (new Date(`${month}-01T00:00:00Z`).getUTCDay() + 6) % 7;

/**
 * Month view; tapping a past day opens its check-in.
 * `version` changes whenever data was saved, to reload.
 */
export default function CalendarModal({ open, onClose, today, ongoing, version, onPickDay }) {
  const [month, setMonth] = useState(today.slice(0, 7));
  const [data, setData] = useState(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!open) return undefined;
    let current = true;
    api
      .calendar(month)
      .then((next) => {
        if (!current) return;
        setData(next);
        setError('');
      })
      .catch((cause) => current && setError(cause.message));
    return () => {
      current = false;
    };
  }, [open, month, version]);

  const loaded = data?.month === month ? data : null;
  const logs = new Map(loaded?.logs.map((log) => [log.date, log]));
  const predicted = loaded?.predicted_date;
  const lastMonth = predicted && predicted.slice(0, 7) > today.slice(0, 7) ? predicted.slice(0, 7) : today.slice(0, 7);

  const periodOf = (day) =>
    loaded?.periods.find((period) => {
      // An unfinished period reaches today only while it is still going on.
      const end = period.end_date ?? (ongoing?.id === period.id ? today : period.start_date);
      return day >= period.start_date && day <= end;
    });

  return (
    <Popup open={open} onClose={onClose} variant="sheet" title="Lịch của bạn" subtitle="Chạm một ngày để xem hoặc sửa">
      <div className="flex items-center justify-between">
        <button
          type="button"
          className="btn btn-soft size-11 min-h-11 px-0"
          aria-label="Tháng trước"
          disabled={Boolean(loaded) && month <= loaded.earliest_date.slice(0, 7)}
          onClick={() => setMonth(shiftMonth(month, -1))}
        >
          <ChevronLeft className="size-5" />
        </button>
        <p className="font-extrabold" aria-live="polite">
          Tháng {Number(month.slice(5))}/{month.slice(0, 4)}
        </p>
        <button
          type="button"
          className="btn btn-soft size-11 min-h-11 px-0"
          aria-label="Tháng sau"
          disabled={month >= lastMonth}
          onClick={() => setMonth(shiftMonth(month, 1))}
        >
          <ChevronRight className="size-5" />
        </button>
      </div>

      <div className="mt-3 grid grid-cols-7 gap-1 text-center">
        {WEEKDAYS.map((name) => (
          <span key={name} className="text-xs font-bold text-muted">
            {name}
          </span>
        ))}
        {Array.from({ length: offsetOf(month) }, (_, index) => (
          <span key={`blank-${index}`} />
        ))}
        {daysOf(month).map((day) => {
          const period = periodOf(day);
          const log = logs.get(day);
          const disabled = !loaded || day > today || day < loaded.earliest_date;
          const marks = [period && 'mùa dâu', log && 'đã check-in', day === predicted && 'dự kiến']
            .filter(Boolean)
            .join(', ');
          return (
            <button
              key={day}
              type="button"
              data-date={day}
              disabled={disabled}
              aria-label={`Ngày ${shortDate(day)}${marks ? `, ${marks}` : ''}`}
              aria-current={day === today ? 'date' : undefined}
              onClick={() => onPickDay(day, log ?? null, period ?? null)}
              className={`relative grid h-11 cursor-pointer place-items-center rounded-2xl text-sm font-bold disabled:cursor-default ${
                period ? 'bg-blush' : 'bg-[#faf5fb]'
              } ${day === today ? 'ring-2 ring-coral' : ''} ${
                day === predicted ? 'border-2 border-dashed border-[#d6618f]' : disabled ? 'opacity-40' : ''
              }`}
            >
              {Number(day.slice(8))}
              {log && <span className="absolute bottom-1 size-1.5 rounded-full bg-[#7e57c2]" />}
            </button>
          );
        })}
      </div>

      <ul className="mt-3 flex flex-wrap justify-center gap-x-4 gap-y-1 text-xs font-bold text-muted">
        <li className="flex items-center gap-1.5">
          <span className="size-3 rounded-full bg-blush" /> Mùa dâu
        </li>
        <li className="flex items-center gap-1.5">
          <span className="size-1.5 rounded-full bg-[#7e57c2]" /> Đã check-in
        </li>
        <li className="flex items-center gap-1.5">
          <span className="size-3 rounded-full border-2 border-dashed border-[#d6618f]" /> Dự kiến
        </li>
      </ul>
      {error && (
        <p role="alert" className="mt-2 text-sm font-bold text-[#c62828]">
          {error}
        </p>
      )}
    </Popup>
  );
}
