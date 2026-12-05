import Image from "next/image";
import Link from "next/link";
import type { Dashboard, DashboardGame } from "@/lib/types";

export default function DashboardTables({ dashboard }: { dashboard: Dashboard }) {
  return (
    <section className="dashboard-section" aria-labelledby="dashboard-title">
      <div className="dashboard-heading">
        <p className="eyebrow">Community activity</p>
        <h2 id="dashboard-title">What people are playing</h2>
      </div>
      <div className="dashboard-grid">
        <RankingTable title="Recently interacted" eyebrow="Latest activity" items={dashboard.recent} />
        <RankingTable title="Top 10 Playable" eyebrow="Most Playable selections" items={dashboard.topPlayable} />
        <RankingTable title="Top 10 Unplayable" eyebrow="Most Unplayable selections" items={dashboard.topUnplayable} />
        <RankingTable title="Most interacted this month" eyebrow="Current month · UTC" items={dashboard.mostInteractedThisMonth} />
      </div>
    </section>
  );
}

function RankingTable({ title, eyebrow, items }: { title: string; eyebrow: string; items: DashboardGame[] }) {
  return (
    <article className="ranking-card">
      <header><p>{eyebrow}</p><h3>{title}</h3></header>
      {items.length === 0 ? <p className="ranking-empty">No community activity yet.</p> : (
        <table>
          <thead><tr><th scope="col">#</th><th scope="col">Game</th><th scope="col">Verdict</th></tr></thead>
          <tbody>
            {items.map((game, index) => (
              <tr key={game.id}>
                <td>{index + 1}</td>
                <td><Link className="ranking-game" href={`/games/${game.id}`}>
                  <Image src={game.coverImagePath} alt="" width={38} height={52} />
                  <strong>{game.name}</strong>
                </Link></td>
                <td><Link className={`verdict-pill verdict-${game.communityVerdict ?? "undecided"}`} href={`/games/${game.id}`}>
                  {verdictLabel(game.communityVerdict)}
                </Link></td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </article>
  );
}

function verdictLabel(verdict: DashboardGame["communityVerdict"]) {
  if (verdict === "playable") return "Playable";
  if (verdict === "unplayable") return "Unplayable";
  return "No verdict";
}
