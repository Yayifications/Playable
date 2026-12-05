"use client";

import { FormEvent, useState } from "react";
import { useRouter } from "next/navigation";
import type { Mechanic, TagProposal, TagVote } from "@/lib/types";

type Props = {
  gameID: string;
  initialMechanics: Mechanic[];
  initialProposals: TagProposal[];
};

export default function TagProposalForm({
  gameID,
  initialMechanics,
  initialProposals,
}: Props) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [mechanics, setMechanics] = useState(initialMechanics);
  const [proposals, setProposals] = useState(initialProposals);
  const [pending, setPending] = useState(false);
  const [pendingID, setPendingID] = useState<string | null>(null);
  const [message, setMessage] = useState(
    "Add or review mechanics using your anonymous participation identity."
  );

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const cleanName = name.trim().replace(/\s+/g, " ");
    if (
      cleanName.length < 2 ||
      cleanName.length > 40 ||
      cleanName.split(" ").length > 5
    ) {
      setMessage("Use 2–40 characters and no more than 5 words.");
      return;
    }
    setPending(true);
    try {
      const response = await fetch(`/api/games/${gameID}/tag-proposals`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: cleanName }),
      });
      const body = (await response.json()) as
        | TagProposal
        | { error?: { message?: string } };
      if (!response.ok || !("id" in body))
        throw new Error("error" in body ? body.error?.message : undefined);
      setProposals((current) => [
        body,
        ...current.filter((item) => item.id !== body.id),
      ]);
      setName("");
      setMessage(`${body.name} was proposed. Your support is included.`);
    } catch (error) {
      setMessage(
        error instanceof Error && error.message
          ? error.message
          : "We could not save that proposal."
      );
    } finally {
      setPending(false);
    }
  }

  async function voteProposal(proposal: TagProposal, vote: TagVote) {
    setPendingID(proposal.id);
    try {
      const response = await fetch(
        `/api/games/${gameID}/tag-proposals/${proposal.id}/vote`,
        {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ vote }),
        }
      );
      const body = (await response.json()) as
        | TagProposal
        | { error?: { message?: string } };
      if (!response.ok || !("id" in body))
        throw new Error("error" in body ? body.error?.message : undefined);
      if (body.status !== "pending") {
        setProposals((current) =>
          current.filter((item) => item.id !== body.id)
        );
        setMessage(
          body.status === "applied"
            ? `${body.name} is now confirmed.`
            : `${body.name} was closed by community feedback.`
        );
        router.refresh();
      } else {
        setProposals((current) =>
          current.map((item) => (item.id === body.id ? body : item))
        );
        setMessage(`Your selection for ${body.name} was saved.`);
      }
    } catch (error) {
      setMessage(
        error instanceof Error && error.message
          ? error.message
          : "We could not update your vote."
      );
    } finally {
      setPendingID(null);
    }
  }

  async function voteMechanic(mechanic: Mechanic, vote: TagVote) {
    setPendingID(mechanic.id);
    try {
      const response = await fetch(
        `/api/games/${gameID}/mechanics/${mechanic.id}/vote`,
        {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ vote }),
        }
      );
      const body = (await response.json()) as
        | Mechanic
        | { error?: { message?: string } };
      if (!response.ok || !("id" in body))
        throw new Error("error" in body ? body.error?.message : undefined);
      if (body.status === "removed") {
        setMechanics((current) =>
          current.filter((item) => item.id !== body.id)
        );
        setMessage(
          `${body.name} was removed because more people voted that it does not fit.`
        );
      } else {
        setMechanics((current) =>
          current.map((item) => (item.id === body.id ? body : item))
        );
        setMessage(`Your selection for ${body.name} was saved.`);
      }
    } catch (error) {
      setMessage(
        error instanceof Error && error.message
          ? error.message
          : "We could not update your vote."
      );
    } finally {
      setPendingID(null);
    }
  }

  async function report(
    proposal: TagProposal,
    reason: "spoiler" | "inappropriate"
  ) {
    setPendingID(proposal.id);
    try {
      const response = await fetch(
        `/api/games/${gameID}/tag-proposals/${proposal.id}/reports`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ reason }),
        }
      );
      const body = (await response.json()) as {
        hidden?: boolean;
        error?: { message?: string };
      };
      if (!response.ok) throw new Error(body.error?.message);
      if (body.hidden)
        setProposals((current) =>
          current.filter((item) => item.id !== proposal.id)
        );
      else
        setProposals((current) =>
          current.map((item) =>
            item.id === proposal.id
              ? { ...item, reportedByCurrentIdentity: true }
              : item
          )
        );
      setMessage(
        body.hidden
          ? "The proposal was hidden for review."
          : "Thanks. Your report was saved."
      );
    } catch (error) {
      setMessage(
        error instanceof Error && error.message
          ? error.message
          : "We could not save that report."
      );
    } finally {
      setPendingID(null);
    }
  }

  function voteSelect(
    value: TagVote,
    disabled: boolean,
    onChange: (vote: TagVote) => void,
    label: string
  ) {
    return (
      <select
        aria-label={label}
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(event.target.value as TagVote)}
      >
        <option value="neutral">No vote</option>
        <option value="support">Fits</option>
        <option value="oppose">Does not fit</option>
      </select>
    );
  }

  return (
    <div className="mechanics-community">
      <div className="tag-list">
        {mechanics.map((mechanic) => (
          <span key={mechanic.id}>{mechanic.name}</span>
        ))}
        <button
          className="mechanics-settings"
          type="button"
          aria-expanded={open}
          aria-controls="mechanics-manager"
          aria-label={open ? "Close mechanic settings" : "Manage mechanics"}
          title="Manage mechanics"
          onClick={() => setOpen((value) => !value)}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M12 8.5a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7Zm8.2 4.7.1-1.2-.1-1.2 2-1.5-2-3.4-2.3 1a9 9 0 0 0-2.1-1.2L15.5 3h-4l-.3 2.7A9 9 0 0 0 9.1 7l-2.3-1-2 3.4 2 1.5-.1 1.2.1 1.2-2 1.5 2 3.4 2.3-1a9 9 0 0 0 2.1 1.2l.3 2.7h4l.3-2.7a9 9 0 0 0 2.1-1.2l2.3 1 2-3.4-2-1.5Z" />
          </svg>
        </button>
      </div>

      {open && (
        <div className="mechanics-manager" id="mechanics-manager">
          <div className="mechanics-manager-head">
            <div>
              <p className="pending-title">Manage mechanics</p>
              <p>Choose whether each mechanic fits this game.</p>
            </div>
            <button
              type="button"
              onClick={() => setOpen(false)}
              aria-label="Close mechanic settings"
            >
              ×
            </button>
          </div>
          <div
            className="mechanic-review-list"
            aria-label="Confirmed mechanics"
          >
            {mechanics.map((mechanic) => (
              <label className="mechanic-review-row" key={mechanic.id}>
                <span>
                  <strong>{mechanic.name}</strong>
                  <small>Confirmed</small>
                </span>
                {voteSelect(
                  mechanic.currentVote,
                  pendingID === mechanic.id,
                  (vote) => voteMechanic(mechanic, vote),
                  `Your vote for confirmed mechanic ${mechanic.name}`
                )}
              </label>
            ))}
          </div>
          {proposals.length > 0 && (
            <div
              className="mechanic-review-list pending-list"
              aria-label="Pending mechanic proposals"
            >
              <div>
                <p className="pending-title">Community proposals</p>
                <p>These are community proposals for new mechanics.</p>
              </div>

              {proposals.map((proposal) => (
                <div className="mechanic-review-row" key={proposal.id}>
                  <span>
                    <strong>{proposal.name}</strong>
                    <small>Pending</small>
                  </span>
                  {voteSelect(
                    proposal.currentVote,
                    pendingID === proposal.id,
                    (vote) => voteProposal(proposal, vote),
                    `Your vote for proposed mechanic ${proposal.name}`
                  )}
                  <details className="proposal-report">
                    <summary aria-label={`Report ${proposal.name}`}>
                      •••
                    </summary>
                    {!proposal.reportedByCurrentIdentity && (
                      <div>
                        <button
                          type="button"
                          onClick={() => report(proposal, "spoiler")}
                        >
                          Spoiler
                        </button>
                        <button
                          type="button"
                          onClick={() => report(proposal, "inappropriate")}
                        >
                          Inappropriate
                        </button>
                      </div>
                    )}
                  </details>
                </div>
              ))}
            </div>
          )}
          <form className="mechanic-add-form" onSubmit={submit}>
            <label htmlFor="tag-proposal">Suggest a mechanic</label>
            <div>
              <input
                id="tag-proposal"
                value={name}
                minLength={2}
                maxLength={40}
                placeholder="e.g. Dialogue choices"
                disabled={pending}
                onChange={(event) => setName(event.target.value)}
              />
              <button
                type="submit"
                disabled={pending || name.trim().length < 2}
              >
                {pending ? "Saving…" : "Add"}
              </button>
            </div>
            <small>Up to 5 words. No links or spoilers.</small>
          </form>
          <p className="proposal-message" role="status">
            {message}
          </p>
        </div>
      )}
    </div>
  );
}
