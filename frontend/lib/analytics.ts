// Google Analytics 4, loaded only after the visitor accepts it in the
// consent banner (components/analytics.tsx). Without NEXT_PUBLIC_GA_ID
// (development, or before the property exists) nothing loads at all.

const rawId = process.env.NEXT_PUBLIC_GA_ID ?? "";

/** The GA4 measurement ID ("G-XXXXXXXXXX"), or null when analytics is off. */
export const gaId: string | null = /^G-[A-Z0-9]+$/.test(rawId) ? rawId : null;

export const analyticsEnabled = gaId !== null;

// ---------- the visitor's choice, kept in the browser ----------

export type Consent = "granted" | "denied";

const STORAGE_KEY = "kea-analytics-consent";
const CHANGE_EVENT = "kea-consent-change";
const OPEN_EVENT = "kea-consent-open";

export function readConsent(): Consent | null {
  try {
    const value = localStorage.getItem(STORAGE_KEY);
    return value === "granted" || value === "denied" ? value : null;
  } catch {
    return null; // storage blocked (private mode on some browsers)
  }
}

export function saveConsent(consent: Consent) {
  try {
    localStorage.setItem(STORAGE_KEY, consent);
  } catch {
    // Storage blocked: the choice lasts for this page only.
  }
  window.dispatchEvent(new Event(CHANGE_EVENT));
}

/** Re-runs callback when the choice changes (this tab or another one). */
export function subscribeConsent(callback: () => void): () => void {
  window.addEventListener(CHANGE_EVENT, callback);
  window.addEventListener("storage", callback);
  return () => {
    window.removeEventListener(CHANGE_EVENT, callback);
    window.removeEventListener("storage", callback);
  };
}

/**
 * Inline script for <head>, run before the page is painted. The banner is in
 * the server HTML (it shows at once for new visitors, instead of waiting for
 * JavaScript); this hides it right away for visitors who already chose.
 */
export const consentHeadScript = `try{var c=localStorage.getItem(${JSON.stringify(STORAGE_KEY)});if(c==="granted"||c==="denied")document.documentElement.dataset.consentChosen=""}catch(e){}`;

/** Shows the banner again (the "Cookie settings" link). */
export function openConsentBanner() {
  window.dispatchEvent(new Event(OPEN_EVENT));
}

export function subscribeOpenBanner(callback: () => void): () => void {
  window.addEventListener(OPEN_EVENT, callback);
  return () => window.removeEventListener(OPEN_EVENT, callback);
}

// ---------- events ----------

type Gtag = (command: "event", name: string, params?: Record<string, string>) => void;

/**
 * Sends a GA4 event. Does nothing if analytics is off or not accepted
 * (gtag is only defined once the visitor has accepted).
 */
export function trackEvent(name: string, params?: Record<string, string>) {
  const gtag = (window as unknown as { gtag?: Gtag }).gtag;
  if (typeof gtag === "function") gtag("event", name, params);
}

/** Forms whose successful sending is measured. */
export type TrackedForm = "tour" | "enrollment" | "contact" | "review";

/** After a successful send: generate_lead (GA4 recommended event) for the
 * requests, submit_review for a review. Never any personal data. */
export function trackFormSent(form: TrackedForm) {
  if (form === "review") trackEvent("submit_review");
  else trackEvent("generate_lead", { form_name: form });
}
