import { NextRequest, NextResponse } from "next/server";
import { PlayableAPIError, reportTagProposal } from "@/lib/api";

type RouteContext = { params: Promise<{ id: string; proposalId: string }> };

export async function POST(request: NextRequest, context: RouteContext) {
  const { id, proposalId } = await context.params;
  const body = (await request.json()) as { reason?: "spoiler" | "inappropriate" };
  if (body.reason !== "spoiler" && body.reason !== "inappropriate") {
    return NextResponse.json({ error: { code: "invalid_report_reason", message: "Choose spoiler or inappropriate." } }, { status: 400 });
  }
  try {
    const result = await reportTagProposal(id, proposalId, body.reason);
    const response = NextResponse.json(result.data);
    if (result.setCookie) response.headers.append("set-cookie", result.setCookie);
    return response;
  } catch (error) {
    const status = error instanceof PlayableAPIError && [400, 404, 429].includes(error.status) ? error.status : 502;
    return NextResponse.json({ error: { code: "upstream_error", message: error instanceof Error ? error.message : "The report could not be saved." } }, { status });
  }
}
