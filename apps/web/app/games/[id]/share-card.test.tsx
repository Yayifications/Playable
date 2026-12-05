import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import ShareCard from "./share-card";

afterEach(cleanup);

describe("ShareCard", () => {
  it("switches between square and vertical card previews", () => {
    render(
      <ShareCard
        gameID="22222222-2222-2222-2222-222222222222"
        gameName="Echoes of Aster"
        initialVerdict="playable"
      />,
    );

    const square = screen.getByRole("button", { name: /Square/ });
    const vertical = screen.getByRole("button", { name: /Vertical/ });
    const preview = screen.getByAltText("square share card for Echoes of Aster");

    expect(square).toHaveAttribute("aria-pressed", "true");
    expect(preview).toHaveAttribute("src", expect.stringContaining("format=square"));

    fireEvent.click(vertical);

    expect(vertical).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByAltText("vertical share card for Echoes of Aster")).toHaveAttribute(
      "src",
      expect.stringContaining("format=vertical"),
    );
  });

  it("refreshes the preview when the community verdict changes", () => {
    render(
      <ShareCard
        gameID="22222222-2222-2222-2222-222222222222"
        gameName="Echoes of Aster"
        initialVerdict="playable"
      />,
    );

    fireEvent(window, new CustomEvent("playable:verdict-changed", { detail: "unplayable" }));

    expect(screen.getByAltText("square share card for Echoes of Aster")).toHaveAttribute(
      "src",
      expect.stringContaining("v=1"),
    );
  });

  it("offers download as the fallback when native sharing is unavailable", () => {
    Object.defineProperty(navigator, "share", {
      configurable: true,
      value: undefined,
    });

    render(
      <ShareCard
        gameID="22222222-2222-2222-2222-222222222222"
        gameName="Echoes of Aster"
        initialVerdict="playable"
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: "Share" }));

    expect(screen.getByRole("status")).toHaveTextContent(
      "Native sharing is unavailable here. Download the image instead.",
    );
  });
});
