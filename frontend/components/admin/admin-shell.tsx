"use client";

import { LoaderCircle, LogOut } from "lucide-react";
import Image from "next/image";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { createContext, use, useCallback, useEffect, useState, type ReactNode } from "react";

import { Button } from "@/components/ui/button";
import { api, ApiError, type Admin } from "@/lib/api";
import { siteConfig } from "@/lib/site-config";

type Session = { admin: Admin | null; error: string | null };

const SessionContext = createContext<Session>({ admin: null, error: null });

/** The signed-in admin. Only inside AdminGate, where it is known. */
export function useAdmin(): Admin {
  const { admin } = use(SessionContext);
  if (!admin) throw new Error("useAdmin must be used inside AdminGate");
  return admin;
}

/**
 * For admin API calls: when the session has expired (401), goes back to
 * the login page, then returns here. Returns true when it did.
 */
export function useSessionExpiredRedirect(): (err: unknown) => boolean {
  const router = useRouter();
  const pathname = usePathname();
  return useCallback(
    (err: unknown) => {
      if (err instanceof ApiError && err.status === 401) {
        router.replace(`/admin/login?next=${encodeURIComponent(pathname)}`);
        return true;
      }
      return false;
    },
    [router, pathname],
  );
}

const adminNav = [
  { href: "/admin", label: "Home" },
  { href: "/admin/tours", label: "Tour requests" },
  { href: "/admin/enrollments", label: "Enrollments" },
  { href: "/admin/messages", label: "Messages" },
  { href: "/admin/reviews", label: "Reviews" },
];

/**
 * Wraps the content of every protected admin page: shows it only once the
 * session is confirmed. It sits inside each page, not in the layout: a
 * layout must always render its page (Next.js instant navigation checks).
 */
export function AdminGate({ children }: { children: ReactNode }) {
  const { admin, error } = use(SessionContext);
  if (admin) return children;
  return (
    <div className="flex flex-1 items-center justify-center p-6">
      {error ? (
        <div role="alert" className="flex flex-col items-center gap-4 text-center">
          <p className="font-semibold text-destructive">{error}</p>
          <Button size="lg" onClick={() => window.location.reload()}>
            Try again
          </Button>
        </div>
      ) : (
        <p role="status" className="flex items-center gap-2 text-muted-foreground">
          <LoaderCircle className="size-5 animate-spin motion-reduce:animate-none" aria-hidden />
          Checking your session…
        </p>
      )}
    </div>
  );
}

/**
 * Frame of the protected admin pages. Asks the API who is signed in
 * (GET /admin/me) and sends signed-out visitors to the login page.
 *
 * This is for comfort only: the real protection is the API, which answers
 * 401 with no data to any request without a valid session.
 */
export function AdminShell({ children }: { children: ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [admin, setAdmin] = useState<Admin | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [signOutError, setSignOutError] = useState<string | null>(null);
  const [signingOut, setSigningOut] = useState(false);

  // Checked again on every admin page change: an expired session is
  // noticed as soon as she moves on.
  useEffect(() => {
    let cancelled = false;
    api.admin
      .me()
      .then((me) => {
        if (cancelled) return;
        setAdmin(me);
        setError(null);
      })
      .catch((err: unknown) => {
        if (cancelled) return;
        if (err instanceof ApiError && err.status === 401) {
          router.replace(`/admin/login?next=${encodeURIComponent(pathname)}`);
        } else {
          setError(err instanceof ApiError ? err.message : "Something went wrong. Please try again.");
        }
      });
    return () => {
      cancelled = true;
    };
  }, [pathname, router]);

  async function signOut() {
    setSigningOut(true);
    setSignOutError(null);
    try {
      await api.admin.logout();
    } catch (err) {
      // 401: already signed out. Anything else: the session may still be
      // open, so say so instead of pretending.
      if (!(err instanceof ApiError && err.status === 401)) {
        setSignOutError("Sign out failed. Please check your connection and try again.");
        setSigningOut(false);
        return;
      }
    }
    router.replace("/admin/login");
  }

  return (
    // Always renders the page ({children}); AdminGate inside it waits
    // for the session.
    <SessionContext value={{ admin, error }}>
      <header className="border-b bg-background">
        <div className="page-container flex h-16 items-center justify-between gap-3">
          <Link href="/admin" className="flex min-h-11 items-center gap-2 rounded-lg">
            <Image src="/brand/logo-mark.png" alt="" width={735} height={625} className="h-10 w-auto" />
            <span className="font-heading text-lg text-primary">Admin</span>
            <span className="sr-only">, {siteConfig.name}</span>
          </Link>
          {admin && (
            <div className="flex items-center gap-2">
              <span className="hidden text-sm text-muted-foreground md:inline">
                Signed in as <strong className="text-foreground">{admin.username}</strong>
              </span>
              <Button variant="outline" size="lg" className="h-11" onClick={signOut} disabled={signingOut}>
                <LogOut data-icon="inline-start" aria-hidden />
                {signingOut ? "Signing out…" : "Sign out"}
              </Button>
            </div>
          )}
        </div>
      </header>
      {admin && (
        <nav aria-label="Admin" className="border-b bg-background">
          {/* Wraps onto two lines on phones: every section stays in sight. */}
          <ul className="page-container flex flex-wrap gap-x-1 py-1">
            {adminNav.map((link) => {
              const active = link.href === "/admin" ? pathname === "/admin" : pathname.startsWith(link.href);
              return (
                <li key={link.href} className="shrink-0">
                  <Link
                    href={link.href}
                    aria-current={active ? "page" : undefined}
                    className={
                      active
                        ? "inline-flex min-h-11 items-center rounded-lg bg-muted px-3 font-semibold text-primary"
                        : "inline-flex min-h-11 items-center rounded-lg px-3 font-medium hover:bg-muted hover:text-primary"
                    }
                  >
                    {link.label}
                  </Link>
                </li>
              );
            })}
          </ul>
        </nav>
      )}
      {signOutError && (
        <p role="alert" className="page-container pt-4 font-semibold text-destructive">
          {signOutError}
        </p>
      )}
      <main className="page-container flex flex-1 flex-col gap-6 py-6 md:py-10">{children}</main>
    </SessionContext>
  );
}
