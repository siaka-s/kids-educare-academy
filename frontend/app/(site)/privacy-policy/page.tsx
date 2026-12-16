import type { Metadata } from "next";
import Link from "next/link";

import { CookieSettingsButton } from "@/components/cookie-settings-button";
import { analyticsEnabled } from "@/lib/analytics";
import { pageMetadata } from "@/lib/seo";
import { fullAddress, siteConfig } from "@/lib/site-config";

export const metadata: Metadata = pageMetadata({
  title: "Privacy Policy",
  description: `How ${siteConfig.name} in ${siteConfig.address.city}, Ohio, collects, uses and protects the information you share through this website.`,
  path: "/privacy-policy",
});

// Update this date whenever the policy changes.
const LAST_UPDATED = "December 16, 2026";

// Section ids and titles, for the "On this page" list (computers only).
const SECTIONS = [
  ["who", "Who we are"],
  ["collect", "What we collect, and why"],
  ["not-do", "What we never do"],
  ["children", "Children's information"],
  ["providers", "Services that help us run the website"],
  ["cookies", "Cookies and technical data"],
  ["keep", "How long we keep your information"],
  ["choices", "Your choices"],
  ["changes", "Changes to this policy"],
  ["contact-us", "Contact us"],
] as const;

// Says only what the site really does. Google Analytics is described only
// when it is turned on (NEXT_PUBLIC_GA_ID): its terms require disclosure.
export default function PrivacyPolicyPage() {
  const name = siteConfig.name;
  return (
    <main className="flex-1">
      <header className="bg-sky-soft">
        <div className="page-container flex flex-col gap-3 py-8 md:py-12 lg:py-16">
          <h1 className="text-3xl text-primary md:text-4xl lg:text-5xl">Privacy Policy</h1>
          <p className="max-w-[70ch] text-lg md:text-xl">
            We take the trust of families seriously. This page explains, in plain words, what
            information we collect through this website, why, and what we do with it.
          </p>
          <p className="text-muted-foreground">Last updated: {LAST_UPDATED}</p>
        </div>
      </header>

      <div className="page-container grid gap-10 py-8 md:py-12 lg:grid-cols-[minmax(0,70ch)_minmax(14rem,1fr)] lg:items-start lg:gap-16 lg:py-16">
        <div className="flex flex-col gap-8 lg:order-first text-lg [&_a]:font-semibold [&_a]:text-primary [&_a]:underline [&_a]:underline-offset-4 [&_h2]:text-2xl [&_h2]:text-primary [&_li]:ml-6 [&_li]:list-disc [&_section]:flex [&_section]:scroll-mt-28 [&_section]:flex-col [&_section]:gap-3 [&_ul]:flex [&_ul]:flex-col [&_ul]:gap-2">
          <section aria-labelledby="who">
            <h2 id="who">Who we are</h2>
            <p>
              {name} is a child care center located at {fullAddress()}. In this policy, “we” and “us”
              mean {name}.
            </p>
          </section>

          <section aria-labelledby="collect">
            <h2 id="collect">What we collect, and why</h2>
            <p>We only collect what you choose to send us through our forms:</p>
            <ul>
              <li>
                <strong>Tour request</strong>: your name, email, phone number, the day and time of day you
                would like to visit, and an optional message. We use them to arrange your visit.
              </li>
              <li>
                <strong>Enrollment inquiry</strong>: your name, email and phone number, and, about your
                child, <strong>only their first name, age and desired start date</strong>, the program
                you are interested in and an optional message. We use them to answer your inquiry and
                talk about the next steps.
              </li>
              <li>
                <strong>Contact form</strong>: your name, email, phone number and message, to answer you.
              </li>
              <li>
                <strong>Review</strong>: the name you enter, your rating and your comment. A review is
                only published after we approve it, and then the name you entered is shown with it. You
                can use your first name and the initial of your last name.
              </li>
            </ul>
            <p>
              When you send a tour request, an enrollment inquiry or a message, we send you an email to
              confirm that we received it, and we may call or email you to follow up.
            </p>
          </section>

          <section aria-labelledby="not-do">
            <h2 id="not-do">What we never do</h2>
            <ul>
              <li>We do not sell or rent your information.</li>
              <li>We do not share it for advertising or marketing.</li>
              <li>We do not take payments or ask for documents on this website.</li>
            </ul>
          </section>

          <section aria-labelledby="children">
            <h2 id="children">Children&apos;s information</h2>
            <p>
              This website is meant for parents and guardians. We do not ask children for any
              information. About a child, we only ask the parent for the first name, age and desired
              start date, and nothing else.
            </p>
          </section>

          <section aria-labelledby="providers">
            <h2 id="providers">Services that help us run the website</h2>
            <ul>
              <li>
                <strong>Hosting</strong>: the website and its data are stored on a server rented from
                OVHcloud.
              </li>
              <li>
                <strong>Email</strong>: Resend sends the confirmation and notification emails for us.
              </li>
              <li>
                <strong>Google Maps</strong>: the map on our home and contact pages is provided by
                Google. When the map loads, Google receives information such as your IP address, as with
                any visit to a Google service, and{" "}
                <a href="https://policies.google.com/privacy" target="_blank" rel="noopener noreferrer">
                  Google&apos;s privacy policy
                  <span className="sr-only"> (opens in a new tab)</span>
                </a>{" "}
                applies.
              </li>
              {analyticsEnabled && (
                <li>
                  <strong>Google Analytics</strong>, only if you accept it: it counts visits and shows us which
                  pages are useful. We turned off Google signals and ad personalization.
                </li>
              )}
            </ul>
            <p>
              Our videos are served from our own server, not from YouTube or another video platform.
            </p>
          </section>

          <section aria-labelledby="cookies">
            <h2 id="cookies">Cookies and technical data</h2>
            {analyticsEnabled ? (
              <>
                <p>
                  We do not use advertising cookies. With your permission only, we use Google Analytics, which
                  sets cookies in your browser (their names start with <code>_ga</code>) to count visits and
                  see how families use the website. If you decline, Google Analytics is not loaded at all. Your
                  choice is saved in your browser, and you can change it at any time:{" "}
                  <CookieSettingsButton className="font-semibold text-primary" />.
                </p>
                <p>The only other cookie is the sign-in cookie of our staff area, used by our team alone.</p>
              </>
            ) : (
              <p>
                Our public pages do not use cookies, and we do not use advertising or tracking tools. The
                only cookie is the sign-in cookie of our staff area, used by our team alone.
              </p>
            )}
            <p>
              To protect our forms from spam, our server briefly keeps track of how many forms are sent
              from each internet address. Like most websites, it may also keep short technical records
              (such as your IP address and browser type) to keep the website secure and working.
            </p>
          </section>

          <section aria-labelledby="keep">
            <h2 id="keep">How long we keep your information</h2>
            <p>
              We keep your requests only as long as we need them to answer you and follow up, and we
              delete them when they are no longer useful. You can ask us at any time to delete yours.
            </p>
          </section>

          <section aria-labelledby="choices">
            <h2 id="choices">Your choices</h2>
            <p>
              You can ask us what information we have about you, ask us to correct it, or ask us to
              delete it. Just call us or visit us, using the details below.
            </p>
          </section>

          <section aria-labelledby="changes">
            <h2 id="changes">Changes to this policy</h2>
            <p>
              If we change this policy, we will update it on this page, with a new “Last updated” date.
            </p>
          </section>

          <section aria-labelledby="contact-us">
            <h2 id="contact-us">Contact us</h2>
            <p>Questions about this policy or your information? Reach us at:</p>
            <ul>
              {siteConfig.phones.map((phone) => (
                <li key={phone.tel}>
                  <a href={`tel:${phone.tel}`} className="inline-flex min-h-11 items-center">
                    {phone.display}
                  </a>
                </li>
              ))}
              <li>
                {name}, {fullAddress()}
              </li>
            </ul>
            <p>
              You can also use our <Link href="/contact">contact form</Link>.
            </p>
          </section>
        </div>

        {/* Computers only: the page is long, and the right side would be empty. */}
        <nav aria-label="On this page" className="hidden lg:sticky lg:top-28 lg:block">
          <div className="flex flex-col gap-2 rounded-2xl bg-sky-soft p-5">
            <p className="font-heading text-lg text-primary">On this page</p>
            <ul className="flex flex-col">
              {SECTIONS.map(([id, title]) => (
                <li key={id}>
                  <a href={`#${id}`} className="inline-flex min-h-11 items-center text-primary hover:underline">
                    {title}
                  </a>
                </li>
              ))}
            </ul>
          </div>
        </nav>
      </div>
    </main>
  );
}
