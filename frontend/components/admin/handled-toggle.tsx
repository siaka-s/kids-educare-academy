"use client";

import { Check, RotateCcw } from "lucide-react";
import { useState } from "react";

import { useSessionExpiredRedirect } from "@/components/admin/admin-shell";
import { FormAlert } from "@/components/forms/form-parts";
import { Button } from "@/components/ui/button";
import { ApiError, type RequestStatus } from "@/lib/api";

type HandledToggleProps = {
  status: RequestStatus;
  /** Saves the new status (and shows it in the list). */
  save: (status: RequestStatus) => Promise<void>;
};

/**
 * "Mark as handled", or "Mark as new again" to undo a mistake. Full width
 * on phones, with its error message above it.
 */
export function HandledToggle({ status, save }: HandledToggleProps) {
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const sessionExpired = useSessionExpiredRedirect();
  const handled = status === "handled";

  async function toggle() {
    setSaving(true);
    setError(null);
    try {
      await save(handled ? "new" : "handled");
    } catch (err) {
      if (sessionExpired(err)) return;
      setError(err instanceof ApiError ? err.message : "Something went wrong. Please try again.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <>
      {error && <FormAlert message={error} withPhones={false} />}
      <div className="flex flex-col md:flex-row">
        <Button
          variant={handled ? "outline" : "default"}
          size="lg"
          className="h-12 text-base"
          disabled={saving}
          onClick={() => void toggle()}
        >
          {handled ? (
            <RotateCcw data-icon="inline-start" aria-hidden />
          ) : (
            <Check data-icon="inline-start" aria-hidden />
          )}
          {saving ? "Saving…" : handled ? "Mark as new again" : "Mark as handled"}
        </Button>
      </div>
    </>
  );
}
