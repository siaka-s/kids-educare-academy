"use client";

import { CalendarCheck, ChevronRight } from "lucide-react";
import Link from "next/link";

import { useAdmin } from "@/components/admin/admin-shell";

// Temporary home of the admin area; the dashboard with counts comes later.
export function AdminWelcome() {
  const admin = useAdmin();
  return (
    <>
      <h1 className="text-2xl text-primary md:text-3xl">Welcome, {admin.username}</h1>
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <Link
          href="/admin/tours"
          className="flex min-h-20 items-center gap-4 rounded-2xl bg-background p-5 transition-colors hover:bg-muted"
        >
          <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-sky-soft text-primary">
            <CalendarCheck className="size-5" aria-hidden />
          </span>
          <span className="flex flex-1 flex-col">
            <span className="text-lg font-semibold text-primary">Tour requests</span>
            <span className="text-muted-foreground">Confirm or decline visits</span>
          </span>
          <ChevronRight className="size-5 text-muted-foreground" aria-hidden />
        </Link>
      </div>
    </>
  );
}
