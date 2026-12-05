import type { Metadata } from "next";
import { notFound } from "next/navigation";
import GameGallery from "./game-gallery";
import RecommendationButtons from "./recommendation-buttons";
import ShareCard from "./share-card";
import TagProposalForm from "./tag-proposal-form";
import { getGame } from "@/lib/api";

export const dynamic = "force-dynamic";

type GamePageProps = {
  params: Promise<{ id: string }>;
};

export async function generateMetadata({
  params,
}: GamePageProps): Promise<Metadata> {
  const { id } = await params;

  try {
    const game = await getGame(id);
    const verdict = game.communityVerdict
      ? game.communityVerdict === "playable"
        ? "Playable"
        : "Unplayable"
      : "Verdict pending";
    const image = `/api/games/${game.id}/share-card?format=og`;

    return {
      title: `${game.name} — ${verdict} | Playable`,
      description: `See the current community verdict for ${game.name} on Playable.`,
      openGraph: {
        title: `${game.name} is ${verdict}`,
        description: `The current Playable community verdict for ${game.name}.`,
        type: "website",
        images: [
          {
            url: image,
            width: 1200,
            height: 630,
            alt: `${game.name}: ${verdict}`,
          },
        ],
      },
      twitter: {
        card: "summary_large_image",
        title: `${game.name} is ${verdict}`,
        images: [image],
      },
    };
  } catch {
    return { title: "Game not found | Playable" };
  }
}

export default async function GamePage({ params }: GamePageProps) {
  const { id } = await params;
  let game;

  try {
    game = await getGame(id);
  } catch {
    notFound();
  }

  const releaseDate = new Intl.DateTimeFormat("en", {
    year: "numeric",
    month: "long",
    day: "numeric",
    timeZone: "UTC",
  }).format(new Date(`${game.releaseDate}T00:00:00Z`));

  return (
    <main>
      <section className="hero-shell">
        <GameGallery
          gameName={game.name}
          coverImagePath={game.coverImagePath}
          images={game.images}
        />

        <div className="game-intro">
          <p className="eyebrow">Should you play it?</p>
          <h1>{game.name}</h1>
          <p className="game-description">{game.description}</p>

          <RecommendationButtons
            gameID={game.id}
            initialValue={game.recommendation}
            initialVerdict={game.communityVerdict}
          />

          <dl className="game-meta">
            <div>
              <dt>Release</dt>
              <dd>{releaseDate}</dd>
            </div>
            <div>
              <dt>Developer</dt>
              <dd>{game.developer}</dd>
            </div>
            <div>
              <dt>Publisher</dt>
              <dd>{game.publisher}</dd>
            </div>
          </dl>

          <div className="platform-row" aria-label="Available platforms">
            {game.platforms.map((platform) => (
              <span key={platform}>{platform}</span>
            ))}
          </div>
        </div>
      </section>

      <section
        className="content-section tags-section"
        aria-labelledby="mechanics-title"
      >
        <div className="section-heading">
          <div>
            <p className="eyebrow">Community confirmed</p>
            <h2 id="mechanics-title">Mechanics</h2>
          </div>
        </div>
        <TagProposalForm
          gameID={game.id}
          initialMechanics={game.tags}
          initialProposals={game.tagProposals}
        />
      </section>

      <ShareCard
        gameID={game.id}
        gameName={game.name}
        initialVerdict={game.communityVerdict}
      />
    </main>
  );
}
