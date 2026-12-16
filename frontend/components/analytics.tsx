"use client";

import Link from "next/link";
import Script from "next/script";
import { useEffect, useState, useSyncExternalStore } from "react";
import { cn } from "cn";

import { buttonVariants } from "@/components/ui/button";
import {
  gaId,
  readConsent,
  saveConsent,
  subscribeConsent,
  subscribeOpenBanner,
  trackEvent,
  type Consent,
} from "@/lib/analytics";
import { siteConfig } from "@/lib/site-config";

// "unknown" while rendering on the server: the banner is in the HTML, and
// the head script (consentHeadScript) hides it for visitors who already chose.
const getServerConsent = () => "unknown" as const;

/**
 * Consent banner + Google Analytics 4. GA4 is only loaded after "Accept";
 * "Decline" loads nothing. The choice is kept in the browser and can be
 * changed with the "Cookie settings" link (footer, privacy policy).
 * Renders nothing when no GA4 ID is configured.
 */
export function Analytics() {
  const consent = useSyncExternalStore<Consent | null | "unknown">(subscribeConsent, readConsent, getServerConsent);
  const [reopened, setReopened] = useState(false);

  useEffect(() => subscribeOpenBanner(() => setReopened(true)), []);

  // Clicks on any phone number of the site (call bar, header, pages).
  useEffect(() => {
    if (consent !== "granted") return;
    function onClick(event: MouseEvent) {
      const link = (event.target as Element | null)?.closest?.('a[href^="tel:"]');
      if (link) trackEvent("click_to_call");
    }
    document.addEventListener("click", onClick);
    return () => document.removeEventListener("click", onClick);
  }, [consent]);

  if (!gaId) return null;

  function choose(choice: Consent) {
    saveConsent(choice);
    setReopened(false);
    // Turning analytics off: reload so the loaded GA4 script is gone.
    if (choice === "denied" && consent === "granted") window.location.reload();
  }

  const pending = consent === "unknown";
  const showBanner = pending || consent === null || reopened;

  return (
    <>
      {consent === "granted" && (
        <>
          <Script src={`https://www.googletagmanager.com/gtag/js?id=${gaId}`} strategy="afterInteractive" />
          <Script id="ga4-init" strategy="afterInteractive">
            {`window.dataLayer=window.dataLayer||[];function gtag(){dataLayer.push(arguments);}window.gtag=gtag;gtag('js',new Date());gtag('config','${gaId}',{allow_google_signals:false,allow_ad_personalization_signals:false});`}
          </Script>
        </>
      )}

      {showBanner && (
        <section
          aria-label="Cookie choice"
          // Until the browser's choice is read: hidden by CSS if already made.
          data-consent-pending={pending ? "" : undefined}
          // Phones: above the fixed call bar. Computers: bottom left corner.
          className="fixed inset-x-3 bottom-[calc(4.75rem+env(safe-area-inset-bottom))] z-40 flex flex-col gap-3 rounded-2xl border bg-background p-4 shadow-lg md:inset-x-auto md:left-6 md:max-w-md lg:bottom-6"
        >
          <p className="text-sm md:text-base">
            May we use Google Analytics cookies to see how families use this website? No ads, and we never
            sell your data. See our{" "}
            <Link href={siteConfig.privacyPolicy.href} className="font-semibold text-primary underline underline-offset-4">
              privacy policy
            </Link>
            .
          </p>
          {/* Both choices look the same: declining is as easy as accepting. */}
          <div className="grid grid-cols-2 gap-3">
            <button
              type="button"
              onClick={() => choose("denied")}
              className={cn(buttonVariants({ variant: "outline" }), "h-11 border-primary/30 text-base text-primary")}
            >
              Decline
            </button>
            <button
              type="button"
              onClick={() => choose("granted")}
              className={cn(buttonVariants({ variant: "outline" }), "h-11 border-primary/30 text-base text-primary")}
            >
              Accept
            </button>
          </div>
        </section>
      )}
    </>
  );
}
