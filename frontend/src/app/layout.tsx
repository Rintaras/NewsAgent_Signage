import type { Metadata } from 'next';
import './globals.css';

export const metadata: Metadata = {
  title: 'NewsAgent Signage',
  description: 'IT News Digital Signage for Research Lab',
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="ja">
      <body>{children}</body>
    </html>
  );
}
