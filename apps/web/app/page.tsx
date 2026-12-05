import GameSearch from "./game-search";
import DashboardTables from "./dashboard-tables";
import { getDashboard, searchGames } from "@/lib/api";

export const dynamic = "force-dynamic";

export default async function Home() {
  const [games, dashboard] = await Promise.all([searchGames("", 24), getDashboard()]);

  return (
    <main className="catalog-page">
      <section className="catalog-hero">
        <p className="eyebrow">The community decides</p>
        <h1>Is it worth playing?</h1>
        <p className="catalog-summary">Find a game, see the community verdict, and make one simple choice: Playable or Unplayable.</p>
        <p className="catalog-account-note">
          <span aria-hidden="true" />
          No account needed
        </p>
      </section>
      <GameSearch initialGames={games} />
      <DashboardTables dashboard={dashboard} />
    </main>
  );
}
