// Served as /manifest.webmanifest: lets phones install LunaPulse full screen.
export default function manifest() {
  const icon = (src, size, purpose) => ({ src, sizes: `${size}x${size}`, type: 'image/png', purpose });

  return {
    id: '/',
    name: 'LunaPulse',
    short_name: 'LunaPulse',
    description: 'Nhật ký nhỏ nhẹ nhàng chăm bạn mỗi ngày.',
    lang: 'vi',
    start_url: '/',
    scope: '/',
    display: 'standalone',
    background_color: '#FFFDF9',
    theme_color: '#FFFDF9',
    icons: [
      icon('/icons/icon-192.png', 192, 'any'),
      icon('/icons/icon-512.png', 512, 'any'),
      icon('/icons/icon-maskable-512.png', 512, 'maskable'),
    ],
  };
}
