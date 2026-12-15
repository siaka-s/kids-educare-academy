import { Phone, Star } from "lucide-react";
import Image from "next/image";

import { BookTourButton } from "@/components/book-tour-button";
import { Button } from "@/components/ui/button";

// Temporary page: shows the palette and the buttons, to check them in a
// browser. Replaced by the real Home page (milestone 6).

const swatches = [
  { name: "Sky blue", className: "bg-sky", note: "Decor only" },
  { name: "Deep blue", className: "bg-primary", note: "Buttons, links, titles" },
  { name: "Pink", className: "bg-pink", note: "Decor only" },
  { name: "Deep pink", className: "bg-cta", note: '"Book a Tour" only' },
  { name: "Sun yellow", className: "bg-sun", note: "Stars, small details" },
  { name: "Light blue", className: "bg-sky-soft", note: "Alternate sections" },
  { name: "Light pink", className: "bg-pink-soft", note: "Boxes, cards" },
  { name: "Slate", className: "bg-foreground", note: "Main text" },
];

export default function Home() {
  return (
    <main className="page-container flex flex-1 flex-col gap-10 py-10 md:py-16">
      <header className="flex flex-col gap-2">
        <Image
          src="/brand/logo.png"
          alt="Kids Educare Academy"
          width={1200}
          height={840}
          className="h-auto w-full max-w-xs"
        />
        <p className="text-sm font-medium text-muted-foreground">Design preview (temporary)</p>
        <h1 className="text-3xl font-bold text-primary md:text-4xl">Kids Educare Academy</h1>
        <p className="max-w-prose">
          Main text in slate on white. Secondary text uses the{" "}
          <span className="text-muted-foreground">muted gray</span>, and links use the{" "}
          <a href="#" className="text-primary underline underline-offset-4">deep blue</a>.
        </p>
      </header>

      <section className="flex flex-col gap-3">
        <h2 className="text-xl font-semibold text-primary">Fonts</h2>
        <h3 className="text-2xl font-bold text-primary">Where little ones learn, play and grow (Fredoka)</h3>
        <p>
          Body text in Nunito: a warm, safe place for your child in Etna, Ohio. Open Monday to
          Friday, 7:00 AM to 6:00 PM.
        </p>
      </section>

      <section className="flex flex-col gap-4">
        <h2 className="text-xl font-semibold text-primary">Buttons</h2>
        <div className="flex flex-wrap items-center gap-3">
          <BookTourButton />
          <Button size="lg">Send request</Button>
          <Button variant="outline" size="lg">
            <Phone data-icon="inline-start" />
            Call us
          </Button>
          <Button variant="secondary" size="lg">Secondary</Button>
          <Button variant="ghost" size="lg">Ghost</Button>
          <Button variant="link" size="lg">Link</Button>
          <Button size="lg" disabled>Sending…</Button>
        </div>
      </section>

      <section className="flex flex-col gap-4">
        <h2 className="text-xl font-semibold text-primary">Palette</h2>
        <ul className="grid grid-cols-2 gap-3 md:grid-cols-4">
          {swatches.map((s) => (
            <li key={s.name} className="overflow-hidden rounded-lg border">
              <div className={`h-16 ${s.className}`} />
              <div className="p-2">
                <p className="text-sm font-medium">{s.name}</p>
                <p className="text-xs text-muted-foreground">{s.note}</p>
              </div>
            </li>
          ))}
        </ul>
      </section>

      <section className="flex flex-col gap-3 rounded-xl bg-sky-soft p-5">
        <h2 className="text-xl font-semibold text-primary">Alternate section</h2>
        <p>Slate text on light blue.</p>
        <div className="rounded-lg bg-pink-soft p-4">
          <p className="flex items-center gap-1 font-medium">
            <Star className="size-4 fill-sun text-sun" aria-hidden />
            <Star className="size-4 fill-sun text-sun" aria-hidden />
            <Star className="size-4 fill-sun text-sun" aria-hidden />
            <Star className="size-4 fill-sun text-sun" aria-hidden />
            <Star className="size-4 fill-sun text-sun" aria-hidden />
            <span className="sr-only">5 out of 5 stars</span>
          </p>
          <p className="mt-1">A card on light pink, with yellow review stars.</p>
        </div>
      </section>
    </main>
  );
}
