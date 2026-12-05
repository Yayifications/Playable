"use client";

import Image from "next/image";
import { useEffect, useRef, useState } from "react";

type GameGalleryProps = {
  gameName: string;
  coverImagePath: string;
  images: string[];
};

type GalleryImage = {
  src: string;
  alt: string;
  label: string;
  kind: "cover" | "screenshot";
};

export default function GameGallery({
  gameName,
  coverImagePath,
  images,
}: GameGalleryProps) {
  const galleryImages: GalleryImage[] = [
    {
      src: coverImagePath,
      alt: `${gameName} cover`,
      label: "Cover",
      kind: "cover",
    },
    ...images.map((src, index) => ({
      src,
      alt: `${gameName} gameplay screenshot ${index + 1}`,
      label: `Screenshot ${index + 1}`,
      kind: "screenshot" as const,
    })),
  ];
  const [activeIndex, setActiveIndex] = useState<number | null>(null);
  const closeButtonRef = useRef<HTMLButtonElement>(null);
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const touchStartX = useRef<number | null>(null);

  const isOpen = activeIndex !== null;
  const activeImage = activeIndex === null ? null : galleryImages[activeIndex];

  function openImage(index: number) {
    previousFocusRef.current = document.activeElement as HTMLElement | null;
    setActiveIndex(index);
  }

  function close() {
    setActiveIndex(null);
    window.requestAnimationFrame(() => previousFocusRef.current?.focus());
  }

  function showPrevious() {
    setActiveIndex((current) =>
      current === null
        ? current
        : (current - 1 + galleryImages.length) % galleryImages.length,
    );
  }

  function showNext() {
    setActiveIndex((current) =>
      current === null ? current : (current + 1) % galleryImages.length,
    );
  }

  useEffect(() => {
    if (!isOpen) return;

    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    closeButtonRef.current?.focus();

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        setActiveIndex(null);
        window.requestAnimationFrame(() => previousFocusRef.current?.focus());
      }
      if (event.key === "ArrowLeft") {
        setActiveIndex((current) =>
          current === null
            ? current
            : (current - 1 + galleryImages.length) % galleryImages.length,
        );
      }
      if (event.key === "ArrowRight") {
        setActiveIndex((current) =>
          current === null ? current : (current + 1) % galleryImages.length,
        );
      }
    }

    window.addEventListener("keydown", handleKeyDown);
    return () => {
      document.body.style.overflow = previousOverflow;
      window.removeEventListener("keydown", handleKeyDown);
    };
  }, [isOpen, galleryImages.length]);

  function handleTouchEnd(event: React.TouchEvent) {
    if (touchStartX.current === null) return;
    const distance = event.changedTouches[0].clientX - touchStartX.current;
    touchStartX.current = null;

    if (Math.abs(distance) < 50) return;
    if (distance > 0) showPrevious();
    else showNext();
  }

  return (
    <>
      <div className="game-media">
        <div className="cover-wrap">
          <button
            className="gallery-trigger cover-trigger"
            type="button"
            onClick={() => openImage(0)}
            aria-label={`Open ${gameName} cover`}
          >
            <Image
              className="cover-image"
              src={coverImagePath}
              alt={`${gameName} cover`}
              width={720}
              height={960}
              priority
            />
          </button>
        </div>

        <div className="hero-gallery" aria-label={`${gameName} screenshots`}>
          {images.map((imagePath, index) => (
            <button
              className="gallery-trigger screenshot-trigger"
              type="button"
              key={imagePath}
              onClick={() => openImage(index + 1)}
              aria-label={`Open ${gameName} gameplay screenshot ${index + 1}`}
            >
              <Image
                src={imagePath}
                alt={`${gameName} gameplay screenshot ${index + 1}`}
                width={1200}
                height={700}
              />
            </button>
          ))}
        </div>
      </div>

      {activeImage && activeIndex !== null ? (
        <div
          className="lightbox"
          role="dialog"
          aria-modal="true"
          aria-label={`${gameName} image viewer`}
          onClick={close}
        >
          <button
            ref={closeButtonRef}
            className="lightbox-close"
            type="button"
            onClick={close}
            aria-label="Close image viewer"
          >
            <span aria-hidden="true">X</span>
          </button>

          <div
            className="lightbox-stage"
            onClick={(event) => {
              event.stopPropagation();
              if (event.target === event.currentTarget) close();
            }}
            onTouchStart={(event) => {
              touchStartX.current = event.touches[0].clientX;
            }}
            onTouchEnd={handleTouchEnd}
          >
            {galleryImages.length > 1 ? (
              <button
                className="lightbox-navigation lightbox-previous"
                type="button"
                onClick={showPrevious}
              >
                Previous
              </button>
            ) : null}

            <div className={`lightbox-image-frame ${activeImage.kind}`}>
              <Image
                key={activeImage.src}
                src={activeImage.src}
                alt={activeImage.alt}
                fill
                sizes="100vw"
                priority
              />
            </div>

            {galleryImages.length > 1 ? (
              <button
                className="lightbox-navigation lightbox-next"
                type="button"
                onClick={showNext}
              >
                Next
              </button>
            ) : null}
          </div>

          <div className="lightbox-caption" aria-live="polite">
            <strong>{gameName}</strong>
            <span>
              {activeImage.label} / {activeIndex + 1} of {galleryImages.length}
            </span>
          </div>
        </div>
      ) : null}
    </>
  );
}
