import type { MetadataRoute } from "next";
import { siteUrl } from "@/lib/site";

export default function robots(): MetadataRoute.Robots {
  // Private workspace routes will live under /app and must never be indexed.
  return {
    rules: { userAgent: "*", allow: "/", disallow: ["/app/", "/ar/app/", "/en/app/", "/api/"] },
    sitemap: `${siteUrl}/sitemap.xml`,
  };
}
