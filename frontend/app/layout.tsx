import type { Metadata } from "next";
import { Fredoka, Nunito } from "next/font/google";
import { CallBar } from "@/components/call-bar";
import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";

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

export const metadata: Metadata = {
  title: "Kids Educare Academy",
  description: "Child care in Etna, Ohio.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      className={`${nunito.variable} ${fredoka.variable} h-full antialiased`}
    >
      {/* Bottom padding below 1024 px: room for the fixed call bar. */}
      <body className="min-h-full flex flex-col pb-[calc(4rem+env(safe-area-inset-bottom))] lg:pb-0">
        <SiteHeader />
        {children}
        <SiteFooter />
        <CallBar />
      </body>
    </html>
  );
}
