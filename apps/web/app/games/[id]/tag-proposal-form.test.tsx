import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import TagProposalForm from "./tag-proposal-form";

vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh: vi.fn() }) }));

const proposal = {
  id: "proposal-id", name: "Dialogue choices", currentVote: "support" as const,
  reportedByCurrentIdentity: false, status: "pending" as const,
};
const mechanic = { id: "mechanic-id", name: "Turn-based combat", currentVote: "neutral" as const, status: "confirmed" as const };

describe("TagProposalForm", () => {
  afterEach(() => { cleanup(); vi.restoreAllMocks(); });

  it("submits and displays a pending tag proposal", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(JSON.stringify(proposal), { status: 201, headers: { "Content-Type": "application/json" } }));
    render(<TagProposalForm gameID="game-id" initialMechanics={[mechanic]} initialProposals={[]} />);
    expect(screen.queryByLabelText("Suggest a mechanic")).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Manage mechanics" }));
    fireEvent.change(screen.getByLabelText("Suggest a mechanic"), { target: { value: "Dialogue choices" } });
    fireEvent.click(screen.getByRole("button", { name: "Add" }));
    await waitFor(() => {
      expect(screen.getByText("Dialogue choices")).toBeInTheDocument();
      expect(screen.getByLabelText("Your vote for proposed mechanic Dialogue choices")).toHaveValue("support");
    });
  });

  it("can vote against an already confirmed mechanic", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(JSON.stringify({ ...mechanic, currentVote: "oppose" }), { status: 200, headers: { "Content-Type": "application/json" } }));
    render(<TagProposalForm gameID="game-id" initialMechanics={[mechanic]} initialProposals={[proposal]} />);
    fireEvent.click(screen.getByRole("button", { name: "Manage mechanics" }));
    fireEvent.change(screen.getByLabelText("Your vote for confirmed mechanic Turn-based combat"), { target: { value: "oppose" } });
    await waitFor(() => expect(screen.getByLabelText("Your vote for confirmed mechanic Turn-based combat")).toHaveValue("oppose"));
    expect(JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body))).toEqual({ vote: "oppose" });
  });

  it("removes a confirmed mechanic when the API reports an opposition majority", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(JSON.stringify({ ...mechanic, currentVote: "oppose", status: "removed" }), { status: 200, headers: { "Content-Type": "application/json" } }));
    render(<TagProposalForm gameID="game-id" initialMechanics={[mechanic]} initialProposals={[]} />);
    fireEvent.click(screen.getByRole("button", { name: "Manage mechanics" }));
    fireEvent.change(screen.getByLabelText("Your vote for confirmed mechanic Turn-based combat"), { target: { value: "oppose" } });
    await waitFor(() => expect(screen.queryByText("Turn-based combat")).not.toBeInTheDocument());
    expect(screen.getByText(/removed because more people voted/)).toBeInTheDocument();
  });
});
