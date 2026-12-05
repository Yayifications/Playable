import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import DashboardTables from "./dashboard-tables";
import type { Dashboard } from "@/lib/types";

afterEach(cleanup);

describe("DashboardTables", () => {
  it("shows linked covers and binary verdicts without numeric scores", () => {
    const game = { id: "game-1", name: "Example Game", coverImagePath: "/cover.svg", communityVerdict: "playable" as const };
    const dashboard: Dashboard = { recent: [game], topPlayable: [game], topUnplayable: [], mostInteractedThisMonth: [game] };
    render(<DashboardTables dashboard={dashboard} />);

    expect(screen.getByText("Most interacted this month")).toBeInTheDocument();
    expect(screen.getAllByText("Playable").length).toBeGreaterThan(0);
    expect(screen.getAllByRole("link", { name: /Example Game/ })[0]).toHaveAttribute("href", "/games/game-1");
    expect(screen.queryByText(/%|score|rating/i)).not.toBeInTheDocument();
  });
});
