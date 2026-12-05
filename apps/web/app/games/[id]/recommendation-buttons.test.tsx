import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import RecommendationButtons from "./recommendation-buttons";

describe("RecommendationButtons", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("shows the saved initial selection", () => {
    render(
      <RecommendationButtons
        gameID="game-id"
        initialValue="playable"
        initialVerdict="playable"
      />,
    );

    expect(screen.getByRole("button", { name: /^playable i recommend it$/i })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByText("Your choice is saved.")).toBeInTheDocument();
    expect(screen.getByText("The current community result")).toBeInTheDocument();
  });

  it("saves and activates a new selection", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recommendation: "unplayable", communityVerdict: "unplayable" }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );

    render(<RecommendationButtons gameID="game-id" initialValue={null} initialVerdict={null} />);
    fireEvent.click(screen.getByRole("button", { name: /^unplayable i would skip it$/i }));

    await waitFor(() => {
      expect(screen.getByRole("button", { name: /^unplayable i would skip it$/i })).toHaveAttribute("aria-pressed", "true");
      expect(screen.getByText("Saved. This is your active choice.")).toBeInTheDocument();
      expect(screen.getByText("Unplayable", { selector: ".community-verdict strong" })).toBeInTheDocument();
    });
  });
});
