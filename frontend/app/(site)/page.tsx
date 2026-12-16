import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { Suspense } from "react";
import { ArrowRight, Baby, Clock, House, MapPin, Navigation, Phone, Shapes } from "lucide-react";
import { cn } from "cn";

import { BookTourButton } from "@/components/book-tour-button";
import { Reveal } from "@/components/reveal";
import { ReviewList, ReviewListFallback } from "@/components/review-list";
import { ServiceArea } from "@/components/service-area";
import { VideoStory } from "@/components/video-story";
import { buttonVariants } from "@/components/ui/button";
import { programDetails } from "@/lib/program-details";
import { pageMetadata } from "@/lib/seo";
import { fullAddress, mapsEmbedUrl, mapsUrl, servingList, siteConfig } from "@/lib/site-config";
import welcomeClassroom from "@/public/images/center-welcome-classroom.jpg";

export const metadata: Metadata = pageMetadata({
  title: `${siteConfig.name} | Child Care in ${siteConfig.address.city}, Ohio`,
  description: `Infant care, toddler care, preschool, school-age care, before and after school and summer camp in ${siteConfig.address.city}, Ohio. Open ${siteConfig.hours.days}, ${siteConfig.hours.time}. Serving ${servingList()}.`,
  path: "/",
  absoluteTitle: true,
});

// Only what the client's photos and brief show: no license, curriculum,
// meals or staff claims until she confirms them.
const highlights = [
  {
    icon: Baby,
    title: "From babies to school-age",
    text: "Infant, toddler, preschool and school-age care under one roof, so siblings can stay together.",
  },
  {
    icon: Clock,
    title: `Open ${siteConfig.hours.time}`,
    text: `${siteConfig.hours.days}, with before and after school care that fits working parents' days.`,
  },
  {
    icon: Shapes,
    title: "Learning through play",
    text: "Letters, numbers, shapes, stories, arts and crafts, every day, at each child's pace.",
  },
  {
    icon: House,
    title: "A room for every age",
    text: "Bright, welcoming rooms set up for infants, toddlers, preschoolers and older kids.",
  },
];

const linkClass = "font-semibold text-primary underline underline-offset-4";

// Mobile first: one column on phones, in reading order. Wider screens get
// side-by-side layouts (hero, center, visit) and grids (highlights, programs).
export default function Home() {
  return (
    <main className="flex-1">
      {/* 1. Hero */}
      <section aria-labelledby="hero-title">
        <div className="page-container grid gap-8 py-8 md:py-12 lg:grid-cols-2 lg:items-center lg:gap-12 lg:py-16">
          <div className="flex flex-col items-start gap-5">
            <p className="font-semibold text-muted-foreground">{siteConfig.name}</p>
            <h1 id="hero-title" className="text-4xl text-primary md:text-5xl xl:text-6xl">
              Child care in {siteConfig.address.city}, Ohio, where every child can learn and grow
            </h1>
            <p className="max-w-[60ch] text-lg md:text-xl">
              A warm, caring place for infants, toddlers, preschoolers and school-age children. Open{" "}
              {siteConfig.hours.days}, {siteConfig.hours.time}.
            </p>
            <div className="flex flex-wrap gap-3">
              <BookTourButton />
              <a
                href={`tel:${siteConfig.phones[0].tel}`}
                className={cn(buttonVariants({ variant: "outline" }), "h-11 border-primary/30 px-4 text-base text-primary")}
              >
                <Phone data-icon="inline-start" aria-hidden />
                Call {siteConfig.phones[0].local}
              </a>
            </div>
          </div>
          <div className="relative aspect-[4/3] overflow-hidden rounded-3xl bg-muted lg:aspect-[5/4]">
            <Image
              src={welcomeClassroom}
              alt="A bright classroom at Kids Educare Academy, with a colorful table and chairs under a “Welcome” banner"
              fill
              sizes="(min-width: 1024px) 50vw, 100vw"
              placeholder="blur"
              loading="eager"
              fetchPriority="high"
              className="object-cover"
              style={{ objectPosition: "50% 60%" }}
            />
          </div>
        </div>
      </section>

      {/* 2. Highlights */}
      <section aria-labelledby="why-title" className="bg-sky-soft">
        <Reveal className="page-container flex flex-col gap-6 py-10 md:py-14 lg:py-16">
          <h2 id="why-title" className="text-2xl text-primary md:text-3xl lg:text-4xl">
            Why families choose us
          </h2>
          <ul className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            {highlights.map(({ icon: Icon, title, text }) => (
              <li key={title} className="flex gap-4 rounded-2xl bg-background p-5 xl:flex-col">
                <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-pink-soft text-primary">
                  <Icon className="size-5" aria-hidden />
                </span>
                <div className="flex flex-col gap-1">
                  <h3 className="text-lg text-primary">{title}</h3>
                  <p className="text-muted-foreground">{text}</p>
                </div>
              </li>
            ))}
          </ul>
        </Reveal>
      </section>

      {/* 3. Programs */}
      <section aria-labelledby="programs-title">
        <Reveal className="page-container flex flex-col gap-6 py-10 md:py-14 lg:py-16">
          <div className="flex flex-col gap-2 md:flex-row md:items-end md:justify-between md:gap-6">
            <h2 id="programs-title" className="text-2xl text-primary md:text-3xl lg:text-4xl">
              Our programs
            </h2>
            <Link href="/programs" className={cn(linkClass, "inline-flex min-h-11 items-center gap-1")}>
              See all programs
              <ArrowRight className="size-4" aria-hidden />
            </Link>
          </div>
          <ul className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
            {siteConfig.programs.map((program) => {
              const details = programDetails[program.id];
              return (
                <li key={program.id}>
                  <Link
                    href={`/programs#${program.id}`}
                    className="group flex h-full flex-col overflow-hidden rounded-2xl border bg-background transition-shadow hover:shadow-md focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
                  >
                    <div className="relative aspect-[4/3] bg-muted">
                      <Image
                        src={details.photo.src}
                        alt=""
                        fill
                        sizes="(min-width: 1024px) 33vw, (min-width: 768px) 50vw, 100vw"
                        placeholder="blur"
                        className="object-cover"
                        style={{ objectPosition: details.photo.focus }}
                      />
                    </div>
                    <div className="flex flex-1 flex-col gap-2 p-5">
                      <h3 className="text-xl text-primary">{program.name}</h3>
                      {"ages" in program && <p className="font-semibold">Ages {program.ages}</p>}
                      <p className="flex-1 text-muted-foreground">{details.summary}</p>
                      <span className="inline-flex items-center gap-1 font-semibold text-primary group-hover:underline">
                        Learn more
                        <ArrowRight className="size-4" aria-hidden />
                      </span>
                    </div>
                  </Link>
                </li>
              );
            })}
          </ul>
        </Reveal>
      </section>

      {/* 4. The center */}
      <section aria-labelledby="center-title" className="bg-pink-soft">
        <Reveal className="page-container grid gap-8 py-10 md:py-14 lg:grid-cols-2 lg:items-center lg:gap-12 lg:py-16">
          <div className="flex flex-col items-start gap-4">
            <h2 id="center-title" className="text-2xl text-primary md:text-3xl lg:text-4xl">
              A bright, welcoming center
            </h2>
            <p className="text-lg">
              Our rooms are clean, colorful and set up for each age, from a quiet nursery with cribs to a
              school-age room for homework and projects.
            </p>
            <p className="text-lg">
              Every day, children learn through play: shapes, letters, colors and crafts. Watch a short
              virtual tour and a day of activities, then come and see for yourself.
            </p>
            <BookTourButton />
          </div>
          {/* Two story-like video cards, side by side on every screen. */}
          <div className="grid grid-cols-2 gap-3 md:gap-4">
            <VideoStory video="tour" />
            <VideoStory video="activities" />
          </div>
        </Reveal>
      </section>

      {/* 5. Reviews */}
      <section aria-labelledby="reviews-title" className="bg-sky-soft">
        <Reveal className="page-container flex flex-col gap-6 py-10 md:py-14 lg:py-16">
          <div className="flex flex-col gap-2 md:flex-row md:items-end md:justify-between md:gap-6">
            <h2 id="reviews-title" className="text-2xl text-primary md:text-3xl lg:text-4xl">
              What families say
            </h2>
            <Link href="/reviews" className={cn(linkClass, "inline-flex min-h-11 items-center gap-1")}>
              Read all reviews
              <ArrowRight className="size-4" aria-hidden />
            </Link>
          </div>
          {/* The page shell is static; the reviews stream in at request time. */}
          <Suspense fallback={<ReviewListFallback />}>
            <ReviewList limit={2} />
          </Suspense>
        </Reveal>
      </section>

      {/* 6. Visit us */}
      <section aria-labelledby="visit-title">
        <Reveal className="page-container grid gap-8 py-10 md:py-14 lg:grid-cols-2 lg:items-start lg:gap-12 lg:py-16">
          <div className="flex flex-col items-start gap-5">
            <h2 id="visit-title" className="text-2xl text-primary md:text-3xl lg:text-4xl">
              Visit us in {siteConfig.address.city}
            </h2>
            <dl className="flex flex-col gap-4">
              <div className="flex gap-3">
                <dt>
                  <MapPin className="mt-0.5 size-5 text-primary" aria-hidden />
                  <span className="sr-only">Address</span>
                </dt>
                <dd className="flex flex-col items-start">
                  <span>{fullAddress()}</span>
                  <a
                    href={mapsUrl()}
                    target="_blank"
                    rel="noopener noreferrer"
                    className={cn(linkClass, "inline-flex min-h-11 items-center gap-1")}
                  >
                    <Navigation className="size-4" aria-hidden />
                    Get directions
                    <span className="sr-only"> (opens Google Maps)</span>
                  </a>
                </dd>
              </div>
              <div className="flex gap-3">
                <dt>
                  <Clock className="mt-0.5 size-5 text-primary" aria-hidden />
                  <span className="sr-only">Hours</span>
                </dt>
                <dd>
                  {siteConfig.hours.days}, {siteConfig.hours.time}
                </dd>
              </div>
              <div className="flex gap-3">
                <dt>
                  <Phone className="mt-3 size-5 text-primary" aria-hidden />
                  <span className="sr-only">Phone</span>
                </dt>
                <dd className="flex flex-col">
                  {siteConfig.phones.map((phone) => (
                    <a key={phone.tel} href={`tel:${phone.tel}`} className={cn(linkClass, "inline-flex min-h-11 items-center")}>
                      {phone.display}
                    </a>
                  ))}
                </dd>
              </div>
            </dl>
            <BookTourButton />
            <ServiceArea className="pt-2" />
          </div>

          {/* Loaded only when scrolled near (lazy): lighter on phones. */}
          <div className="overflow-hidden rounded-2xl bg-muted">
            <iframe
              src={mapsEmbedUrl()}
              title={`Map: ${siteConfig.name}, ${fullAddress()}`}
              loading="lazy"
              allowFullScreen
              className="aspect-4/3 w-full border-0"
            />
          </div>
        </Reveal>
      </section>
    </main>
  );
}
