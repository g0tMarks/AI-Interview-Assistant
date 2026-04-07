import { NextResponse } from "next/server";

type BackendStudent = {
  studentId: string;
  displayName: string;
  email: string;
};

const API_BASE_URL = process.env.BACKEND_API_BASE_URL ?? "http://localhost:8080";

export async function GET() {
  try {
    const res = await fetch(`${API_BASE_URL}/students`, {
      method: "GET",
      headers: { Accept: "application/json" },
      cache: "no-store",
    });

    if (!res.ok) {
      return NextResponse.json(
        { error: "Failed to fetch students from backend." },
        { status: res.status },
      );
    }

    const data: BackendStudent[] = await res.json();
    return NextResponse.json(data);
  } catch {
    return NextResponse.json(
      { error: "Unable to reach backend API." },
      { status: 502 },
    );
  }
}
