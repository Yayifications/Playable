"use client";

import Image from "next/image";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import type { GameSummary } from "@/lib/types";

export default function GameSearch({ initialGames }: { initialGames: GameSummary[] }) {
  const [query, setQuery] = useState("");
  const [games, setGames] = useState(initialGames);
  const [loading, setLoading] = useState(false);
  const [focused, setFocused] = useState(false);
  const requestNumber = useRef(0);

  useEffect(() => {
    const currentRequest = ++requestNumber.current;
    const controller = new AbortController();
    const timeout = window.setTimeout(async () => {
      setLoading(true);
      try {
        const parameters = new URLSearchParams({ q: query.trim(), limit: "24" });
        const response = await fetch(`/api/games?${parameters}`, { signal: controller.signal });
        if (!response.ok) throw new Error("Search failed");
        const result = (await response.json()) as { items: GameSummary[] };
        if (currentRequest === requestNumber.current) setGames(result.items);
      } catch (error) {
        if (!(error instanceof DOMException && error.name === "AbortError")) setGames([]);
      } finally {
        if (currentRequest === requestNumber.current) setLoading(false);
      }
    }, query ? 250 : 0);
    return () => {
      window.clearTimeout(timeout);
      controller.abort();
    };
  }, [query]);

  const showSuggestions = focused && query.trim().length > 0 && games.length > 0;

  return (
    <section className="catalog-search" aria-labelledby="catalog-title">
      <div className="search-heading">
        <div>
          <p className="eyebrow">Real game catalog</p>
          <h2 id="catalog-title">Find a game</h2>
        </div>
        <span aria-live="polite">
          {loading
            ? "Searching…"
            : query.trim()
              ? `${games.length} matches`
              : "Search the catalog"}
        </span>
      </div>

      <div className="search-control">
        <label htmlFor="game-search">Search by game title</label>
        <div className="search-input-wrap">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m21 21-4.35-4.35m2.35-5.65a8 8 0 1 1-16 0 8 8 0 0 1 16 0Z" /></svg>
          <input id="game-search" type="search" value={query} onChange={(event) => setQuery(event.target.value)}
            onFocus={() => setFocused(true)} onBlur={() => window.setTimeout(() => setFocused(false), 150)}
            placeholder="Try Zelda, Hollow Knight, Final Fantasy…" autoComplete="off" />
        </div>
        {showSuggestions && (
          <div className="search-suggestions" role="listbox" aria-label="Game suggestions">
            {games.slice(0, 6).map((game) => (
              <Link key={game.id} href={`/games/${game.id}`} role="option">
                <Image src={game.coverImagePath} alt="" width={42} height={58} />
                <span><strong>{game.name}</strong><small>{releaseYear(game.releaseDate)} · {game.developer}</small></span>
              </Link>
            ))}
          </div>
        )}
      </div>

      <Link className="advanced-search-link" href="/search">Filter by mechanics, platforms, dates, and verdict →</Link>

      {query.trim() && !loading && games.length === 0 ? (
        <div className="catalog-empty">
          <p className="eyebrow">Not in Playable yet</p>
          <h3>We could not find “{query}”</h3>
          <p>The game may exist in IGDB but has not been imported into our catalog yet.</p>
        </div>
      ) : null}
    </section>
  );
}

function releaseYear(value: string) { return value ? value.slice(0, 4) : "TBA"; }
