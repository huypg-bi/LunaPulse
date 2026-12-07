import { Flower, Leaf } from 'lucide-react';
import { shortDate } from '@/shared/lib/date';

const ZONES = {
  high: { style: 'bg-[#fff3c4] text-[#7a5200]', icon: Flower },
  caution: { style: 'bg-[#ffe6d9] text-[#9a3b0c]' },
  low: { style: 'bg-[#e4f4e6] text-[#256029]', icon: Leaf },
};

export default function FertilityCard({ prediction }) {
  const { style, icon: Icon } = ZONES[prediction.fertility_status] ?? ZONES.caution;
  // The label reads "zone • meaning"; narrow screens may only break between the two.
  const [zone, meaning] = prediction.fertility_label.split(' • ');

  return (
    <section className="card p-5" aria-labelledby="fertility-title">
      <h2 id="fertility-title" className="font-extrabold">
        Hôm nay
      </h2>
      <p className={`mt-2 flex flex-wrap items-center gap-x-1.5 rounded-2xl px-4 py-3 text-[15px] font-extrabold min-[400px]:text-base ${style}`}>
        <span className="whitespace-nowrap">{zone}</span>
        {meaning && (
          <span className="flex items-center gap-1.5 whitespace-nowrap">
            • {meaning}
            {Icon && <Icon className="size-5 shrink-0" />}
          </span>
        )}
      </p>
      {(prediction.has_period_data || prediction.signal_date) && (
        <dl className="mt-3 grid grid-cols-2 gap-3 text-sm">
          <div className="rounded-2xl bg-[#faf5fb] p-3">
            <dt className="font-bold text-muted">Ngày hoa nở</dt>
            <dd className="text-lg font-black">{shortDate(prediction.ovulation_date)}</dd>
          </div>
          <div className="rounded-2xl bg-[#faf5fb] p-3">
            <dt className="font-bold text-muted">Vùng vàng</dt>
            <dd className="whitespace-nowrap text-base font-black min-[400px]:text-lg">
              {shortDate(prediction.fertile_start)} – {shortDate(prediction.fertile_end)}
            </dd>
          </div>
        </dl>
      )}
      <p className="mt-3 text-xs text-muted">{prediction.safety_disclaimer}</p>
    </section>
  );
}
