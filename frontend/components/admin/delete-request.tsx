"use client";

import { Trash2 } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { useSessionExpiredRedirect } from "@/components/admin/admin-shell";
import { FormAlert } from "@/components/forms/form-parts";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api";

type DeleteRequestProps = {
  /** "tour request", "inquiry", "message": used in the question. */
  noun: string;
  /** Calls the API. */
  del: () => Promise<void>;
  /** Takes the card out of the list. */
  onDeleted: (notice: string) => void;
};

/**
 * "Delete", then a confirmation inside the card: nothing is deleted
 * automatically, and nothing without a second, explicit tap.
 */
export function DeleteRequest({ noun, del, onDeleted }: DeleteRequestProps) {
  const [confirming, setConfirming] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const sessionExpired = useSessionExpiredRedirect();
  // After "Keep it", focus goes back to "Delete" instead of the page top.
  const deleteButtonRef = useRef<HTMLButtonElement>(null);
  const returnFocus = useRef(false);
  useEffect(() => {
    if (!confirming && returnFocus.current) {
      returnFocus.current = false;
      deleteButtonRef.current?.focus();
    }
  }, [confirming]);
  const done = `${noun.charAt(0).toUpperCase()}${noun.slice(1)} deleted.`;

  async function confirm() {
    setDeleting(true);
    setError(null);
    try {
      await del();
      onDeleted(done);
    } catch (err) {
      if (sessionExpired(err)) return;
      // Already deleted (another tab, another phone): same result.
      if (err instanceof ApiError && err.status === 404) {
        onDeleted(done);
        return;
      }
      setError(err instanceof ApiError ? err.message : "Something went wrong. Please try again.");
      setDeleting(false);
    }
  }

  if (!confirming) {
    return (
      <div className="flex border-t border-border pt-3 md:justify-end">
        <Button
          ref={deleteButtonRef}
          variant="ghost"
          size="lg"
          className="h-11 w-full text-base text-destructive hover:bg-destructive/10 hover:text-destructive md:w-auto"
          onClick={() => setConfirming(true)}
        >
          <Trash2 data-icon="inline-start" aria-hidden />
          Delete
        </Button>
      </div>
    );
  }

  return (
    <div
      role="group"
      aria-label={`Delete this ${noun}`}
      className="flex flex-col gap-3 rounded-xl border border-destructive/40 p-4"
    >
      <p className="font-semibold">Delete this {noun} for good?</p>
      <p className="text-muted-foreground">It cannot be undone.</p>
      {error && <FormAlert message={error} withPhones={false} />}
      <div className="flex flex-col gap-2 md:flex-row">
        <Button
          variant="destructive"
          size="lg"
          className="h-12 text-base"
          disabled={deleting}
          onClick={() => void confirm()}
        >
          <Trash2 data-icon="inline-start" aria-hidden />
          {deleting ? "Deleting…" : "Yes, delete"}
        </Button>
        <Button
          variant="outline"
          size="lg"
          className="h-12 text-base"
          disabled={deleting}
          // The safe choice gets the focus: two quick Enter presses never delete.
          autoFocus
          onClick={() => {
            setError(null);
            returnFocus.current = true;
            setConfirming(false);
          }}
        >
          Keep it
        </Button>
      </div>
    </div>
  );
}
