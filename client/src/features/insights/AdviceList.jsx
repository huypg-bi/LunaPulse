import { Ban, Moon, Salad } from 'lucide-react';

const ITEMS = [
  { key: 'eat_recommendation', icon: Salad, color: 'text-[#2e7d32]', label: 'Nên ăn' },
  { key: 'avoid_recommendation', icon: Ban, color: 'text-[#c62828]', label: 'Nên tránh' },
  { key: 'lifestyle_tip', icon: Moon, color: 'text-[#6a4fa3]', label: 'Nghỉ ngơi' },
];

export default function AdviceList({ advice }) {
  return (
    <ul className="grid gap-2">
      {ITEMS.map(({ key, icon: Icon, color, label }) => (
        <li key={key} className="flex gap-3 rounded-2xl bg-[#faf5fb] p-3">
          <Icon className={`size-5 shrink-0 ${color}`} />
          <p className="text-sm">
            <strong>{label}:</strong> {advice[key]}
          </p>
        </li>
      ))}
    </ul>
  );
}
