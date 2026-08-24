import './globals.css';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'MiniChain Farmer Bank',
  description: 'Farmer exporter and bank blockchain demo',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
