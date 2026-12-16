import type { Metadata } from "next";
import { Clock, MapPin, Navigation, Phone } from "lucide-react";

import { ContactForm } from "@/components/forms/contact-form";
import { ServiceArea } from "@/components/service-area";
import { buttonVariants } from "@/components/ui/button";
import { pageMetadata } from "@/lib/seo";
import { fullAddress, mapsEmbedUrl, mapsUrl, servingList, siteConfig } from "@/lib/site-config";

export const metadata: Metadata = pageMetadata({
  title: "Contact",
  description: `Call, visit or write to ${siteConfig.name}, ${fullAddress()}. Open ${siteConfig.hours.days}, ${siteConfig.hours.time}. Serving ${servingList()}.`,
  path: "/contact",
});

const cardClassName = "flex flex-col gap-3 rounded-2xl bg-background p-5 md:p-6";

// Call and directions buttons: light blue fill, deep blue bold text, so
// they clearly look tappable on the white cards.
// "ghost" sets no color of its own, so these ones apply.
const actionClassName = buttonVariants({
  variant: "ghost",
  size: "lg",
  className: "h-12 w-full bg-sky-soft text-base font-semibold text-primary",
});

// Mobile first, on phones: title, call / visit / hours, form, then the
// map last (the heaviest part, loaded only when scrolled near).
// From lg: details and map on the left, the form on the right.
export default function ContactPage() {
  const a = siteConfig.address;
  return (
    <main className="flex-1 bg-sky-soft">
      <div className="page-container flex flex-col gap-8 py-8 md:py-12 lg:py-16">
        <header className="flex flex-col gap-3">
          <h1 className="text-3xl text-primary md:text-4xl lg:text-5xl">Contact us</h1>
          <p className="text-lg md:text-xl">
            A question about our programs or your child&apos;s day? Call us, come and see us, or send
            us a message.
          </p>
        </header>

        <div className="grid gap-8 lg:grid-cols-2 lg:grid-rows-[auto_1fr] lg:items-start">
          <div className="grid gap-4 md:grid-cols-3 lg:grid-cols-1 xl:grid-cols-3">
            <section aria-labelledby="call-us" className={cardClassName}>
              <h2 id="call-us" className="flex items-center gap-2 text-xl text-primary">
                <Phone className="size-5" aria-hidden />
                Call us
              </h2>
              <ul className="flex flex-col gap-2">
                {siteConfig.phones.map((phone) => (
                  <li key={phone.tel}>
                    <a
                      href={`tel:${phone.tel}`}
                      className={actionClassName}
                    >
                      <Phone data-icon="inline-start" aria-hidden />
                      {phone.display}
                    </a>
                  </li>
                ))}
              </ul>
            </section>

            <section aria-labelledby="visit-us" className={cardClassName}>
              <h2 id="visit-us" className="flex items-center gap-2 text-xl text-primary">
                <MapPin className="size-5" aria-hidden />
                Visit us
              </h2>
              <address className="not-italic">
                {a.street}
                <br />
                {a.city}, {a.region} {a.postalCode}
              </address>
              <a
                href={mapsUrl()}
                target="_blank"
                rel="noopener noreferrer"
                className={actionClassName}
              >
                <Navigation data-icon="inline-start" aria-hidden />
                Get directions
                <span className="sr-only"> (opens Google Maps)</span>
              </a>
            </section>

            <section aria-labelledby="hours" className={cardClassName}>
              <h2 id="hours" className="flex items-center gap-2 text-xl text-primary">
                <Clock className="size-5" aria-hidden />
                Hours
              </h2>
              <p>
                {siteConfig.hours.days}
                <br />
                <span className="font-semibold">{siteConfig.hours.time}</span>
              </p>
            </section>
          </div>

          <section
            aria-label="Contact form"
            className="rounded-2xl bg-background p-5 shadow-sm md:p-8 lg:col-start-2 lg:row-span-2 lg:row-start-1"
          >
            <ContactForm />
          </section>

          {/* The map and the nearby towns share the left column, under the cards. */}
          <div className="flex flex-col gap-6 lg:col-start-1 lg:row-start-2">
            {/* Loaded only when scrolled near (lazy): lighter on phones. */}
            <div className="overflow-hidden rounded-2xl bg-background">
              <iframe
                src={mapsEmbedUrl()}
                title={`Map: ${siteConfig.name}, ${fullAddress()}`}
                loading="lazy"
                allowFullScreen
                className="aspect-4/3 w-full border-0 md:aspect-video"
              />
            </div>
            <ServiceArea className="rounded-2xl bg-background p-5 md:p-6" />
          </div>
        </div>
      </div>
    </main>
  );
}
