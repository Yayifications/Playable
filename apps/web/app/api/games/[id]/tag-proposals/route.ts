import { NextRequest, NextResponse } from "next/server";
import { PlayableAPIError, saveTagProposal } from "@/lib/api";

type RouteContext = {
  params: Promise<{ id: string }>;
};

export async function POST(request: NextRequest, context: RouteContext) {
  const { id } = await context.params;
  const body = (await request.json()) as { name?: string };
  const name = body.name?.trim() ?? "";

  if (name.length < 2 || name.length > 40) {
    return NextResponse.json(
      { error: { code: "invalid_tag", message: "Tag must contain between 2 and 40 characters." } },
      { status: 400 },
    );
  }

  try {
    const result = await saveTagProposal(id, name);
    const response = NextResponse.json(result.data, { status: 201 });
    if (result.setCookie) response.headers.append("set-cookie", result.setCookie);
    return response;
  } catch (error) {
    const status = error instanceof PlayableAPIError && [400, 404, 409].includes(error.status)
      ? error.status
      : 502;
    return NextResponse.json(
      {
        error: {
          code: "upstream_error",
          message: error instanceof Error ? error.message : "The tag proposal could not be saved.",
        },
      },
      { status },
    );
  }
}
