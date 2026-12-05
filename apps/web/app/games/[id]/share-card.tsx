"use client";

import { useEffect, useMemo, useState } from "react";
import type { Recommendation } from "@/lib/types";

type CardFormat = "square" | "vertical";

type ShareCardProps = {
  gameID: string;
  gameName: string;
  initialVerdict: Recommendation | null;
};

export default function ShareCard({ gameID, gameName, initialVerdict }: ShareCardProps) {
  const [format, setFormat] = useState<CardFormat>("square");
  const [verdict, setVerdict] = useState(initialVerdict);
  const [version, setVersion] = useState(0);
  const [message, setMessage] = useState("Choose a format, then download or share the image.");

  useEffect(() => {
    function updateVerdict(event: Event) {
      const nextVerdict = (event as CustomEvent<Recommendation | null>).detail;
      setVerdict(nextVerdict);
      setVersion((current) => current + 1);
    }

    window.addEventListener("playable:verdict-changed", updateVerdict);
    return () => window.removeEventListener("playable:verdict-changed", updateVerdict);
  }, []);

  const cardPath = useMemo(
    () => `/api/games/${gameID}/share-card?format=${format}&v=${version}`,
    [format, gameID, version],
  );

  async function getCardFile() {
    const response = await fetch(cardPath, { cache: "no-store" });
    if (!response.ok) {
      throw new Error("Could not generate the image.");
    }
    const blob = await response.blob();
    return new File([blob], `${gameName.toLowerCase().replace(/[^a-z0-9]+/g, "-")}-${format}.png`, {
      type: "image/png",
    });
  }

  async function download() {
    setMessage("Generating your image...");
    try {
      const file = await getCardFile();
      const url = URL.createObjectURL(file);
      const link = document.createElement("a");
      link.href = url;
      link.download = file.name;
      link.click();
      URL.revokeObjectURL(url);
      setMessage("Image downloaded with the current community verdict.");
    } catch {
      setMessage("We could not generate the image. Try again.");
    }
  }

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setMessage("Game link copied.");
    } catch {
      setMessage("Copy is unavailable. You can copy the address from your browser.");
    }
  }

  async function share() {
    if (!navigator.share) {
      setMessage("Native sharing is unavailable here. Download the image instead.");
      return;
    }

    setMessage("Preparing the share card...");
    try {
      const file = await getCardFile();
      const shareData: ShareData = {
        title: `${gameName} is ${verdict ?? "awaiting a verdict"} on Playable`,
        text: `See the current community verdict for ${gameName} on Playable.`,
        url: window.location.href,
      };

      if (navigator.canShare?.({ files: [file] })) {
        shareData.files = [file];
      }

      await navigator.share(shareData);
      setMessage("Share menu opened.");
    } catch (error) {
      if ((error as DOMException).name !== "AbortError") {
        setMessage("Sharing did not finish. You can download the image instead.");
      }
    }
  }

  return (
    <section className="content-section share-section" aria-labelledby="share-title">
      <div className="share-copy">
        <p className="eyebrow">Made for sharing</p>
        <h2 id="share-title">Share the verdict</h2>
        <p>
          Generate a snapshot with the Playable logo, the game, and the community verdict as it
          stands right now.
        </p>

        <div className="share-format" aria-label="Share card format">
          <button type="button" aria-pressed={format === "square"} onClick={() => setFormat("square")}>
            Square
            <small>1080 × 1080</small>
          </button>
          <button type="button" aria-pressed={format === "vertical"} onClick={() => setFormat("vertical")}>
            Vertical
            <small>1080 × 1920</small>
          </button>
        </div>

        <div className="share-actions">
          <button className="share-primary" type="button" onClick={download}>Download image</button>
          <button type="button" onClick={share}>Share</button>
          <button type="button" onClick={copyLink}>Copy link</button>
        </div>
        <p className="share-message" role="status">{message}</p>
      </div>

      <div className={`share-preview share-preview-${format}`}>
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src={cardPath} alt={`${format} share card for ${gameName}`} />
      </div>
    </section>
  );
}
