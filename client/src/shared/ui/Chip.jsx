export default function Chip({ selected, onClick, children }) {
  return (
    <button
      type="button"
      aria-pressed={selected}
      onClick={onClick}
      className={`min-h-11 cursor-pointer whitespace-nowrap rounded-full border-2 px-4 text-sm font-bold transition active:scale-95 ${
        selected
          ? 'border-coral bg-blush text-ink shadow-[0_4px_12px_-4px_rgb(255_138_128/0.7)]'
          : 'border-transparent bg-[#faf3f6] text-muted'
      }`}
    >
      {children}
    </button>
  );
}
