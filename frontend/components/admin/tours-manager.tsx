"use client";

import { Inbox, LoaderCircle } from "lucide-react";
import { useEffect, useState, useSyncExternalStore } from "react";
import { cn } from "cn";

import { useSessionExpiredRedirect } from "@/components/admin/admin-shell";
import { TourCard } from "@/components/admin/tour-card";
import { Button } from "@/components/ui/button";
import { ApiError, api, type TourRequest, type TourStatus } from "@/lib/api";
import { ohioDate } from "@/lib/dates";

const PAGE_SIZE = 20;

type Filter = TourStatus | "all";

const filters: { value: Filter; label: string }[] = [
  { value: "pending", label: "Pending" },
  { value: "confirmed", label: "Confirmed" },
  { value: "declined", label: "Declined" },
  { value: "all", label: "All" },
];

const emptyMessages: Record<Filter, string> = {
  pending: "No request waiting for an answer.",
  confirmed: "No confirmed visit.",
  declined: "No declined request.",
  all: "No tour request yet.",
};

/** The list loaded for one filter. */
type Loaded = { filter: Filter; tours: TourRequest[]; total: number };

const noSubscribe = () => () => {};

function fetchPage(filter: Filter, offset: number) {
  return api.admin.tours({ status: filter === "all" ? undefined : filter, limit: PAGE_SIZE, offset });
}

// Tour requests, newest first, filtered by status.
export function ToursManager() {
  const [filter, setFilter] = useState<Filter>("pending");
  const [loaded, setLoaded] = useState<Loaded | null>(null);
  const [error, setError] = useState<{ filter: Filter; message: string } | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const sessionExpired = useSessionExpiredRedirect();
  const today = useSyncExternalStore(noSubscribe, () => ohioDate(), () => undefined);

  // Loads the first page whenever the filter changes. "Loading" is derived
  // (the list shown is for another filter), not stored.
  useEffect(() => {
    let cancelled = false;
    fetchPage(filter, 0)
      .then((page) => {
        if (!cancelled) setLoaded({ filter, tours: page.tours, total: page.total });
      })
      .catch((err: unknown) => {
        if (cancelled || sessionExpired(err)) return;
        setError({ filter, message: err instanceof ApiError ? err.message : "Something went wrong." });
      });
    return () => {
      cancelled = true;
    };
  }, [filter, sessionExpired]);

  async function loadMore() {
    if (!loaded) return;
    setLoadingMore(true);
    try {
      const page = await fetchPage(loaded.filter, loaded.tours.length);
      setLoaded({ ...loaded, tours: [...loaded.tours, ...page.tours], total: page.total });
    } catch (err) {
      if (!sessionExpired(err)) {
        setError({ filter: loaded.filter, message: err instanceof ApiError ? err.message : "Something went wrong." });
      }
    } finally {
      setLoadingMore(false);
    }
  }

  function chooseFilter(next: Filter) {
    setError(null);
    setFilter(next);
  }

  // A decided request stays in the list (with its new status) until the
  // list is reloaded, so she sees what she just did.
  function replaceTour(updated: TourRequest) {
    setLoaded((current) =>
      current && { ...current, tours: current.tours.map((t) => (t.id === updated.id ? updated : t)) },
    );
  }

  const current = loaded?.filter === filter ? loaded : null;
  const currentError = error?.filter === filter ? error.message : null;

  return (
    <>
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl text-primary md:text-3xl">Tour requests</h1>
        <p className="text-muted-foreground">
          Parents suggest a day; you confirm a time with them, then record it here.
        </p>
      </div>

      {/* Two by two on phones, one row from md. */}
      <div role="group" aria-label="Show" className="grid grid-cols-2 gap-2 md:flex md:flex-wrap">
        {filters.map((f) => (
          <Button
            key={f.value}
            variant={filter === f.value ? "default" : "outline"}
            size="lg"
            aria-pressed={filter === f.value}
            onClick={() => chooseFilter(f.value)}
            className={cn("h-11 text-base md:min-w-32", filter !== f.value && "bg-background")}
          >
            {f.label}
          </Button>
        ))}
      </div>

      {currentError ? (
        <div role="alert" className="flex flex-col items-start gap-3 rounded-2xl bg-background p-5">
          <p className="font-semibold text-destructive">{currentError}</p>
          <Button size="lg" onClick={() => window.location.reload()}>
            Try again
          </Button>
        </div>
      ) : !current ? (
        <p role="status" className="flex items-center gap-2 text-muted-foreground">
          <LoaderCircle className="size-5 animate-spin motion-reduce:animate-none" aria-hidden />
          Loading…
        </p>
      ) : current.tours.length === 0 ? (
        <div className="flex flex-col items-center gap-2 rounded-2xl bg-background p-8 text-center">
          <Inbox className="size-8 text-muted-foreground" aria-hidden />
          <p className="text-muted-foreground">{emptyMessages[filter]}</p>
        </div>
      ) : (
        <>
          <p className="text-muted-foreground" aria-live="polite">
            {current.total} {current.total === 1 ? "request" : "requests"}
          </p>
          {/* One column on phones; two from xl, on wide screens. */}
          <ul className="grid gap-4 xl:grid-cols-2">
            {current.tours.map((tour) => (
              <li key={tour.id}>
                <TourCard tour={tour} today={today} onChange={replaceTour} />
              </li>
            ))}
          </ul>
          {current.tours.length < current.total && (
            <Button
              variant="outline"
              size="lg"
              className="h-12 self-center bg-background text-base"
              onClick={() => void loadMore()}
              disabled={loadingMore}
            >
              {loadingMore ? "Loading…" : `Show more (${current.total - current.tours.length} left)`}
            </Button>
          )}
        </>
      )}
    </>
  );
}
