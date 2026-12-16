import type { Metadata } from "next";
import Link from "next/link";
import { CalendarCheck, PhoneCall, Smile } from "lucide-react";

import { TourRequestForm } from "@/components/forms/tour-request-form";
import { pageMetadata } from "@/lib/seo";
import { fullAddress, siteConfig } from "@/lib/site-config";

export const metadata: Metadata = pageMetadata({
  title: "Book a Tour",
  description: `Visit ${siteConfig.name} in ${siteConfig.address.city}, Ohio. Suggest a day for your tour and we will call you back to confirm a time.`,
  path: "/book-a-tour",
});

const steps = [
  { icon: CalendarCheck, title: "Suggest a day", text: "Choose the day and the time of day that suit you." },
  { icon: PhoneCall, title: "We contact you", text: "We call or e-mail you to agree on an exact time." },
  { icon: Smile, title: "Come and visit", text: "Meet our team and see the classrooms with your child." },
];

// Mobile first: one column on phones (title, steps, form, phones);
// from lg, the form on the left and the help box on the right.
export default function BookATourPage() {
  return (
    <main className="flex-1 bg-sky-soft">
      <div className="page-container flex flex-col gap-8 py-8 md:py-12 lg:py-16">
        <header className="flex flex-col gap-3">
          <h1 className="text-3xl text-primary md:text-4xl lg:text-5xl">Book a Tour</h1>
          <p className="text-lg md:text-xl">
            Come and see where your child will learn and play. Tell us when you would like to visit,
            and we will get back to you to confirm.
          </p>
          <p className="text-muted-foreground">
            Ready to enroll?{" "}
            <Link href="/enrollment" className="font-semibold text-primary underline underline-offset-4">
              Send an enrollment inquiry
            </Link>
            .
          </p>
        </header>

        <div className="grid gap-8 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)] lg:grid-rows-[auto_1fr] lg:items-start">
          <ol className="grid gap-4 md:grid-cols-3 lg:col-start-2 lg:row-start-1 lg:grid-cols-1">
            {steps.map((step, i) => (
              <li key={step.title} className="flex gap-4 rounded-2xl bg-background p-4 md:p-5">
                <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-pink-soft text-cta">
                  <step.icon className="size-5" aria-hidden />
                </span>
                <div className="flex flex-col gap-1">
                  <h2 className="text-lg text-primary">
                    <span className="sr-only">Step {i + 1}: </span>
                    {step.title}
                  </h2>
                  <p className="text-muted-foreground">{step.text}</p>
                </div>
              </li>
            ))}
          </ol>

          <section
            aria-label="Tour request form"
            className="rounded-2xl bg-background p-5 shadow-sm md:p-8 lg:col-start-1 lg:row-span-2 lg:row-start-1"
          >
            <TourRequestForm />
          </section>

          <aside className="flex flex-col gap-2 rounded-2xl bg-background p-5 lg:col-start-2">
            <h2 className="text-lg text-primary">Prefer to call?</h2>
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
              <br />
              {fullAddress()}
            </p>
          </aside>
        </div>
      </div>
    </main>
  );
}
