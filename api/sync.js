import { getCache } from "@vercel/functions";
import { exchange } from "../lib/sync.mjs";

export default async function handler(req, res) {
  res.setHeader("Cache-Control", "private, no-store, max-age=0");
  res.setHeader("X-Content-Type-Options", "nosniff");
  if (req.method !== "POST") return res.status(405).json({ error: "method" });
  const h = req.headers;
  if ((h.origin && h.origin !== "https://" + h.host) || h["sec-fetch-site"] === "cross-site")
    return res.status(403).json({ error: "origin" });
  if (!/^application\/json(?:\s*;|$)/i.test(h["content-type"] || "") || Number(h["content-length"]) > 1536)
    return res.status(400).json({ error: "invalid" });
  try {
    const data = req.body;
    if (!data || JSON.stringify(data).length > 1536) return res.status(400).json({ error: "invalid" });
    const db = getCache({ namespace: "folheia-v1" });
    const ip = String(h["x-vercel-forwarded-for"] || h["x-forwarded-for"] || "")
      .split(",")[0]
      .trim();
    const out = await exchange(db, data, ip);
    return res.status(out.error === "rate" ? 429 : 200).json(out);
  } catch {
    return res.status(503).json({ error: "unavailable" });
  }
}
