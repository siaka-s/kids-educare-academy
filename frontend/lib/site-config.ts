// Every fact about the center, written once and imported everywhere
// (header, footer, call bar, contact page, JSON-LD). Never copy these
// values into a page.

export type Phone = {
  /** As shown to visitors. */
  display: string;
  /** Without the country code, where space is short (call bar). */
  local: string;
  /** For tel: links, international format. */
  tel: string;
};

export type NavLink = {
  href: string;
  label: string;
};

export type Program = {
  /** Same value as the API ("infant", "toddler"...). */
  id: string;
  name: string;
  /** Age range, when the program has one. */
  ages?: string;
};

export const siteConfig = {
  name: "Kids Educare Academy",
  // Public address of the site (canonical links, sitemap, Open Graph, JSON-LD).
  url: "https://kidseducareacademy.net",
  // Short pitch, reused in page descriptions and structured data.
  tagline: "Child care in Etna, Ohio, for infants, toddlers, preschoolers and school-age children.",

  address: {
    street: "12958 National Rd SW, Unit C",
    city: "Etna",
    region: "OH",
    postalCode: "43062",
    country: "US",
  },

  hours: {
    days: "Monday to Friday",
    time: "7:00 AM to 6:00 PM",
    // Machine-readable, for JSON-LD (schema.org).
    dayOfWeek: ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday"],
    opens: "07:00",
    closes: "18:00",
  },

  phones: [
    { display: "+1 614-779-7283", local: "614-779-7283", tel: "+16147797283" },
    { display: "+1 614-753-1284", local: "614-753-1284", tel: "+16147531284" },
  ] satisfies Phone[],

  // Towns served (local SEO).
  serving: ["Etna", "Pataskala", "Reynoldsburg", "Pickerington", "Kirkersville"],

  privacyPolicy: { href: "/privacy-policy", label: "Privacy Policy" } satisfies NavLink,

  // Main menu, in order.
  nav: [
    { href: "/", label: "Home" },
    { href: "/programs", label: "Programs" },
    { href: "/enrollment", label: "Enrollment" },
    { href: "/reviews", label: "Reviews" },
    { href: "/contact", label: "Contact" },
  ] satisfies NavLink[],

  // The main call to action, on every page.
  bookTour: { href: "/book-a-tour", label: "Book a Tour" } satisfies NavLink,

  programs: [
    { id: "infant", name: "Infant Care", ages: "0–18 months" },
    { id: "toddler", name: "Toddler Care", ages: "1–3 years" },
    { id: "preschool", name: "Preschool & Pre-K", ages: "3–5 years" },
    { id: "school_age", name: "School-Age", ages: "5 years and up" },
    { id: "before_after_school", name: "Before & After School" },
    { id: "summer_camp", name: "Summer Camp" },
  ] satisfies Program[],
} as const;

/** "12958 National Rd SW, Unit C, Etna, OH 43062" */
export function fullAddress(): string {
  const a = siteConfig.address;
  return `${a.street}, ${a.city}, ${a.region} ${a.postalCode}`;
}

/** Google Maps link to the center (opens the app on phones). */
export function mapsUrl(): string {
  return `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(`${siteConfig.name}, ${fullAddress()}`)}`;
}

/** Google Maps directions from a nearby town to the center. */
export function directionsFromUrl(town: string): string {
  const origin = `${town}, ${siteConfig.address.region}`;
  const destination = `${siteConfig.name}, ${fullAddress()}`;
  return `https://www.google.com/maps/dir/?api=1&origin=${encodeURIComponent(origin)}&destination=${encodeURIComponent(destination)}`;
}

/** "Etna, Pataskala, Reynoldsburg, Pickerington and Kirkersville" */
export function servingList(): string {
  const towns = [...siteConfig.serving];
  const last = towns.pop();
  return `${towns.join(", ")} and ${last}`;
}

/**
 * Google Maps embed (iframe) centered on the address, no API key needed.
 * The address, not the name: the center has no Google Business profile yet.
 */
export function mapsEmbedUrl(): string {
  return `https://www.google.com/maps?q=${encodeURIComponent(fullAddress())}&output=embed`;
}

/**
 * A child's age as the parent chose it (in months): "Under 1 month",
 * "14 months", then whole years from 2: "3 years".
 */
export function childAgeLabel(months: number): string {
  if (months < 1) return "Under 1 month";
  if (months < 24) return `${months} ${months === 1 ? "month" : "months"}`;
  return `${Math.floor(months / 12)} years`;
}

/** "Toddler Care" for "toddler"; the id itself if unknown. */
export function programName(id: string): string {
  return siteConfig.programs.find((program) => program.id === id)?.name ?? id;
}
