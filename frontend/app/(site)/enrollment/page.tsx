import type { Metadata } from "next";
import Link from "next/link";
import { CalendarHeart, ClipboardList, PhoneCall } from "lucide-react";

import { EnrollmentForm } from "@/components/forms/enrollment-form";
import { pageMetadata } from "@/lib/seo";
import { siteConfig } from "@/lib/site-config";

export const metadata: Metadata = pageMetadata({
  title: "Enrollment",
  description: `Enroll your child at ${siteConfig.name} in ${siteConfig.address.city}, Ohio: infant care, toddler care, preschool, school-age, before and after school, and summer camp. Send us a quick inquiry.`,
  path: "/enrollment",
});

// Mobile first: one column on phones (title, steps, form, phones);
// from lg, the form on the left and the steps and phones on the right.
export default function EnrollmentPage() {
  return (
    <main className="flex-1 bg-sky-soft">
      <div className="page-container flex flex-col gap-8 py-8 md:py-12 lg:py-16">
        <header className="flex flex-col gap-3">
          <h1 className="text-3xl text-primary md:text-4xl lg:text-5xl">Enrollment</h1>
          <p className="text-lg md:text-xl">
            Interested in a place for your child? Send us a short inquiry, with no documents to upload.
            We will get back to you to talk about the next steps.
          </p>
          <p className="text-muted-foreground">
            Would you like to see the center first?{" "}
            <Link href={siteConfig.bookTour.href} className="font-semibold text-primary underline underline-offset-4">
              Book a tour
            </Link>
            .
          </p>
        </header>

        <div className="grid gap-8 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)] lg:grid-rows-[auto_1fr] lg:items-start">
          <section aria-labelledby="how-it-works" className="flex flex-col gap-4 lg:col-start-2 lg:row-start-1">
            <h2 id="how-it-works" className="text-xl text-primary">
              How it works
            </h2>
            <ol className="grid gap-4 md:grid-cols-3 lg:grid-cols-1">
              <li className="flex gap-4 rounded-2xl bg-background p-4 md:p-5">
                <Step icon={ClipboardList} n={1} title="Tell us about your child">
                  Fill in the form with your child&apos;s first name, age and the program you are
                  interested in.
                </Step>
              </li>
              <li className="flex gap-4 rounded-2xl bg-background p-4 md:p-5">
                <Step icon={PhoneCall} n={2} title="We call you back">
                  We contact you to answer your questions and talk about the next steps.
                </Step>
              </li>
              <li className="flex gap-4 rounded-2xl bg-background p-4 md:p-5">
                <Step icon={CalendarHeart} n={3} title="Visit the center">
                  Come and meet our team.{" "}
                  <Link href={siteConfig.bookTour.href} className="font-semibold text-primary underline underline-offset-4">
                    Book a tour
                  </Link>{" "}
                  whenever you like.
                </Step>
              </li>
            </ol>
          </section>

          <section
            aria-label="Enrollment inquiry form"
            className="rounded-2xl bg-background p-5 shadow-sm md:p-8 lg:col-start-1 lg:row-span-2 lg:row-start-1"
          >
            <EnrollmentForm />
          </section>

          <aside className="flex flex-col gap-2 rounded-2xl bg-background p-5 lg:col-start-2">
            <h2 className="text-lg text-primary">Questions? Call us</h2>
            <ul className="flex flex-col gap-1">
              {siteConfig.phones.map((phone) => (
                <li key={phone.tel}>
                  <a
                    href={`tel:${phone.tel}`}
                    className="inline-flex min-h-11 items-center font-semibold text-primary underline underline-offset-4"
                  >
                    {phone.display}
                  </a>
                </li>
              ))}
            </ul>
            <p className="text-muted-foreground">
              {siteConfig.hours.days}, {siteConfig.hours.time}
            </p>
          </aside>
        </div>
      </div>
    </main>
  );
}

function Step({
  icon: Icon,
  n,
  title,
  children,
}: {
  icon: typeof ClipboardList;
  n: number;
  title: string;
  children: React.ReactNode;
}) {
  return (
    <>
      <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-pink-soft text-cta">
        <Icon className="size-5" aria-hidden />
      </span>
      <div className="flex flex-col gap-1">
        <h3 className="text-lg text-primary">
          <span className="sr-only">Step {n}: </span>
          {title}
        </h3>
        <p className="text-muted-foreground">{children}</p>
      </div>
    </>
  );
}
