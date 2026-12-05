import { NextRequest, NextResponse } from "next/server";
import { PlayableAPIError, setMechanicVote } from "@/lib/api";
import type { TagVote } from "@/lib/types";

export async function PUT(request: NextRequest, context: { params: Promise<{ id: string; tagId: string }> }) {
  const { id, tagId } = await context.params;
  const body = (await request.json()) as { vote?: TagVote };
  if (!body.vote || !["support", "oppose", "neutral"].includes(body.vote)) {
    return NextResponse.json({ error: { code: "invalid_vote", message: "Vote must be support, oppose, or neutral." } }, { status: 400 });
  }
  try {
    const result = await setMechanicVote(id, tagId, body.vote);
    const response = NextResponse.json(result.data);
    if (result.setCookie) response.headers.append("set-cookie", result.setCookie);
    return response;
  } catch (error) {
    const status = error instanceof PlayableAPIError && [400, 404, 429].includes(error.status) ? error.status : 502;
    return NextResponse.json({ error: { code: "upstream_error", message: error instanceof Error ? error.message : "The mechanic vote could not be updated." } }, { status });
  }
}
