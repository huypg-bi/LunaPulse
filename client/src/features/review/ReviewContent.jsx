import { shortDate } from '@/shared/lib/date';

function Stat({ label, value }) {
  return (
    <div className="rounded-2xl bg-[#faf5fb] px-3 py-2">
      <dt className="text-xs font-bold text-muted">{label}</dt>
      <dd className="font-black">{value}</dd>
    </div>
  );
}

const days = (n) => (n === null ? '—' : `${n} ngày`);

/** Numbers and one or two warm sentences about a closed cycle. */
export default function ReviewContent({ review }) {
  const habits = [
    review.insomnia_days && `mất ngủ ${review.insomnia_days}`,
    review.late_sleep_days && `ngủ muộn ${review.late_sleep_days}`,
    review.stress_days && `căng thẳng ${review.stress_days}`,
  ].filter(Boolean);

  return (
    <>
      <p className="text-xs font-bold text-muted">
        Chu kỳ {shortDate(review.cycle_start)} – {shortDate(review.cycle_end)}
      </p>
      <dl className="mt-2 grid grid-cols-2 gap-2">
        <Stat label="Cả chu kỳ" value={days(review.cycle_days)} />
        <Stat label="Mùa dâu" value={days(review.period_days)} />
        <Stat label="Ngủ kém, căng thẳng" value={days(review.disturbed_days)} />
        <Stat label="Có bổ sung" value={days(review.supplement_days)} />
      </dl>
      {habits.length > 0 && (
        <p className="mt-2 text-xs text-muted">Trước mùa hoa nở: {habits.join(' · ')} (ngày).</p>
      )}
      <p className="mt-2 text-sm font-bold">{review.comment}</p>
    </>
  );
}
