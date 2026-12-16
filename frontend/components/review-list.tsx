import { MessageSquareQuote } from "lucide-react";

import { StarRating } from "@/components/star-rating";
import { api } from "@/lib/api";
import { formatDate } from "@/lib/dates";

/**
 * Approved reviews, read from the API on every visit (server side, so the
 * reviews are in the HTML that Google reads). Rendered inside <Suspense>.
 * With limit, only the most recent ones are shown (home page preview).
 */
export async function ReviewList({ limit }: { limit?: number } = {}) {
  let data;
  try {
    data = await api.reviews();
  } catch {
    return (
      <p role="alert" className="rounded-2xl bg-background p-6 text-muted-foreground">
        Reviews could not be loaded right now. Please try again later.
      </p>
    );
  }

  if (data.count === 0) {
    return (
      <div className="flex flex-col items-center gap-2 rounded-2xl bg-background p-8 text-center">
        <MessageSquareQuote className="size-8 text-muted-foreground" aria-hidden />
        <p className="text-lg">No reviews yet.</p>
        <p className="text-muted-foreground">Be the first family to share your experience!</p>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1 rounded-2xl bg-background p-5">
        <span className="font-heading text-4xl text-primary">{data.average_rating.toFixed(1)}</span>
        <div className="flex flex-col gap-1">
          <StarRating rating={data.average_rating} />
          <span className="text-muted-foreground">
            Based on {data.count} {data.count === 1 ? "review" : "reviews"}
          </span>
        </div>
      </div>

      <ul className="grid gap-4 md:grid-cols-2">
        {data.reviews.slice(0, limit).map((review, i) => (
          <li key={`${review.date}-${i}`}>
            <figure className="flex h-full flex-col gap-3 rounded-2xl bg-background p-5">
              <StarRating rating={review.rating} />
              <blockquote className="flex-1 whitespace-pre-line">{review.comment}</blockquote>
              <figcaption className="text-sm text-muted-foreground">
                <span className="font-semibold text-foreground">{review.author_name}</span> ·{" "}
                {formatDate(review.date)}
              </figcaption>
            </figure>
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Shown while the reviews load: same shape, no layout jump. */
export function ReviewListFallback() {
  return (
    <div role="status" className="flex flex-col gap-6">
      <span className="sr-only">Loading reviews…</span>
      <div className="h-20 animate-pulse rounded-2xl bg-background motion-reduce:animate-none" />
      <div className="grid gap-4 md:grid-cols-2">
        <div className="h-40 animate-pulse rounded-2xl bg-background motion-reduce:animate-none" />
        <div className="h-40 animate-pulse rounded-2xl bg-background motion-reduce:animate-none" />
      </div>
    </div>
  );
}
