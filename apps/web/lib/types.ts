export type Recommendation = "playable" | "unplayable";
export type TagVote = "support" | "oppose" | "neutral";

export type TagProposal = {
  id: string;
  name: string;
  currentVote: TagVote;
  reportedByCurrentIdentity: boolean;
  status: "pending" | "applied" | "rejected" | "hidden";
};

export type Mechanic = { id: string; name: string; currentVote: TagVote; status: "confirmed" | "removed" };

export type Game = {
  id: string;
  name: string;
  description: string;
  releaseDate: string;
  developer: string;
  publisher: string;
  coverImagePath: string;
  images: string[];
  platforms: string[];
  tags: Mechanic[];
  tagProposals: TagProposal[];
  recommendation: Recommendation | null;
  communityVerdict: Recommendation | null;
};

export type GameSummary = {
  id: string;
  name: string;
  releaseDate: string;
  developer: string;
  publisher: string;
  coverImagePath: string;
  communityVerdict: Recommendation | null;
};

export type SearchResponse = { items: GameSummary[]; offset: number; hasMore: boolean };

export type FilterOption = { id: string; name: string };
export type SearchFilters = { platforms: FilterOption[]; tags: FilterOption[] };

export type DashboardGame = {
  id: string;
  name: string;
  coverImagePath: string;
  communityVerdict: Recommendation | null;
};

export type Dashboard = {
  recent: DashboardGame[];
  topPlayable: DashboardGame[];
  topUnplayable: DashboardGame[];
  mostInteractedThisMonth: DashboardGame[];
};
