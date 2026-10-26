import { revalidateTag } from "next/cache";
import { timingSafeEqual } from "node:crypto";

// Called by the Go service (or an operator) after a source permission changes,
// so a withdrawn source leaves cached pages immediately instead of at expiry.
export async function POST(req: Request) {
  const secret = process.env.FURSA_REVALIDATE_SECRET;
  const given = req.headers.get("x-revalidate-secret") ?? "";
  const expected = Buffer.from(secret ?? "");
  const supplied = Buffer.from(given);
  // Compare byte lengths: equal character counts can have different UTF-8 sizes.
  if (!secret || supplied.length !== expected.length || !timingSafeEqual(supplied, expected)) {
    return Response.json({ error: { code: "UNAUTHORIZED", message_key: "errors.unauthorized" } }, { status: 401 });
  }
  revalidateTag("sources", { expire: 0 });
  return Response.json({ revalidated: ["sources"] });
}
