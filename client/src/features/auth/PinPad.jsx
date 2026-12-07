'use client';

import { Check, Delete } from 'lucide-react';
import { useEffect } from 'react';

export const PIN_LENGTH = 6;

const KEY_CLASS =
  'card grid h-[min(4.5rem,8.5dvh)] cursor-pointer place-items-center text-2xl font-black transition active:scale-95 active:bg-blush disabled:cursor-default disabled:opacity-50';

/** Dots, message and a one-handed keypad. `onConfirm` adds a tick key next to 0. */
export default function PinPad({ pin, onChange, onConfirm, disabled, shake, message }) {
  const complete = pin.length === PIN_LENGTH;

  useEffect(() => {
    const onKey = (event) => {
      if (disabled || event.ctrlKey || event.metaKey || event.altKey || document.querySelector('dialog[open]')) return;
      if (/^[0-9]$/.test(event.key)) {
        if (pin.length < PIN_LENGTH) onChange(pin + event.key);
      } else if (event.key === 'Backspace') {
        onChange(pin.slice(0, -1));
      } else if (event.key === 'Enter' && onConfirm && complete) {
        // A focused keypad button would otherwise also be "clicked" by Enter.
        const focused = event.target.closest?.('button');
        if (focused && !focused.dataset.key) return;
        event.preventDefault();
        onConfirm();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [pin, complete, disabled, onChange, onConfirm]);

  return (
    <>
      <div
        key={shake}
        role="status"
        aria-label={`Đã nhập ${pin.length} trên ${PIN_LENGTH} số`}
        className={`flex gap-3 ${shake ? 'pin-shake' : ''}`}
      >
        {Array.from({ length: PIN_LENGTH }, (_, index) => (
          <span
            key={index}
            className={`size-4 rounded-full border-2 border-coral transition ${
              index < pin.length ? 'scale-110 bg-coral' : 'bg-white'
            }`}
          />
        ))}
      </div>

      <p role="alert" className="min-h-10 text-center text-sm font-bold text-[#c62828]">
        {message}
      </p>

      <div className="grid w-full grid-cols-3 gap-3">
        {['1', '2', '3', '4', '5', '6', '7', '8', '9'].map((digit) => (
          <button
            key={digit}
            type="button"
            data-key
            disabled={disabled}
            onClick={() => pin.length < PIN_LENGTH && onChange(pin + digit)}
            className={KEY_CLASS}
          >
            {digit}
          </button>
        ))}
        {onConfirm ? (
          <button
            type="button"
            data-key
            aria-label="Xác nhận mã PIN"
            disabled={disabled || !complete}
            onClick={onConfirm}
            className={`${KEY_CLASS} ${complete ? '!bg-coral' : ''}`}
          >
            <Check className="size-8" strokeWidth={3} />
          </button>
        ) : (
          <span />
        )}
        <button
          type="button"
          data-key
          disabled={disabled}
          onClick={() => pin.length < PIN_LENGTH && onChange(pin + '0')}
          className={KEY_CLASS}
        >
          0
        </button>
        <button
          type="button"
          data-key
          aria-label="Xóa số cuối"
          disabled={disabled}
          onClick={() => onChange(pin.slice(0, -1))}
          className={KEY_CLASS}
        >
          <Delete className="size-7" />
        </button>
      </div>
    </>
  );
}
