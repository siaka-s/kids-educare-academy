"use client";

import { cn } from "cn";

import { analyticsEnabled, openConsentBanner } from "@/lib/analytics";

/** Opens the consent banner again. Hidden when analytics is off. */
export function CookieSettingsButton({ className }: { className?: string }) {
  if (!analyticsEnabled) return null;
  return (
    <button type="button" onClick={openConsentBanner} className={cn("text-left underline underline-offset-4", className)}>
      Cookie settings
    </button>
  );
}
