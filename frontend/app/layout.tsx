import type { Metadata, Viewport } from "next";
import "./globals.css";

export const metadata: Metadata = { title: "AIQAS — прототип", description: "University events: publish, register, check in, report" };
export const viewport: Viewport = { width: "device-width", initialScale: 1 };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="ru">
      <body>
        {children}
        <footer className="footer">AIQAS · прототип основного сценария · все данные синтетические</footer>
      </body>
    </html>
  );
}
