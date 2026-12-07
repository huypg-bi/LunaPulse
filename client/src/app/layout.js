import { Nunito } from 'next/font/google';
import './globals.css';
import '@/styles/animations.css';

const nunito = Nunito({ subsets: ['latin', 'vietnamese'], variable: '--font-nunito' });

export const metadata = {
  title: 'LunaPulse — Nhật ký của bạn',
  description: 'Nhật ký nhỏ nhẹ nhàng chăm bạn mỗi ngày.',
  applicationName: 'LunaPulse',
  appleWebApp: { capable: true, title: 'LunaPulse', statusBarStyle: 'default' },
  other: { 'apple-mobile-web-app-capable': 'yes' }, // older iOS versions
};

export const viewport = {
  width: 'device-width',
  initialScale: 1,
  viewportFit: 'cover',
  themeColor: '#FFFDF9',
};

export default function RootLayout({ children }) {
  return (
    <html lang="vi" className={nunito.variable}>
      <body>{children}</body>
    </html>
  );
}
