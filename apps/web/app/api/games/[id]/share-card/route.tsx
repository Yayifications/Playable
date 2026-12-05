import { ImageResponse } from "next/og";
import { readFile } from "node:fs/promises";
import path from "node:path";
import { getGame } from "@/lib/api";

export const dynamic = "force-dynamic";

type ShareCardFormat = "square" | "vertical" | "og";

const sizes: Record<ShareCardFormat, { width: number; height: number }> = {
  square: { width: 1080, height: 1080 },
  vertical: { width: 1080, height: 1920 },
  og: { width: 1200, height: 630 },
};

function isFormat(value: string | null): value is ShareCardFormat {
  return value === "square" || value === "vertical" || value === "og";
}

async function resolveImageSource(imagePath: string, origin: string): Promise<string> {
  if (!imagePath.startsWith("/")) {
    return new URL(imagePath, origin).toString();
  }

  const publicRoot = path.resolve(process.cwd(), "public");
  const filePath = path.resolve(publicRoot, `.${imagePath}`);
  if (!filePath.startsWith(`${publicRoot}${path.sep}`)) {
    throw new Error("Invalid local image path.");
  }

  const extension = path.extname(filePath).toLowerCase();
  const mimeTypes: Record<string, string> = {
    ".avif": "image/avif",
    ".jpg": "image/jpeg",
    ".jpeg": "image/jpeg",
    ".png": "image/png",
    ".svg": "image/svg+xml",
    ".webp": "image/webp",
  };
  const mimeType = mimeTypes[extension];
  if (!mimeType) {
    throw new Error("Unsupported image type.");
  }

  const image = await readFile(filePath);
  return `data:${mimeType};base64,${image.toString("base64")}`;
}

export async function GET(
  request: Request,
  { params }: { params: Promise<{ id: string }> },
) {
  const { id } = await params;
  const requestURL = new URL(request.url);
  const requestedFormat = requestURL.searchParams.get("format");
  const format = isFormat(requestedFormat) ? requestedFormat : "square";

  let game;
  try {
    game = await getGame(id);
  } catch {
    return Response.json(
      { error: { message: "Could not generate the share card." } },
      { status: 404 },
    );
  }

  const size = sizes[format];
  const isVertical = format === "vertical";
  const isOpenGraph = format === "og";
  const accent = game.communityVerdict === "unplayable" ? "#ff735d" : "#bdff3c";
  const verdict = game.communityVerdict
    ? game.communityVerdict === "playable"
      ? "PLAYABLE"
      : "UNPLAYABLE"
    : "VERDICT PENDING";
  const [gameImage, coverImage] = await Promise.all([
    resolveImageSource(game.images[0] ?? game.coverImagePath, requestURL.origin),
    resolveImageSource(game.coverImagePath, requestURL.origin),
  ]);

  return new ImageResponse(
    (
      <div
        style={{
          display: "flex",
          position: "relative",
          width: "100%",
          height: "100%",
          boxSizing: "border-box",
          overflow: "hidden",
          background: "#070910",
          color: "#f6f7fb",
          fontFamily: "Arial, sans-serif",
        }}
      >
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          src={gameImage}
          alt=""
          width={size.width}
          height={size.height}
          style={{
            position: "absolute",
            width: "100%",
            height: "100%",
            objectFit: "cover",
            opacity: 0.42,
          }}
        />
        <div
          style={{
            display: "flex",
            position: "absolute",
            width: "100%",
            height: "100%",
            boxSizing: "border-box",
            background: isVertical
              ? "linear-gradient(180deg, rgba(7,9,16,0.18) 0%, rgba(7,9,16,0.82) 46%, #070910 78%)"
              : "linear-gradient(90deg, rgba(7,9,16,0.97) 0%, rgba(7,9,16,0.74) 54%, rgba(7,9,16,0.3) 100%)",
          }}
        />

        <div
          style={{
            display: "flex",
            flexDirection: "column",
            justifyContent: "space-between",
            position: "relative",
            width: "100%",
            height: "100%",
            boxSizing: "border-box",
            padding: isOpenGraph ? "54px 64px" : isVertical ? "86px 76px" : "68px",
          }}
        >
          <div
            style={{
              display: "flex",
              width: "100%",
              alignItems: "center",
              justifyContent: "space-between",
              fontSize: isOpenGraph ? 25 : 31,
              fontWeight: 900,
              letterSpacing: "0.16em",
            }}
          >
            <div style={{ display: "flex" }}>
              PLAYABLE<span style={{ color: "#bdff3c" }}>.</span>
            </div>
            <div style={{ color: "#c8ccda", fontSize: isOpenGraph ? 17 : 20 }}>
              COMMUNITY VERDICT
            </div>
          </div>

          <div
            style={{
              display: "flex",
              ...(isVertical
                ? { position: "absolute", top: 620, right: 76, left: 76 }
                : { position: "relative", width: "100%" }),
              flexDirection: isVertical ? "column" : "row",
              alignItems: isVertical ? "center" : "flex-end",
              gap: isVertical ? 28 : 54,
            }}
          >
            {!isOpenGraph && (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={coverImage}
                alt=""
                width={isVertical ? 330 : 300}
                height={isVertical ? 440 : 400}
                style={{
                  width: isVertical ? 330 : 300,
                  height: isVertical ? 440 : 400,
                  border: `3px solid ${accent}`,
                  boxShadow: "18px 22px 0 rgba(7,9,16,0.7)",
                  objectFit: "cover",
                }}
              />
            )}
            <div
              style={{
                display: "flex",
                flex: isVertical ? "none" : 1,
                width: isVertical ? "100%" : "auto",
                flexDirection: "column",
                alignItems: isVertical ? "center" : "flex-start",
                paddingBottom: isOpenGraph ? 4 : 10,
              }}
            >
              <div
                style={{
                  display: "flex",
                  marginBottom: isOpenGraph ? 20 : isVertical ? 16 : 26,
                  color: "#d9ddea",
                  fontSize: isOpenGraph ? 25 : isVertical ? 26 : 30,
                  fontWeight: 700,
                  letterSpacing: "0.05em",
                  textAlign: isVertical ? "center" : "left",
                }}
              >
                {game.name}
              </div>
              <div
                style={{
                  display: "flex",
                  color: accent,
                  fontSize: isOpenGraph ? 82 : isVertical ? 88 : 94,
                  fontWeight: 950,
                  letterSpacing: "-0.055em",
                  lineHeight: 0.9,
                  textAlign: isVertical ? "center" : "left",
                  textTransform: "uppercase",
                }}
              >
                {verdict}
              </div>
              <div
                style={{
                  display: "flex",
                  width: isOpenGraph ? 410 : 500,
                  height: 9,
                  marginTop: isOpenGraph ? 28 : isVertical ? 24 : 38,
                  background: accent,
                }}
              />
            </div>
          </div>
        </div>
      </div>
    ),
    {
      ...size,
      headers: {
        "Cache-Control": "no-store, max-age=0",
      },
    },
  );
}
