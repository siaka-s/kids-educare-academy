import type { Metadata } from "next";
import { Fredoka, Nunito } from "next/font/google";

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
      {/* Public pages: app/(site)/layout.tsx. Admin: app/admin/layout.tsx. */}
      <body className="flex min-h-full flex-col">{children}</body>
    </html>
  );
}
