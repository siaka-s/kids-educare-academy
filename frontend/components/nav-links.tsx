"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "cn";

import { siteConfig } from "@/lib/site-config";

type NavLinksProps = {
  /** "row" in the desktop header, "column" in the mobile menu. */
  layout: "row" | "column";
  /** Called after a link is chosen (closes the mobile menu). */
  onNavigate?: () => void;
};

// The main menu links. The current page is highlighted and announced to
// screen readers (aria-current).
export function NavLinks({ layout, onNavigate }: NavLinksProps) {
  const pathname = usePathname();

  return (
    <ul className={cn("flex", layout === "row" ? "w-full items-center justify-evenly gap-2" : "flex-col gap-1")}>
      {siteConfig.nav.map((link) => {
        const active = link.href === "/" ? pathname === "/" : pathname.startsWith(link.href);
        return (
          <li key={link.href}>
            <Link
              href={link.href}
              onClick={onNavigate}
              aria-current={active ? "page" : undefined}
              className={cn(
                "block rounded-lg font-medium transition-colors hover:bg-muted hover:text-primary",
                layout === "row" ? "px-3 py-2 text-base xl:text-lg" : "px-3 py-3 text-lg",
                active ? "text-primary" : "text-foreground",
                active && layout === "row" && "underline decoration-2 underline-offset-8",
                active && layout === "column" && "bg-muted",
              )}
            >
              {link.label}
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
