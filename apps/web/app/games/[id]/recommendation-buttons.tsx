"use client";

import { useState } from "react";
import type { Recommendation } from "@/lib/types";

type RecommendationButtonsProps = {
  gameID: string;
  initialValue: Recommendation | null;
  initialVerdict: Recommendation | null;
};

export default function RecommendationButtons({
  gameID,
  initialValue,
  initialVerdict,
}: RecommendationButtonsProps) {
  const [selection, setSelection] = useState<Recommendation | null>(initialValue);
  const [communityVerdict, setCommunityVerdict] = useState<Recommendation | null>(initialVerdict);
  const [pending, setPending] = useState<Recommendation | null>(null);
  const [message, setMessage] = useState(initialValue ? "Your choice is saved." : "Choose once. Change it anytime.");

  async function choose(value: Recommendation) {
    const previous = selection;
    setSelection(value);
    setPending(value);
    setMessage("Saving your choice...");

    try {
      const response = await fetch(`/api/games/${gameID}/recommendation`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ recommendation: value }),
      });

      if (!response.ok) {
        throw new Error("Could not save recommendation.");
      }

      const result = (await response.json()) as {
        recommendation: Recommendation;
        communityVerdict: Recommendation | null;
      };
      setSelection(result.recommendation);
      setCommunityVerdict(result.communityVerdict);
      window.dispatchEvent(
        new CustomEvent("playable:verdict-changed", { detail: result.communityVerdict }),
      );
      setMessage("Saved. This is your active choice.");
    } catch {
      setSelection(previous);
      setMessage("We could not save that choice. Try again.");
    } finally {
      setPending(null);
    }
  }

  return (
    <div className="recommendation-panel" aria-label="Recommend this game">
      <div
        className={`community-verdict ${communityVerdict ? `community-verdict-${communityVerdict}` : ""}`}
        aria-live="polite"
      >
        <p className="eyebrow">Community verdict</p>
        {communityVerdict ? (
          <>
            <strong>{communityVerdict === "playable" ? "Playable" : "Unplayable"}</strong>
            <span>The current community result</span>
          </>
        ) : (
          <>
            <strong>No verdict yet</strong>
            <span>The votes are empty or tied</span>
          </>
        )}
      </div>
      <div className="choice-grid">
        <button
          className="choice-button playable-choice"
          type="button"
          aria-pressed={selection === "playable"}
          disabled={pending !== null}
          onClick={() => choose("playable")}
        >
          <span className="choice-icon" aria-hidden="true">P</span>
          <span>
            <strong>Playable</strong>
            <small>I recommend it</small>
          </span>
        </button>
        <button
          className="choice-button unplayable-choice"
          type="button"
          aria-pressed={selection === "unplayable"}
          disabled={pending !== null}
          onClick={() => choose("unplayable")}
        >
          <span className="choice-icon" aria-hidden="true">U</span>
          <span>
            <strong>Unplayable</strong>
            <small>I would skip it</small>
          </span>
        </button>
      </div>
      <p className="save-message" role="status">{message}</p>
    </div>
  );
}
