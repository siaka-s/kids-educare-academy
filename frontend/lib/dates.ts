// Dates of the center, always shown in Ohio time (America/New_York),
// whatever the time zone of the phone or computer showing them.

export const CENTER_TIME_ZONE = "America/New_York";

/** "YYYY-MM-DD" in Ohio, `monthsAhead` months from today. Browser only. */
export function ohioDate(monthsAhead = 0): string {
  const date = new Date();
  date.setMonth(date.getMonth() + monthsAhead);
  // en-CA formats dates as YYYY-MM-DD.
  return new Intl.DateTimeFormat("en-CA", { timeZone: CENTER_TIME_ZONE }).format(date);
}

/** "2026-12-18" → "Friday, December 18, 2026". A calendar day: no time zone. */
export function formatDay(day: string): string {
  const [y, m, d] = day.split("-").map(Number);
  return new Intl.DateTimeFormat("en-US", {
    weekday: "long",
    month: "long",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(y, m - 1, d)));
}

/** An instant from the API → "Fri, Dec 18, 2026, 9:30 AM" in Ohio. */
export function formatDateTime(iso: string): string {
  return new Intl.DateTimeFormat("en-US", {
    weekday: "short",
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
    timeZone: CENTER_TIME_ZONE,
  }).format(new Date(iso));
}

/** An instant from the API → date and time inputs, in Ohio. */
export function toOhioInputs(iso: string): { date: string; time: string } {
  const parts = new Intl.DateTimeFormat("en-CA", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone: CENTER_TIME_ZONE,
  }).formatToParts(new Date(iso));
  const get = (type: Intl.DateTimeFormatPartTypes) => parts.find((p) => p.type === type)?.value ?? "";
  return { date: `${get("year")}-${get("month")}-${get("day")}`, time: `${get("hour")}:${get("minute")}` };
}

/** "2026-12-18" → "December 18, 2026". A calendar day: no time zone. */
export function formatDate(day: string): string {
  const [y, m, d] = day.split("-").map(Number);
  return new Intl.DateTimeFormat("en-US", {
    month: "long",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(y, m - 1, d)));
}
