/** Shared frame of the lock and create-PIN screens: cat, logo, keypad, one link. */
export default function PinLayout({ title, hint, footer, children }) {
  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-sm flex-col items-center justify-end gap-3 px-6 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:justify-center">
      <div className="flex flex-1 flex-col items-center justify-center text-center sm:flex-none">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          src="/mascot/cat-cozy.png"
          alt="Mèo tam thể LunaPulse"
          width={176}
          height={176}
          className="mascot-breathe size-[min(10rem,19dvh)] object-contain"
        />
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src="/logo/wordmark.png" alt="LunaPulse" width={714} height={118} className="my-1 h-6 w-auto" />
        <h1 className="font-extrabold">{title}</h1>
        {hint && <p className="text-sm font-semibold text-muted">{hint}</p>}
      </div>
      {children}
      <div className="grid min-h-11 place-items-center">{footer}</div>
    </main>
  );
}
