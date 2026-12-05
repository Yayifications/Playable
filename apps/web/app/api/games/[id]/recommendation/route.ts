import { NextRequest, NextResponse } from "next/server";
import { saveRecommendation } from "@/lib/api";
import type { Recommendation } from "@/lib/types";

type RouteContext = {
  params: Promise<{ id: string }>;
};

export async function PUT(request: NextRequest, context: RouteContext) {
  const { id } = await context.params;
  const body = (await request.json()) as { recommendation?: Recommendation };

  if (body.recommendation !== "playable" && body.recommendation !== "unplayable") {
    return NextResponse.json(
      { error: { code: "invalid_recommendation", message: "Recommendation must be playable or unplayable." } },
      { status: 400 },
    );
  }

  try {
    const result = await saveRecommendation(id, body.recommendation);
    const response = NextResponse.json(result.data);
    if (result.setCookie) response.headers.append("set-cookie", result.setCookie);
    return response;
  } catch {
    return NextResponse.json(
      { error: { code: "upstream_error", message: "The recommendation could not be saved." } },
      { status: 502 },
    );
  }
}
