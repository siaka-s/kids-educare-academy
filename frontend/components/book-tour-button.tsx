import { CalendarHeart } from "lucide-react";
import Link from "next/link";
import { cn } from "cn";

import { buttonVariants } from "@/components/ui/button";
import { siteConfig } from "@/lib/site-config";

type BookTourButtonProps = {
  size?: "default" | "sm" | "lg";
  className?: string;
};

// The main call to action of the site. Deep pink is reserved for it.
// A link styled as a button: it leads to the tour request page.
export function BookTourButton({ size = "lg", className }: BookTourButtonProps) {
  return (
    <Link
      href={siteConfig.bookTour.href}
      className={cn(
        buttonVariants({ size }),
        "bg-cta text-cta-foreground hover:bg-cta/90 focus-visible:ring-cta/50",
        className,
      )}
    >
      <CalendarHeart data-icon="inline-start" aria-hidden />
      {siteConfig.bookTour.label}
    </Link>
  );
}
