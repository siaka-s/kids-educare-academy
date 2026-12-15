import { Star } from "lucide-react";
import { cn } from "cn";

type StarRatingProps = {
  /** 1 to 5; rounded to the nearest whole star for display. */
  rating: number;
  className?: string;
};

// Read-only stars (reviews, average). Screen readers hear the value
// ("4 out of 5 stars"), not five separate icons.
export function StarRating({ rating, className }: StarRatingProps) {
  const filled = Math.round(rating);
  return (
    <span role="img" aria-label={`${rating} out of 5 stars`} className={cn("flex items-center gap-0.5", className)}>
      {Array.from({ length: 5 }, (_, i) => (
        <Star
          key={i}
          aria-hidden
          className={cn("size-5", i < filled ? "fill-sun text-sun" : "fill-transparent text-muted-foreground/40")}
        />
      ))}
    </span>
  );
}
