import { Clock, MapPin, Phone } from "lucide-react";
import Image from "next/image";
import Link from "next/link";

import { BookTourButton } from "@/components/book-tour-button";
import { CookieSettingsButton } from "@/components/cookie-settings-button";
import { fullAddress, mapsUrl, servingList, siteConfig } from "@/lib/site-config";

// Footer of every public page: address, hours, phones, links.
export function SiteFooter() {
  const { address, hours, phones } = siteConfig;

  return (
    <footer className="border-t bg-sky-soft">
      <div className="page-container grid gap-8 py-10 sm:grid-cols-2 lg:grid-cols-4">
        <div className="flex flex-col gap-4">
          <Link href="/" className="self-start rounded-lg">
            {/* The mark has a white background: shown on a white tile. */}
            <span className="block rounded-lg bg-background p-2">
              <Image
                src="/brand/logo-mark.png"
                alt={`${siteConfig.name}, home`}
                width={735}
                height={625}
                className="h-16 w-auto"
              />
            </span>
          </Link>
          <BookTourButton size="default" className="self-start" />
        </div>

        <div className="flex flex-col gap-3">
          <h2 className="text-base font-semibold text-primary">Visit us</h2>
          <address className="not-italic">
            <a
              href={mapsUrl()}
              target="_blank"
              rel="noopener noreferrer"
              className="flex gap-2 hover:text-primary hover:underline"
            >
              <MapPin className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
              <span>
                {address.street}
                <br />
                {address.city}, {address.region} {address.postalCode}
                <span className="sr-only"> (opens Google Maps)</span>
              </span>
            </a>
          </address>
          <p className="flex gap-2">
            <Clock className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
            <span>
              {hours.days}
              <br />
              {hours.time}
            </span>
          </p>
        </div>

        <div className="flex flex-col gap-3">
          <h2 className="text-base font-semibold text-primary">Call us</h2>
          <ul className="flex flex-col gap-2">
            {phones.map((phone) => (
              <li key={phone.tel}>
                <a href={`tel:${phone.tel}`} className="flex min-h-11 items-center gap-2 font-medium hover:text-primary hover:underline">
                  <Phone className="size-4 shrink-0 text-primary" aria-hidden />
                  {phone.display}
                </a>
              </li>
            ))}
          </ul>
        </div>

        <nav aria-label="Footer" className="flex flex-col gap-3">
          <h2 className="text-base font-semibold text-primary">Explore</h2>
          <ul className="flex flex-col gap-2">
            {[...siteConfig.nav, siteConfig.bookTour, siteConfig.privacyPolicy].map((link) => (
              <li key={link.href}>
                <Link href={link.href} className="hover:text-primary hover:underline">
                  {link.label}
                </Link>
              </li>
            ))}
            <li>
              <CookieSettingsButton className="no-underline hover:text-primary hover:underline" />
            </li>
          </ul>
        </nav>
      </div>

      <div className="border-t">
        <div className="page-container flex flex-col gap-1 py-4 text-sm text-muted-foreground sm:flex-row sm:justify-between">
          <p>Serving families in {servingList()}.</p>
          <p>
            © {siteConfig.name} · {fullAddress()}
          </p>
        </div>
      </div>
    </footer>
  );
}
