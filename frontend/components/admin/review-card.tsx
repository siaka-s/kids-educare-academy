"use client";

import { Check, EyeOff, X } from "lucide-react";
import Link from "next/link";
import { useState } from "react";

import { useSessionExpiredRedirect } from "@/components/admin/admin-shell";
import { StatusBadge } from "@/components/admin/request-parts";
import { FormAlert } from "@/components/forms/form-parts";
import { StarRating } from "@/components/star-rating";
import { Button } from "@/components/ui/button";
import { ApiError, api, type AdminReview, type ReviewStatus } from "@/lib/api";
import { formatDateTime } from "@/lib/dates";

const badges: Record<ReviewStatus, { label: string; tone: "waiting" | "done" | "closed" }> = {
  pending: { label: "Pending", tone: "waiting" },
  approved: { label: "Published", tone: "done" },
  rejected: { label: "Rejected", tone: "closed" },
};

type ReviewCardProps = {
  review: AdminReview;
  onChange: (review: AdminReview) => void;
};

// One review to moderate. Nothing is shown on the site until she approves
// it; every choice can be undone in one tap, so there is no "Are you sure?".
export function ReviewCard({ review, onChange }: ReviewCardProps) {
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // The choice just saved, to say what changed on the site.
  const [justSaved, setJustSaved] = useState<ReviewStatus | null>(null);
  const sessionExpired = useSessionExpiredRedirect();
  const badge = badges[review.status];

  async function moderate(status: Exclude<ReviewStatus, "pending">) {
    setSaving(true);
    setError(null);
    try {
      const updated = await api.admin.moderateReview(review.id, status);
      onChange(updated);
      setJustSaved(updated.status);
    } catch (err) {
      if (sessionExpired(err)) return;
      setError(err instanceof ApiError ? err.message : "Something went wrong. Please try again.");
    } finally {
      setSaving(false);
    }
  }

  const button = "h-12 text-base";

  return (
    <article className="flex flex-col gap-4 rounded-2xl bg-background p-5 md:p-6">
      <header className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-1">
          <h2 className="text-xl text-primary">{review.author_name}</h2>
          <StarRating rating={review.rating} />
          <p className="text-sm text-muted-foreground">Received {formatDateTime(review.created_at)}</p>
        </div>
        <StatusBadge label={badge.label} tone={badge.tone} />
      </header>

      <blockquote className="rounded-lg bg-pink-soft p-3 whitespace-pre-line">{review.comment}</blockquote>

      {justSaved && (
        <p role="status" className="flex gap-2 rounded-lg bg-sky-soft p-3">
          <Check className="mt-0.5 size-5 shrink-0 text-primary" aria-hidden />
          <span>
            {justSaved === "approved" ? (
              <>
                Published: it now shows on the{" "}
                <Link href="/reviews" target="_blank" className="font-semibold text-primary underline underline-offset-4">
                  Reviews page
                </Link>
                .
              </>
            ) : (
              "Saved: this review is not shown on the site."
            )}
          </span>
        </p>
      )}

      {error && <FormAlert message={error} withPhones={false} />}

      <div className="flex flex-col gap-2 md:flex-row">
        {review.status !== "approved" && (
          <Button
            variant={review.status === "pending" ? "default" : "outline"}
            size="lg"
            className={button}
            disabled={saving}
            onClick={() => void moderate("approved")}
          >
            <Check data-icon="inline-start" aria-hidden />
            {saving ? "Saving…" : review.status === "pending" ? "Approve" : "Publish"}
          </Button>
        )}
        {review.status === "pending" && (
          <Button variant="outline" size="lg" className={button} disabled={saving} onClick={() => void moderate("rejected")}>
            <X data-icon="inline-start" aria-hidden />
            Reject
          </Button>
        )}
        {review.status === "approved" && (
          <Button variant="outline" size="lg" className={button} disabled={saving} onClick={() => void moderate("rejected")}>
            <EyeOff data-icon="inline-start" aria-hidden />
            {saving ? "Saving…" : "Remove from site"}
          </Button>
        )}
      </div>
    </article>
  );
}
