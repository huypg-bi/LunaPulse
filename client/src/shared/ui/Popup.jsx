'use client';

import { X } from 'lucide-react';
import { useEffect, useId, useRef, useState } from 'react';

const EXIT_MS = 200;

/**
 * Popup built on <dialog>: focus trapping and stacking come from the browser.
 * variant "sheet" is a bottom sheet on phones and a centered card on desktop.
 */
export default function Popup({
  open,
  onClose,
  title,
  subtitle,
  variant = 'modal',
  wide = false,
  tone = 'default',
  dismissOnBackdrop = true,
  footer,
  children,
}) {
  const ref = useRef(null);
  const panelRef = useRef(null);
  const titleId = useId();
  const [mounted, setMounted] = useState(open);
  if (open && !mounted) setMounted(true);

  useEffect(() => {
    const dialog = ref.current;
    if (open) {
      dialog.removeAttribute('data-closing');
      if (!dialog.open) {
        dialog.showModal();
        panelRef.current?.focus();
      }
      return undefined;
    }
    if (!dialog.open) return undefined;
    dialog.setAttribute('data-closing', '');
    const timer = setTimeout(() => {
      dialog.close();
      dialog.removeAttribute('data-closing');
      setMounted(false);
    }, EXIT_MS);
    return () => clearTimeout(timer);
  }, [open]);

  const classes = ['popup', variant === 'sheet' && 'popup-sheet', wide && 'popup-wide'].filter(Boolean).join(' ');
  const frame =
    variant === 'sheet'
      ? 'rounded-t-[28px] sm:rounded-card'
      : 'rounded-card';
  const border = tone === 'alert' ? 'border-4 border-[#f4511e]' : '';

  return (
    <dialog
      ref={ref}
      className={classes}
      aria-labelledby={titleId}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
      // Browsers may force-close a dialog (e.g. repeated Escape); stay in sync.
      onClose={() => open && onClose()}
      onClick={(event) => {
        if (dismissOnBackdrop && event.target === event.currentTarget) onClose();
      }}
    >
      {mounted && (
        <div
          ref={panelRef}
          tabIndex={-1}
          className={`flex min-h-0 flex-col overflow-hidden bg-white shadow-clay outline-none ${frame} ${border}`}
        >
          <header className="flex items-start gap-3 px-5 pt-4">
            <div className="min-w-0 flex-1 pt-1">
              <h2 id={titleId} className="text-lg font-extrabold leading-snug">
                {title}
              </h2>
              {subtitle && <p className="text-sm text-muted">{subtitle}</p>}
            </div>
            <button
              type="button"
              onClick={onClose}
              aria-label="Đóng"
              className="grid size-11 shrink-0 cursor-pointer place-items-center rounded-full bg-[#fdf1f4] text-muted"
            >
              <X className="size-5" />
            </button>
          </header>
          {/* The top padding leaves room for a focus ring: a scroll area would cut it off. */}
          <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 pt-2 pb-4">{children}</div>
          {footer && (
            <footer className="border-t border-[#f7e3e9] px-5 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))]">
              {footer}
            </footer>
          )}
        </div>
      )}
    </dialog>
  );
}
