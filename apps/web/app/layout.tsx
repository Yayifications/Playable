import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  metadataBase: new URL(process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000"),
  title: "Playable",
  description: "One game. One choice. Playable or Unplayable.",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body>
        <header className="site-header">
          <Link className="wordmark" href="/" aria-label="Playable home">
            PLAYABLE<span className="wordmark-dot">.</span>
          </Link>
          <nav className="site-nav" aria-label="Primary navigation">
            <Link className="advanced-search-button" href="/search">
              Advanced search <span aria-hidden="true">→</span>
            </Link>
          </nav>
        </header>
        {children}
      </body>
    </html>
  );
}
