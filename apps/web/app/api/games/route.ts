import { NextRequest, NextResponse } from "next/server";

const apiURL = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

export async function GET(request: NextRequest) {
  const response = await fetch(`${apiURL}/api/v1/games?${request.nextUrl.searchParams.toString()}`, { cache: "no-store" });
  const body = await response.json().catch(() => ({ error: { message: "Search failed." } }));
  return NextResponse.json(body, { status: response.status });
}
