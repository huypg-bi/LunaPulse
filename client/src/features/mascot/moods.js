export const MOODS = {
  default: {
    image: '/mascot/cat-default.png',
    label: 'Mèo ôm túi chườm',
    ambient: '#fff1e6',
    light: '#ff9aa2',
    background: 'linear-gradient(160deg, #ffeef3 0%, #fff7ec 100%)',
    quotes: [
      'Meo~ mình ở đây với bạn nè.',
      'Uống đủ nước cho mùa dâu dễ chịu nha!',
      'Chạm “Ghi nhận” cho mình hiểu bạn nha.',
      'Bạn đang làm tốt lắm rồi đó.',
    ],
  },
  happy: {
    image: '/mascot/cat-happy.png',
    label: 'Mèo vẫy tay vui vẻ',
    ambient: '#fff8e1',
    light: '#ffd54f',
    background: 'linear-gradient(160deg, #fff6d9 0%, #ffeef3 100%)',
    quotes: ['Hôm nay bạn tươi như hoa luôn!', 'Pin đầy rồi, đi dạo cùng mình nha.', 'Giữ nhịp này nhé, bà dì cũng ưng!'],
  },
  sleepy: {
    image: '/mascot/cat-sleepy.png',
    label: 'Mèo đội mũ ngủ',
    ambient: '#e8e4ff',
    light: '#8c9eff',
    background: 'linear-gradient(160deg, #e9e6fb 0%, #fdf2f8 100%)',
    quotes: ['Hết pin rồi hả? Đi ngủ sớm nha.', 'Mệt thì nghỉ, mèo cho phép đó.', 'Chợp mắt 20 phút cũng quý lắm.'],
  },
  cozy: {
    image: '/mascot/cat-cozy.png',
    label: 'Mèo đeo tai nghe uống trà',
    ambient: '#f3e9ff',
    light: '#b39ddb',
    background: 'linear-gradient(160deg, #f1eafc 0%, #fff4e8 100%)',
    quotes: ['Hít sâu nào… rồi thở ra thật chậm.','Một ly trà ấm, mèo mời đó.', 'Thư giãn đi, kẻo bà dì dỗi tới trễ.'],
  },
  pain: {
    image: '/mascot/cat-pain.png',
    label: 'Mèo đắp chăn ôm túi chườm',
    ambient: '#ffe5e0',
    light: '#ff7043',
    background: 'linear-gradient(160deg, #ffe7e2 0%, #f3ecfb 100%)',
    quotes: ['Bụng biểu tình hả? Ôm túi chườm nha!', 'Cuộn trong chăn đi, mình canh cho.', 'Đau quá thì đi khám, đừng cố chịu nha.'],
  },
};

/** A line that is only true at certain points of the cycle, or null. */
export function timelyQuote(prediction, bleeding) {
  if (bleeding) return 'Đang mùa dâu đó, nhớ giữ ấm bụng nha!';
  const { has_period_data: started, signal_date: signal, days_until: days, fertility_status: status } = prediction;
  if (!started && !signal) return null;
  if (status === 'high') return 'Vùng vàng đó, gần gũi nhớ cẩn thận nha!';
  if (started && days >= 0 && days <= 3) return 'Bà dì sắp ghé, thủ sẵn túi chườm nha!';
  return null;
}

/** Picks the mascot from today's check-in; discomfort wins over good news. */
export function moodFrom(todayLog) {
  if (!todayLog) return 'default';
  const { body_state: body, lifestyle = [] } = todayLog;
  if (body === 'moderate_pain' || body === 'severe_pain') return 'pain';
  if (body === 'fatigue' || lifestyle.includes('insomnia')) return 'sleepy';
  if (lifestyle.includes('stress')) return 'cozy';
  if (body === 'great') return 'happy';
  return 'default';
}
