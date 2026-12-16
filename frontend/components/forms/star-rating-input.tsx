"use client";

import { Star } from "lucide-react";
import { useState } from "react";
import { cn } from "cn";

import { FieldError, FieldLegend, FieldSet } from "@/components/ui/field";

const words = ["Poor", "Fair", "Good", "Very good", "Excellent"];

type StarRatingInputProps = {
  name: string;
  value: number | null;
  onChange: (value: number) => void;
  error?: string;
};

/**
 * Choose 1 to 5 stars. Five real radio buttons (hidden), one per star:
 * the keyboard (arrow keys) and screen readers work as for any radio group.
 * Each star is a 44 px touch target.
 */
export function StarRatingInput({ name, value, onChange, error }: StarRatingInputProps) {
  // Star under the mouse, to preview the rating before clicking.
  const [hovered, setHovered] = useState<number | null>(null);
  const shown = hovered ?? value ?? 0;
  const errorId = `field-${name}-error`;

  return (
    <FieldSet data-invalid={error ? true : undefined}>
      <FieldLegend className="text-base font-medium">Your rating</FieldLegend>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <div
          role="radiogroup"
          aria-label="Your rating"
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? errorId : undefined}
          // Can take the focus after a failed send (rating missing).
          tabIndex={-1}
          className="flex rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          onMouseLeave={() => setHovered(null)}
        >
          {words.map((word, i) => {
            const stars = i + 1;
            return (
              <label
                key={stars}
                onMouseEnter={() => setHovered(stars)}
                className="flex size-11 cursor-pointer items-center justify-center rounded-lg has-[:focus-visible]:ring-3 has-[:focus-visible]:ring-ring/50"
              >
                <input
                  type="radio"
                  name={name}
                  value={stars}
                  required
                  data-missing-message="Please choose a rating."
                  checked={value === stars}
                  onChange={() => onChange(stars)}
                  className="sr-only"
                />
                <Star
                  aria-hidden
                  className={cn(
                    "size-8 transition-colors",
                    stars <= shown ? "fill-sun text-sun" : "fill-transparent text-muted-foreground",
                  )}
                />
                <span className="sr-only">
                  {stars} {stars === 1 ? "star" : "stars"}: {word}
                </span>
              </label>
            );
          })}
        </div>
        <span aria-hidden className="min-w-24 font-semibold">
          {shown > 0 ? words[shown - 1] : ""}
        </span>
      </div>
      {error && <FieldError id={errorId}>{error}</FieldError>}
    </FieldSet>
  );
}
