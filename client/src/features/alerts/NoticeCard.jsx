import { Info } from 'lucide-react';

/** A gentle "keep an eye on it" warning: amber, never a popup. */
export default function NoticeCard({ notice, onAcknowledge }) {
  return (
    <section
      className="rounded-card border-2 border-[#ffcc80] bg-[#fff8e6] p-5 lg:flex lg:items-center lg:gap-4 lg:py-3"
      aria-label="Lưu ý theo dõi"
    >
      <div className="min-w-0 flex-1">
        <h2 className="flex items-center gap-2 font-extrabold text-[#8a5300]">
          <Info className="size-5 shrink-0" />
          {notice.title}
        </h2>
        <p className="mt-1 text-sm">{notice.message}</p>
      </div>
      <button
        type="button"
        className="btn mt-3 w-full bg-white text-sm lg:mt-0 lg:w-auto lg:shrink-0"
        onClick={() => onAcknowledge(notice)}
      >
        Mình sẽ theo dõi
      </button>
    </section>
  );
}
