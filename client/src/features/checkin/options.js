// Check-in choices; the codes must match server/internal/modules/dailylog.
// Labels are deliberately discreet. The doctor summary has its own medical
// wording in features/doctor/format.js.
import { Sparkles } from 'lucide-react';

export const LIFESTYLE = [
  { value: 'sleep_good', label: 'Ngủ ngon' },
  { value: 'sleep_late', label: 'Ngủ muộn' },
  { value: 'insomnia', label: 'Mất ngủ' },
  { value: 'stress', label: 'Căng thẳng' },
  { value: 'irregular_eating', label: 'Ăn uống thất thường' },
  { value: 'caffeine', label: 'Nhiều caffeine' },
  { value: 'intense_exercise', label: 'Vận động mạnh' },
];

export const FLOW = [
  { value: 'none', label: 'Chưa có gì' },
  { value: 'light', label: 'Dâu lấm tấm' },
  { value: 'medium', label: 'Dâu vừa vặn' },
  { value: 'heavy', label: 'Dâu rào rào' },
  { value: 'very_heavy', label: 'Báo động đỏ (Rất nhiều)' },
];

export const SIGNALS = [
  { value: 'mucus', label: 'Dịch nhầy trong / dai' },
  { value: 'one_side_pain', label: 'Nhói nhẹ 1 bên bụng' },
  { value: 'breast_tenderness', label: 'Căng tức ngực' },
  { value: 'libido', label: 'Tâm trạng muốn gần gũi' },
];

export const BODY = [
  { value: 'great', label: 'Khỏe khoắn', icon: Sparkles },
  { value: 'mild_pain', label: 'Bụng hơi râm ran' },
  { value: 'moderate_pain', label: 'Bụng biểu tình (Đau vừa)' },
  { value: 'severe_pain', label: 'Mèo cào dữ dội (Đau nhiều)' },
  { value: 'fatigue', label: 'Uể oải / Hết pin' },
];

export const SUPPLEMENTS = [
  { value: 'iron_vitamin', label: 'Sắt / Vitamin' },
  { value: 'cycle_regulator', label: 'Thuốc điều hòa' },
  { value: 'pain_relief', label: 'Giảm đau' },
];
