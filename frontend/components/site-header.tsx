import Image from "next/image";
import Link from "next/link";

import { BookTourButton } from "@/components/book-tour-button";
import { MobileMenu } from "@/components/mobile-menu";
import { NavLinks } from "@/components/nav-links";
import { siteConfig } from "@/lib/site-config";

// Header of every public page: logo, menu, "Book a Tour".
// Below the lg breakpoint (1024 px), the menu moves into a slide-in panel.
export function SiteHeader() {
  return (
    <header className="sticky top-0 z-40 border-b bg-background/95 backdrop-blur supports-backdrop-filter:bg-background/80">
      <div className="page-container flex h-16 items-center justify-between gap-4 md:h-20">
        <Link href="/" className="rounded-lg">
          {/* The logo alone carries the name: its alt text says it. */}
          <Image
            src="/brand/logo-mark.png"
            alt={`${siteConfig.name}, home`}
            width={735}
            height={625}
            priority
            className="h-12 w-auto md:h-16"
          />
        </Link>

        {/* The menu fills the space between logo and button, links evenly spread. */}
        <nav aria-label="Main" className="hidden flex-1 lg:block lg:px-4 xl:px-10">
          <NavLinks layout="row" />
        </nav>

        <div className="flex items-center gap-2">
          <BookTourButton size="default" className="hidden lg:inline-flex" />
          <div className="lg:hidden">
            <MobileMenu />
          </div>
        </div>
      </div>
    </header>
  );
}
