import { createHmac } from "node:crypto";
import { cookies, headers } from "next/headers";
import type { Dashboard, Game, GameSummary, Mechanic, Recommendation, SearchFilters, SearchResponse, TagProposal, TagVote } from "@/lib/types";

const apiURL = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

export class PlayableAPIError extends Error {
  constructor(message: string, public readonly status: number) { super(message); }
}

export type APIResult<T> = { data: T; setCookie: string | null };

async function requestHeaders(): Promise<HeadersInit> {
  const cookieStore = await cookies();
  const cookie = cookieStore.toString();
  const result: Record<string, string> = { "Content-Type": "application/json", ...(cookie ? { Cookie: cookie } : {}) };
  const sourceHeader = process.env.EDGE_COUNTRY_HEADER?.trim();
  const secret = process.env.INTERNAL_PROXY_SECRET;
  if (sourceHeader && secret) {
    const country = (await headers()).get(sourceHeader)?.trim().toUpperCase() ?? "";
    if (/^[A-Z]{2}$/.test(country) && country !== "XX" && country !== "ZZ") {
      const timestamp = Math.floor(Date.now() / 1000).toString();
      result["X-Playable-Country"] = country;
      result["X-Playable-Country-Timestamp"] = timestamp;
      result["X-Playable-Country-Signature"] = createHmac("sha256", secret)
        .update(`${country}\n${timestamp}`).digest("base64url");
    }
  }
  return result;
}

async function parseResponse<T>(response: Response, fallback: string): Promise<APIResult<T>> {
  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: { message?: string } } | null;
    throw new PlayableAPIError(body?.error?.message ?? `${fallback} (${response.status}).`, response.status);
  }
  return { data: (await response.json()) as T, setCookie: response.headers.get("set-cookie") };
}

export async function getGame(gameID: string): Promise<Game> {
  const response = await fetch(`${apiURL}/api/v1/games/${gameID}`, {
    headers: await requestHeaders(), cache: "no-store",
  });
  if (!response.ok) throw new Error(`Could not load game (${response.status}).`);
  return response.json() as Promise<Game>;
}

export async function searchGames(query = "", limit = 20): Promise<GameSummary[]> {
  const parameters = new URLSearchParams({ q: query, limit: String(limit) });
  const response = await fetch(`${apiURL}/api/v1/games?${parameters}`, { cache: "no-store" });
  if (!response.ok) throw new Error(`Could not search games (${response.status}).`);
  const result = (await response.json()) as SearchResponse;
  return result.items;
}

export async function getSearchFilters(): Promise<SearchFilters> {
  const response = await fetch(`${apiURL}/api/v1/search-filters`, { cache: "no-store" });
  if (!response.ok) throw new Error(`Could not load search filters (${response.status}).`);
  return response.json() as Promise<SearchFilters>;
}

export async function getDashboard(): Promise<Dashboard> {
  const response = await fetch(`${apiURL}/api/v1/dashboard`, { cache: "no-store" });
  if (!response.ok) throw new Error(`Could not load dashboard (${response.status}).`);
  return response.json() as Promise<Dashboard>;
}

export async function saveRecommendation(gameID: string, recommendation: Recommendation) {
  const response = await fetch(`${apiURL}/api/v1/games/${gameID}/recommendation`, {
    method: "PUT", headers: await requestHeaders(), body: JSON.stringify({ recommendation }), cache: "no-store",
  });
  return parseResponse<{ recommendation: Recommendation; communityVerdict: Recommendation | null }>(response, "Could not save recommendation");
}

export async function saveTagProposal(gameID: string, name: string) {
  const response = await fetch(`${apiURL}/api/v1/games/${gameID}/tag-proposals`, {
    method: "POST", headers: await requestHeaders(), body: JSON.stringify({ name }), cache: "no-store",
  });
  return parseResponse<TagProposal>(response, "Could not save tag proposal");
}

export async function setTagProposalVote(gameID: string, proposalID: string, vote: TagVote) {
  const response = await fetch(`${apiURL}/api/v1/games/${gameID}/tag-proposals/${proposalID}/vote`, {
    method: "PUT", headers: await requestHeaders(), body: JSON.stringify({ vote }), cache: "no-store",
  });
  return parseResponse<TagProposal>(response, "Could not update tag vote");
}

export async function setMechanicVote(gameID: string, tagID: string, vote: TagVote) {
  const response = await fetch(`${apiURL}/api/v1/games/${gameID}/mechanics/${tagID}/vote`, {
    method: "PUT", headers: await requestHeaders(), body: JSON.stringify({ vote }), cache: "no-store",
  });
  return parseResponse<Mechanic>(response, "Could not update mechanic vote");
}

export async function reportTagProposal(gameID: string, proposalID: string, reason: "spoiler" | "inappropriate") {
  const response = await fetch(`${apiURL}/api/v1/games/${gameID}/tag-proposals/${proposalID}/reports`, {
    method: "POST", headers: await requestHeaders(), body: JSON.stringify({ reason }), cache: "no-store",
  });
  return parseResponse<{ hidden: boolean }>(response, "Could not report tag proposal");
}
