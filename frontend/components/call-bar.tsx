import { CalendarHeart, Phone } from "lucide-react";
import Link from "next/link";

import { siteConfig } from "@/lib/site-config";

// Bar fixed at the bottom of the screen on phones and tablets (below
// 1024 px): both phone numbers and "Book a Tour", always one tap away.
// The layout adds the same height at the bottom of the page, so the bar
// never hides the end of the footer.
export function CallBar() {
  return (
    <nav
      aria-label="Call or book a tour"
      className="fixed inset-x-0 bottom-0 z-40 border-t bg-background/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden"
    >
      <ul className="mx-auto grid h-16 max-w-xl grid-cols-3 gap-2 px-2 py-2">
        {siteConfig.phones.map((phone) => (
          <li key={phone.tel}>
            <a
              href={`tel:${phone.tel}`}
              className="flex h-full flex-col items-center justify-center rounded-lg border text-primary hover:bg-muted"
            >
              <span className="flex items-center gap-1 text-xs font-medium text-muted-foreground">
                <Phone className="size-3.5 text-primary" aria-hidden />
                Call
              </span>
              <span className="text-sm font-semibold tabular-nums">{phone.local}</span>
            </a>
          </li>
        ))}
        <li>
          <Link
            href={siteConfig.bookTour.href}
            className="flex h-full flex-col items-center justify-center rounded-lg bg-cta text-cta-foreground hover:bg-cta/90"
          >
            <CalendarHeart className="size-4" aria-hidden />
            <span className="text-sm font-semibold">{siteConfig.bookTour.label}</span>
          </Link>
        </li>
      </ul>
    </nav>
  );
}
