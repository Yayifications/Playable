import Link from "next/link";

export default function NotFound() {
  return (
    <main className="empty-state">
      <p className="eyebrow">404</p>
      <h1>Game not found</h1>
      <p>This game is not in the Playable catalog yet.</p>
      <Link href="/">Search the game catalog</Link>
    </main>
  );
}
