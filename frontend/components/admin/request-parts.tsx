import { Mail, Phone } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "cn";

/** Status pill at the top right of an admin card. */
export function StatusBadge({ label, tone }: { label: string; tone: "waiting" | "done" | "closed" }) {
  return (
    <span
      className={cn(
        "shrink-0 rounded-full px-3 py-1 text-sm font-semibold",
        tone === "waiting" && "bg-sun/40 text-foreground",
        tone === "done" && "bg-sky-soft text-primary",
        tone === "closed" && "border border-border text-muted-foreground",
      )}
    >
      {label}
    </span>
  );
}

/** One label and its value, in a card's <dl>. */
export function Detail({ label, wide, children }: { label: string; wide?: boolean; children: ReactNode }) {
  return (
    <div className={cn("flex flex-col gap-0.5", wide && "md:col-span-2")}>
      <dt className="text-sm text-muted-foreground">{label}</dt>
      <dd>{children}</dd>
    </div>
  );
}

/** Tap-to-call and e-mail links, 44 px high for fingers. */
export function ContactLinks({ phone, email }: { phone?: string | null; email: string }) {
  const link = "inline-flex min-h-11 items-center gap-2 font-semibold text-primary underline underline-offset-4";
  return (
    <span className="flex flex-wrap gap-x-4">
      {phone && (
        <a href={`tel:${phone}`} className={link}>
          <Phone className="size-4" aria-hidden />
          {phone}
        </a>
      )}
      <a href={`mailto:${email}`} className={cn(link, "break-all")}>
        <Mail className="size-4 shrink-0" aria-hidden />
        {email}
      </a>
    </span>
  );
}

/** The parent's message, kept with its line breaks. */
export function MessageText({ children }: { children: string }) {
  return <span className="block rounded-lg bg-pink-soft p-3 whitespace-pre-line">{children}</span>;
}
