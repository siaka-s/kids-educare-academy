import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { CircleCheck, ClipboardList } from "lucide-react";
import { cn } from "cn";

import { BookTourButton } from "@/components/book-tour-button";
import { Reveal } from "@/components/reveal";
import { VideoStory } from "@/components/video-story";
import { buttonVariants } from "@/components/ui/button";
import { programDetails } from "@/lib/program-details";
import { pageMetadata } from "@/lib/seo";
import { siteConfig, servingList, type Program } from "@/lib/site-config";

export const metadata: Metadata = pageMetadata({
  title: "Programs",
  description: `Infant care, toddler care, preschool and Pre-K, school-age care, before and after school care and summer camp at ${siteConfig.name} in ${siteConfig.address.city}, Ohio. Serving ${servingList()}.`,
  path: "/programs",
});

// Mobile first: on phones, each program is a photo then its text. From md,
// photo and text side by side, on alternating sides and backgrounds.
export default function ProgramsPage() {
  return (
    <main className="flex-1">
      <header className="bg-sky-soft">
        <div className="page-container flex flex-col gap-5 py-8 md:py-12 lg:py-16">
          <h1 className="text-3xl text-primary md:text-4xl lg:text-5xl">Our Programs</h1>
          <p className="max-w-[70ch] text-lg md:text-xl">
            From the first months to the school years, every child has a place at {siteConfig.name}. We
            are open {siteConfig.hours.days}, {siteConfig.hours.time}, in {siteConfig.address.city},
            Ohio.
          </p>

          <div className="flex flex-wrap gap-3">
            <VideoStory video="tour" variant="button" />
            <VideoStory video="activities" variant="button" />
          </div>

          <nav aria-label="Programs on this page">
            <ul className="flex flex-wrap gap-2">
              {siteConfig.programs.map((program) => (
                <li key={program.id}>
                  <a
                    href={`#${program.id}`}
                    className="inline-flex min-h-11 items-center rounded-full border border-primary/20 bg-background px-4 font-semibold text-primary transition-colors hover:bg-primary hover:text-primary-foreground"
                  >
                    {program.name}
                  </a>
                </li>
              ))}
            </ul>
          </nav>
        </div>
      </header>

      {siteConfig.programs.map((program, index) => (
        <ProgramSection key={program.id} program={program} index={index} />
      ))}

      <section aria-labelledby="help-choose" className="bg-pink-soft">
        <Reveal className="page-container flex flex-col gap-4 py-10 md:py-14 lg:flex-row lg:items-center lg:justify-between lg:gap-10">
          <div className="flex flex-col gap-2">
            <h2 id="help-choose" className="text-2xl text-primary md:text-3xl">
              Not sure which program fits your child?
            </h2>
            <p className="text-lg">Call us or come and see the center: we will help you choose.</p>
          </div>
          <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
            {siteConfig.phones.map((phone) => (
              <a
                key={phone.tel}
                href={`tel:${phone.tel}`}
                className="inline-flex min-h-11 items-center font-semibold text-primary underline underline-offset-4"
              >
                {phone.display}
              </a>
            ))}
            <BookTourButton className="self-start sm:self-auto" />
          </div>
        </Reveal>
      </section>
    </main>
  );
}

function ProgramSection({ program, index }: { program: Program; index: number }) {
  const details = programDetails[program.id as keyof typeof programDetails];
  const alternate = index % 2 === 1;
  const titleId = `${program.id}-title`;
  // The first program is near the top of the page (its photo loads first):
  // it shows at once. The others fade in as they scroll into view.
  const Wrapper = index === 0 ? "div" : Reveal;

  return (
    <section
      id={program.id}
      aria-labelledby={titleId}
      // Leave room for the sticky header when a chip jumps here.
      className={cn("scroll-mt-20 md:scroll-mt-24", alternate ? "bg-sky-soft" : "bg-background")}
    >
      <Wrapper className="page-container grid gap-6 py-10 md:grid-cols-2 md:items-center md:gap-10 md:py-14 lg:gap-16 lg:py-20">
        <div
          className={cn(
            "relative aspect-[4/3] overflow-hidden rounded-3xl bg-muted md:aspect-[4/5] lg:aspect-[5/4]",
            alternate && "md:order-last",
          )}
        >
          <Image
            src={details.photo.src}
            alt={details.photo.alt}
            fill
            sizes="(min-width: 768px) 50vw, 100vw"
            placeholder="blur"
            loading={index === 0 ? "eager" : "lazy"}
            className="object-cover"
            style={{ objectPosition: details.photo.focus }}
          />
        </div>

        <div className="flex flex-col gap-4">
          {program.ages && (
            <p className="self-start rounded-full bg-pink-soft px-3 py-1 font-semibold">
              Ages {program.ages}
            </p>
          )}
          <h2 id={titleId} className="text-2xl text-primary md:text-3xl lg:text-4xl">
            {program.name}
          </h2>
          <p className="text-lg">{details.summary}</p>
          <ul className="flex flex-col gap-2">
            {details.highlights.map((highlight) => (
              <li key={highlight} className="flex gap-3">
                <CircleCheck className="mt-0.5 size-5 shrink-0 text-primary" aria-hidden />
                <span>{highlight}</span>
              </li>
            ))}
          </ul>
          <div className="flex flex-wrap gap-3 pt-2">
            <BookTourButton />
            <Link
              href="/enrollment"
              className={cn(
                buttonVariants({ variant: "outline" }),
                "h-11 border-primary/30 px-4 text-base text-primary",
              )}
            >
              <ClipboardList data-icon="inline-start" aria-hidden />
              Enrollment inquiry
            </Link>
          </div>
        </div>
      </Wrapper>
    </section>
  );
}
