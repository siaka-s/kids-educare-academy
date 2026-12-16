import type { Metadata } from "next";
import { PenLine } from "lucide-react";
import { Suspense } from "react";

import { ReviewForm } from "@/components/forms/review-form";
import { ReviewList, ReviewListFallback } from "@/components/review-list";
import { buttonVariants } from "@/components/ui/button";
import { pageMetadata } from "@/lib/seo";
import { siteConfig } from "@/lib/site-config";

export const metadata: Metadata = pageMetadata({
  title: "Reviews",
  description: `Read what families say about ${siteConfig.name}, child care in ${siteConfig.address.city}, Ohio, and share your own experience.`,
  path: "/reviews",
});

// Mobile first: on phones, title, a button down to the form, the reviews,
// then the form. From lg: reviews on the left, the form on the right,
// staying in view while the reviews scroll.
export default function ReviewsPage() {
  return (
    <main className="flex-1 bg-sky-soft">
      <div className="page-container flex flex-col gap-8 py-8 md:py-12 lg:py-16">
        <header className="flex flex-col items-start gap-3">
          <h1 className="text-3xl text-primary md:text-4xl lg:text-5xl">Reviews</h1>
          <p className="text-lg md:text-xl">What families say about {siteConfig.name}.</p>
          <a
            href="#write-a-review"
            className={buttonVariants({ size: "lg", className: "h-12 px-5 text-base lg:hidden" })}
          >
            <PenLine data-icon="inline-start" aria-hidden />
            Write a review
          </a>
        </header>

        <div className="grid gap-8 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)] lg:items-start">
          <section aria-label="Reviews from families">
            {/* The page shell is static; the reviews stream in at request time. */}
            <Suspense fallback={<ReviewListFallback />}>
              <ReviewList />
            </Suspense>
          </section>

          <section
            id="write-a-review"
            aria-labelledby="write-a-review-title"
            className="flex scroll-mt-24 flex-col gap-4 rounded-2xl bg-background p-5 shadow-sm md:p-8 lg:sticky lg:top-28"
          >
            <h2 id="write-a-review-title" className="text-2xl text-primary">
              Share your experience
            </h2>
            <ReviewForm />
          </section>
        </div>
      </div>
    </main>
  );
}
