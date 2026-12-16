"use client";

import { Check, Inbox, LoaderCircle } from "lucide-react";
import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { cn } from "cn";

import { useSessionExpiredRedirect } from "@/components/admin/admin-shell";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api";

const PAGE_SIZE = 20;

export type Page<T> = { items: T[]; total: number };

/** What a card can do to the list it is in. */
export type ListActions<T> = {
  /** Shows the item updated (it stays in the list until it is reloaded). */
  replace: (updated: T) => void;
  /** Takes a deleted item out of the list and says so above it. */
  remove: (id: number, notice: string) => void;
};

type AdminListProps<T extends { id: number }, F extends string> = {
  title: string;
  intro: string;
  /** Shown between the title and the filters (e.g. the monthly report). */
  toolbar?: ReactNode;
  /** Status filters; the first is shown when the page opens. */
  filters: readonly { value: F; label: string }[];
  /** Shown when a filter has nothing. */
  emptyMessages: Record<F, string>;
  /** Singular and plural: ["inquiry", "inquiries"] → "1 inquiry", "3 inquiries". */
  nouns: readonly [string, string];
  /** Loads one page of a filter. */
  fetchPage: (filter: F, limit: number, offset: number) => Promise<Page<T>>;
  /** One item, with what it can do to the list. */
  renderItem: (item: T, actions: ListActions<T>) => ReactNode;
};

/** The list loaded for one filter. */
type Loaded<T, F> = { filter: F; items: T[]; total: number };

/**
 * An admin list: status filters, newest first, "Show more", loading and
 * error states, and a sign-in redirect when the session has expired.
 * Mobile first: one column of cards; two from xl, on wide screens.
 */
export function AdminList<T extends { id: number }, F extends string>({
  title,
  intro,
  toolbar,
  filters,
  emptyMessages,
  nouns,
  fetchPage,
  renderItem,
}: AdminListProps<T, F>) {
  const [filter, setFilter] = useState<F>(filters[0].value);
  const [loaded, setLoaded] = useState<Loaded<T, F> | null>(null);
  const [error, setError] = useState<{ filter: F; message: string } | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  // "Request deleted.", shown above the list after a deletion.
  const [notice, setNotice] = useState<string | null>(null);
  const noticeRef = useRef<HTMLParagraphElement>(null);
  const sessionExpired = useSessionExpiredRedirect();

  // Loads the first page whenever the filter changes. "Loading" is derived
  // (the list shown is for another filter), not stored.
  useEffect(() => {
    let cancelled = false;
    fetchPage(filter, PAGE_SIZE, 0)
      .then((page) => {
        if (!cancelled) setLoaded({ filter, items: page.items, total: page.total });
      })
      .catch((err: unknown) => {
        if (cancelled || sessionExpired(err)) return;
        setError({ filter, message: err instanceof ApiError ? err.message : "Something went wrong." });
      });
    return () => {
      cancelled = true;
    };
  }, [filter, fetchPage, sessionExpired]);

  async function loadMore() {
    if (!loaded) return;
    setLoadingMore(true);
    try {
      const page = await fetchPage(loaded.filter, PAGE_SIZE, loaded.items.length);
      setLoaded({ ...loaded, items: [...loaded.items, ...page.items], total: page.total });
    } catch (err) {
      if (!sessionExpired(err)) {
        setError({ filter: loaded.filter, message: err instanceof ApiError ? err.message : "Something went wrong." });
      }
    } finally {
      setLoadingMore(false);
    }
  }

  function chooseFilter(next: F) {
    setError(null);
    setNotice(null);
    setFilter(next);
  }

  // An updated item stays in the list (with its new status) until the
  // list is reloaded, so she sees what she just did.
  const replace = useCallback((updated: T) => {
    setLoaded((current) =>
      current && { ...current, items: current.items.map((item) => (item.id === updated.id ? updated : item)) },
    );
  }, []);

  const remove = useCallback((id: number, message: string) => {
    setLoaded(
      (current) =>
        current && {
          ...current,
          items: current.items.filter((item) => item.id !== id),
          total: Math.max(0, current.total - 1),
        },
    );
    setNotice(message);
  }, []);

  // The button just used is gone with its card: move focus to the notice,
  // so keyboard and screen reader users are not lost at the top of the page.
  useEffect(() => {
    if (notice) noticeRef.current?.focus();
  }, [notice]);

  const actions: ListActions<T> = { replace, remove };

  const current = loaded?.filter === filter ? loaded : null;
  const currentError = error?.filter === filter ? error.message : null;

  return (
    <>
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl text-primary md:text-3xl">{title}</h1>
        <p className="text-muted-foreground">{intro}</p>
      </div>

      {toolbar}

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

      {notice && (
        <p
          ref={noticeRef}
          role="status"
          tabIndex={-1}
          className="flex gap-2 rounded-lg bg-sky-soft p-3 outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          <Check className="mt-0.5 size-5 shrink-0 text-primary" aria-hidden />
          {notice}
        </p>
      )}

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
      ) : current.items.length === 0 ? (
        <div className="flex flex-col items-center gap-2 rounded-2xl bg-background p-8 text-center">
          <Inbox className="size-8 text-muted-foreground" aria-hidden />
          <p className="text-muted-foreground">{emptyMessages[filter]}</p>
        </div>
      ) : (
        <>
          <p className="text-muted-foreground" aria-live="polite">
            {current.total} {current.total === 1 ? nouns[0] : nouns[1]}
          </p>
          <ul className="grid gap-4 xl:grid-cols-2">
            {current.items.map((item) => (
              <li key={item.id}>{renderItem(item, actions)}</li>
            ))}
          </ul>
          {current.items.length < current.total && (
            <Button
              variant="outline"
              size="lg"
              className="h-12 self-center bg-background text-base"
              onClick={() => void loadMore()}
              disabled={loadingMore}
            >
              {loadingMore ? "Loading…" : `Show more (${current.total - current.items.length} left)`}
            </Button>
          )}
        </>
      )}
    </>
  );
}
