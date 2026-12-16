"use client";

import { CalendarCheck, ChevronRight, ClipboardList, MessageSquare, Star, type LucideIcon } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";

import { useAdmin, useSessionExpiredRedirect } from "@/components/admin/admin-shell";
import { StatusBadge } from "@/components/admin/request-parts";
import { api } from "@/lib/api";

type Counts = { tours: number; enrollments: number; contacts: number; reviews: number };

type Section = {
  href: string;
  title: string;
  text: string;
  icon: LucideIcon;
  /** Which count to show, and what it counts. */
  count: keyof Counts;
  word: "pending" | "new";
};

const sections: Section[] = [
  { href: "/admin/tours", title: "Tour requests", text: "Confirm or decline visits", icon: CalendarCheck, count: "tours", word: "pending" },
  { href: "/admin/enrollments", title: "Enrollment inquiries", text: "Parents asking for a place", icon: ClipboardList, count: "enrollments", word: "new" },
  { href: "/admin/messages", title: "Messages", text: "Questions from the Contact page", icon: MessageSquare, count: "contacts", word: "new" },
  { href: "/admin/reviews", title: "Reviews", text: "Publish or reject parents' reviews", icon: Star, count: "reviews", word: "pending" },
];

/**
 * What is waiting for her. Each list already returns its total for a
 * status: one item per list is asked for, only to read that total.
 */
function fetchCounts(): Promise<Counts> {
  const one = { limit: 1 } as const;
  return Promise.all([
    api.admin.tours({ ...one, status: "pending" }),
    api.admin.enrollments({ ...one, status: "new" }),
    api.admin.contacts({ ...one, status: "new" }),
    api.admin.reviews({ ...one, status: "pending" }),
  ]).then(([tours, enrollments, contacts, reviews]) => ({
    tours: tours.total,
    enrollments: enrollments.total,
    contacts: contacts.total,
    reviews: reviews.total,
  }));
}

// Admin home (dashboard): one card per section, with what is waiting.
// Mobile first: one column; two from md, four from xl.
export function AdminWelcome() {
  const admin = useAdmin();
  const sessionExpired = useSessionExpiredRedirect();
  const [counts, setCounts] = useState<Counts | null>(null);
  const [failed, setFailed] = useState(false);

  // Reloaded each time she comes back to this page.
  useEffect(() => {
    let cancelled = false;
    fetchCounts()
      .then((c) => {
        if (!cancelled) setCounts(c);
      })
      .catch((err: unknown) => {
        if (!cancelled && !sessionExpired(err)) setFailed(true);
      });
    return () => {
      cancelled = true;
    };
  }, [sessionExpired]);

  return (
    <>
      <h1 className="text-2xl text-primary md:text-3xl">Welcome, {admin.username}</h1>
      {failed && (
        <p role="alert" className="text-muted-foreground">
          The numbers could not be loaded. Open a section to see its requests.
        </p>
      )}
      <ul className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        {sections.map(({ href, title, text, icon: Icon, count, word }) => {
          const n = counts?.[count];
          return (
            <li key={href}>
              <Link
                href={href}
                className="flex h-full min-h-24 items-center gap-4 rounded-2xl bg-background p-5 transition-colors hover:bg-muted"
              >
                <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-sky-soft text-primary">
                  <Icon className="size-5" aria-hidden />
                </span>
                <span className="flex min-w-0 flex-1 flex-col gap-1">
                  <span className="text-lg font-semibold text-primary">{title}</span>
                  <span className="text-muted-foreground">{text}</span>
                  {n === undefined ? (
                    !failed && <span className="h-7 w-24 animate-pulse rounded-full bg-muted motion-reduce:animate-none" aria-hidden />
                  ) : n > 0 ? (
                    <span className="flex">
                      <StatusBadge label={`${n} ${word}`} tone="waiting" />
                    </span>
                  ) : (
                    <span className="text-sm text-muted-foreground">Nothing waiting</span>
                  )}
                </span>
                <ChevronRight className="size-5 shrink-0 text-muted-foreground" aria-hidden />
              </Link>
            </li>
          );
        })}
      </ul>
    </>
  );
}
