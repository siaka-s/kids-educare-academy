import type { Metadata } from "next";
import { Fredoka, Nunito } from "next/font/google";

import { analyticsEnabled, consentHeadScript } from "@/lib/analytics";
import { siteUrl } from "@/lib/seo";
import { siteConfig } from "@/lib/site-config";

import "./globals.css";

// Fonts are downloaded at build time and served by the site itself:
// visitors never contact Google. Fredoka for headings, Nunito for text.
const nunito = Nunito({
  variable: "--font-nunito",
  subsets: ["latin"],
});

const fredoka = Fredoka({
  variable: "--font-fredoka",
  subsets: ["latin"],
});

// Defaults for every page. metadataBase turns the relative links of the
// pages (canonical, Open Graph) into full addresses on the real domain.
export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: { template: `%s | ${siteConfig.name}`, default: siteConfig.name },
  description: siteConfig.tagline,
  applicationName: siteConfig.name,
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      className={`${nunito.variable} ${fredoka.variable} h-full antialiased`}
      // The head script below may add data-consent-chosen before React starts.
      suppressHydrationWarning
    >
      {analyticsEnabled && (
        <head>
          <script dangerouslySetInnerHTML={{ __html: consentHeadScript }} />
        </head>
      )}
      {/* Public pages: app/(site)/layout.tsx. Admin: app/admin/layout.tsx. */}
      <body className="flex min-h-full flex-col">{children}</body>
    </html>
  );
}
