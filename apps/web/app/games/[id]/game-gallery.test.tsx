import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import GameGallery from "./game-gallery";

vi.mock("next/image", () => ({
  default: (props: React.ImgHTMLAttributes<HTMLImageElement> & { fill?: boolean; priority?: boolean }) => {
    const imageProps = { ...props };
    delete imageProps.fill;
    delete imageProps.priority;
    return createElement("img", imageProps);
  },
}));

const props = {
  gameName: "Test Game",
  coverImagePath: "/cover.jpg",
  images: ["/one.jpg", "/two.jpg"],
};

describe("GameGallery", () => {
  afterEach(() => {
    cleanup();
    document.body.style.overflow = "";
  });

  it("opens any image and navigates through the complete gallery", () => {
    render(<GameGallery {...props} />);

    fireEvent.click(
      screen.getByRole("button", {
        name: "Open Test Game gameplay screenshot 1",
      }),
    );

    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByText("Screenshot 1 / 2 of 3")).toBeInTheDocument();
    expect(document.body).toHaveStyle({ overflow: "hidden" });

    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    expect(screen.getByText("Screenshot 2 / 3 of 3")).toBeInTheDocument();

    fireEvent.keyDown(window, { key: "ArrowRight" });
    expect(screen.getByText("Cover / 1 of 3")).toBeInTheDocument();
  });

  it("closes from the close control and Escape", () => {
    render(<GameGallery {...props} />);
    const openCover = screen.getByRole("button", {
      name: "Open Test Game cover",
    });

    fireEvent.click(openCover);
    fireEvent.click(screen.getByRole("button", { name: "Close image viewer" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    fireEvent.click(openCover);
    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});
