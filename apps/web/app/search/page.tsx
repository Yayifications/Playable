import type { Metadata } from "next";
import AdvancedGameSearch from "./advanced-game-search";
import { getSearchFilters, searchGames } from "@/lib/api";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Advanced search · Playable",
  description: "Find games by mechanics, platforms, dates, creators, and community verdict.",
};

export default async function SearchPage() {
  const [filters, games] = await Promise.all([getSearchFilters(), searchGames("", 24)]);
  return (
    <main className="advanced-search-page">
      <header className="advanced-search-hero">
        <p className="eyebrow">Explore the catalog</p>
        <h1>Find your next game.</h1>
        <p>Require the mechanics you want, exclude the ones you do not, and narrow the catalog without reducing games to a numeric score.</p>
      </header>
      <AdvancedGameSearch filters={filters} initialGames={games} />
    </main>
  );
}
