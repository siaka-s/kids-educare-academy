import type { MetadataRoute } from "next";

import { siteUrl } from "@/lib/seo";

// robots.txt: everything public may be indexed, except the admin area and
// the API (the admin pages are also marked noindex).
export default function robots(): MetadataRoute.Robots {
  return {
    rules: { userAgent: "*", allow: "/", disallow: ["/admin", "/api/"] },
    sitemap: `${siteUrl}/sitemap.xml`,
  };
}
