"use client";

import Image from "next/image";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import type { GameSummary, Recommendation, SearchFilters, SearchResponse } from "@/lib/types";

type State = {
  q: string;
  developer: string;
  publisher: string;
  releaseFrom: string;
  releaseTo: string;
  verdict: "" | Recommendation;
  platforms: string[];
  includeTags: string[];
  excludeTags: string[];
};

const pageSize = 24;

export default function AdvancedGameSearch({ filters, initialGames }: { filters: SearchFilters; initialGames: GameSummary[] }) {
  const searchParams = useSearchParams();
  const router = useRouter();
  const [state, setState] = useState<State>(() => stateFromParameters(searchParams));
  const [games, setGames] = useState(initialGames);
  const [offset, setOffset] = useState(() => numericOffset(searchParams.get("offset")));
  const [hasMore, setHasMore] = useState(initialGames.length === pageSize);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const requestNumber = useRef(0);

  useEffect(() => {
    const currentRequest = ++requestNumber.current;
    const controller = new AbortController();
    const timeout = window.setTimeout(async () => {
      const parameters = parametersFromState(state, offset);
      router.replace(`/search?${parameters.toString()}`, { scroll: false });
      setLoading(true);
      setError("");
      try {
        const response = await fetch(`/api/games?${parameters}`, { signal: controller.signal });
        const body = (await response.json()) as SearchResponse | { error?: { message?: string } };
        if (!response.ok) throw new Error("error" in body ? body.error?.message : "Search failed.");
        if (currentRequest === requestNumber.current) {
          const result = body as SearchResponse;
          setGames(result.items);
          setHasMore(result.hasMore);
        }
      } catch (caught) {
        if (!(caught instanceof DOMException && caught.name === "AbortError") && currentRequest === requestNumber.current) {
          setError(caught instanceof Error ? caught.message : "Search failed.");
          setGames([]);
          setHasMore(false);
        }
      } finally {
        if (currentRequest === requestNumber.current) setLoading(false);
      }
    }, 250);
    return () => { window.clearTimeout(timeout); controller.abort(); };
  }, [offset, router, state]);

  function change(patch: Partial<State>) {
    setState((current) => ({ ...current, ...patch }));
    setOffset(0);
  }

  function togglePlatform(id: string) {
    change({ platforms: state.platforms.includes(id) ? state.platforms.filter((value) => value !== id) : [...state.platforms, id] });
  }

  function setTag(id: string, mode: "" | "include" | "exclude") {
    change({
      includeTags: mode === "include" ? [...state.includeTags.filter((value) => value !== id), id] : state.includeTags.filter((value) => value !== id),
      excludeTags: mode === "exclude" ? [...state.excludeTags.filter((value) => value !== id), id] : state.excludeTags.filter((value) => value !== id),
    });
  }

  function reset() {
    setState(emptyState());
    setOffset(0);
  }

  return (
    <div className="advanced-search-layout">
      <aside className="filter-panel" aria-label="Game filters">
        <div className="filter-panel-heading"><h2>Filters</h2><button type="button" onClick={reset}>Clear all</button></div>
        <label className="filter-field"><span>Search everything</span><input value={state.q} onChange={(event) => change({ q: event.target.value })} placeholder="Name, description, developer…" /></label>
        <div className="filter-two-columns">
          <label className="filter-field"><span>Developer</span><input value={state.developer} onChange={(event) => change({ developer: event.target.value })} /></label>
          <label className="filter-field"><span>Publisher</span><input value={state.publisher} onChange={(event) => change({ publisher: event.target.value })} /></label>
        </div>
        <div className="filter-two-columns">
          <label className="filter-field"><span>Released after</span><input type="date" value={state.releaseFrom} onChange={(event) => change({ releaseFrom: event.target.value })} /></label>
          <label className="filter-field"><span>Released before</span><input type="date" value={state.releaseTo} onChange={(event) => change({ releaseTo: event.target.value })} /></label>
        </div>
        <label className="filter-field"><span>Community verdict</span>
          <select value={state.verdict} onChange={(event) => change({ verdict: event.target.value as State["verdict"] })}>
            <option value="">Any verdict</option><option value="playable">Playable</option><option value="unplayable">Unplayable</option>
          </select>
        </label>
        <details className="filter-group" open>
          <summary>Platforms <small>{state.platforms.length || "Any"}</small></summary>
          <div className="filter-scroll-list">
            {filters.platforms.map((platform) => <label key={platform.id}><input type="checkbox" checked={state.platforms.includes(platform.id)} onChange={() => togglePlatform(platform.id)} /><span>{platform.name}</span></label>)}
          </div>
        </details>
        <details className="filter-group" open>
          <summary>Mechanics <small>{state.includeTags.length} required · {state.excludeTags.length} excluded</small></summary>
          {filters.tags.length === 0 ? <p className="filter-note">No community-confirmed mechanics are attached to published games yet.</p> : (
            <div className="tag-filter-list">
              {filters.tags.map((tag) => {
                const mode = state.includeTags.includes(tag.id) ? "include" : state.excludeTags.includes(tag.id) ? "exclude" : "";
                return <label key={tag.id}><span>{tag.name}</span><select value={mode} onChange={(event) => setTag(tag.id, event.target.value as "" | "include" | "exclude")}>
                  <option value="">Ignore</option><option value="include">Must include</option><option value="exclude">Exclude</option>
                </select></label>;
              })}
            </div>
          )}
        </details>
      </aside>

      <section className="search-results" aria-live="polite">
        <div className="search-results-heading"><div><p className="eyebrow">Published catalog</p><h2>{loading ? "Searching…" : `${games.length} games on this page`}</h2></div>{offset > 0 ? <span>Page {Math.floor(offset / pageSize) + 1}</span> : null}</div>
        {error ? <p className="search-error">{error}</p> : null}
        {!loading && !error && games.length === 0 ? <div className="catalog-empty"><h3>No games match every filter.</h3><p>Try removing an excluded mechanic or widening the release dates.</p></div> : null}
        <div className="search-result-grid">
          {games.map((game) => <Link key={game.id} className="search-result-card" href={`/games/${game.id}`}>
            <Image src={game.coverImagePath} alt="" width={120} height={164} />
            <span><strong>{game.name}</strong><small>{game.releaseDate.slice(0, 4)} · {game.developer}</small><em className={`verdict-pill verdict-${game.communityVerdict ?? "undecided"}`}>{verdictLabel(game.communityVerdict)}</em></span>
          </Link>)}
        </div>
        <nav className="search-pagination" aria-label="Search result pages">
          <button type="button" disabled={offset === 0 || loading} onClick={() => setOffset(Math.max(0, offset - pageSize))}>← Previous</button>
          <button type="button" disabled={!hasMore || loading} onClick={() => setOffset(offset + pageSize)}>Next →</button>
        </nav>
      </section>
    </div>
  );
}

function emptyState(): State { return { q: "", developer: "", publisher: "", releaseFrom: "", releaseTo: "", verdict: "", platforms: [], includeTags: [], excludeTags: [] }; }
function stateFromParameters(parameters: URLSearchParams): State { return { q: parameters.get("q") ?? "", developer: parameters.get("developer") ?? "", publisher: parameters.get("publisher") ?? "", releaseFrom: parameters.get("releaseFrom") ?? "", releaseTo: parameters.get("releaseTo") ?? "", verdict: (parameters.get("verdict") ?? "") as State["verdict"], platforms: parameters.getAll("platform"), includeTags: parameters.getAll("includeTag"), excludeTags: parameters.getAll("excludeTag") }; }
function numericOffset(value: string | null) { const parsed = Number(value); return Number.isInteger(parsed) && parsed >= 0 ? parsed : 0; }
function parametersFromState(state: State, offset: number) { const parameters = new URLSearchParams({ limit: String(pageSize), offset: String(offset) }); for (const key of ["q", "developer", "publisher", "releaseFrom", "releaseTo", "verdict"] as const) if (state[key]) parameters.set(key, state[key]); for (const value of state.platforms) parameters.append("platform", value); for (const value of state.includeTags) parameters.append("includeTag", value); for (const value of state.excludeTags) parameters.append("excludeTag", value); return parameters; }
function verdictLabel(verdict: Recommendation | null) { return verdict === "playable" ? "Playable" : verdict === "unplayable" ? "Unplayable" : "No verdict"; }
