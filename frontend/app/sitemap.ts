import type { MetadataRoute } from "next";

import { siteUrl } from "@/lib/seo";
import { siteConfig } from "@/lib/site-config";

// sitemap.xml: the public pages, built from the menu so a new page in
// site-config is listed automatically.
export default function sitemap(): MetadataRoute.Sitemap {
  const paths = [
    ...siteConfig.nav.map((link) => link.href),
    siteConfig.bookTour.href,
    siteConfig.privacyPolicy.href,
  ];
  return [...new Set(paths)].map((path) => ({
    url: `${siteUrl}${path === "/" ? "" : path}`,
    changeFrequency: path === "/reviews" ? "weekly" : "monthly",
    priority: path === "/" ? 1 : path === siteConfig.privacyPolicy.href ? 0.3 : 0.8,
  }));
}
