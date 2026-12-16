import { Navigation } from "lucide-react";
import { cn } from "cn";

import { directionsFromUrl, servingList, siteConfig } from "@/lib/site-config";

// Towns served (local search): a short text and directions from each
// nearby town. Facts only: no distances or drive times we cannot promise.
export function ServiceArea({ className }: { className?: string }) {
  const { city } = siteConfig.address;
  const nearby = siteConfig.serving.filter((town) => town !== city);

  return (
    <div className={cn("flex flex-col gap-3", className)}>
      <h3 className="text-lg text-primary">Coming from a nearby town?</h3>
      <p className="text-muted-foreground">
        {siteConfig.name} is on National Road in {city}, Ohio. We welcome families from {servingList()}.
      </p>
      <ul className="flex flex-wrap gap-2" aria-label="Directions from nearby towns">
        {nearby.map((town) => (
          <li key={town}>
            <a
              href={directionsFromUrl(town)}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex min-h-11 items-center gap-2 rounded-full border border-primary/20 bg-background px-4 font-semibold text-primary transition-colors hover:bg-primary hover:text-primary-foreground"
            >
              <Navigation className="size-4" aria-hidden />
              From {town}
              <span className="sr-only"> (directions in Google Maps)</span>
            </a>
          </li>
        ))}
      </ul>
    </div>
  );
}
