'use client';

import { ArrowRight, ChartColumn, Droplet, Pencil } from 'lucide-react';
import { shortDate } from '@/shared/lib/date';

const ICON_BUTTON = 'grid size-11 shrink-0 cursor-pointer place-items-center rounded-full text-muted hover:bg-[#faf3f6]';

/** `total` counts every period, so the oldest one shown knows if it closed a cycle. */
export default function PeriodHistory({ periods, total, onEdit, onReview }) {
  if (!periods.length) return null;

  return (
    <section className="card p-5" aria-labelledby="history-title">
      <h2 id="history-title" className="font-extrabold">
        Nhật ký mùa dâu
      </h2>
      <ul className="mt-2 divide-y divide-[#f7e3e9]">
        {periods.map((period, index) => (
          <li key={period.id} className="flex items-center gap-2 py-1">
            <Droplet className="size-5 shrink-0 fill-[#e0605a] text-[#e0605a]" />
            <span className="min-w-0 flex-1 font-bold">
              <span className="whitespace-nowrap">{shortDate(period.start_date)}</span>
              <span className="whitespace-nowrap font-semibold text-muted">
                <ArrowRight className="mx-1 inline size-4 align-text-bottom" aria-label="đến" />
                {period.end_date ? shortDate(period.end_date) : 'chưa kết thúc'}
              </span>
            </span>
            {index < total - 1 && (
              <button
                type="button"
                className={ICON_BUTTON}
                aria-label={`Tổng kết chu kỳ trước ngày ${shortDate(period.start_date)}`}
                title="Tổng kết"
                onClick={() => onReview(period)}
              >
                <ChartColumn className="size-4" />
              </button>
            )}
            <button
              type="button"
              className={ICON_BUTTON}
              aria-label={`Sửa mùa dâu ngày ${shortDate(period.start_date)}`}
              title="Sửa hoặc xóa"
              onClick={() => onEdit(period)}
            >
              <Pencil className="size-4" />
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}
