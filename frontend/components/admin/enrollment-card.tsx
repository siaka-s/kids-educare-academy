"use client";

import { DeleteRequest } from "@/components/admin/delete-request";
import { HandledToggle } from "@/components/admin/handled-toggle";
import { ContactLinks, Detail, MessageText, StatusBadge } from "@/components/admin/request-parts";
import { api, type EnrollmentInquiry } from "@/lib/api";
import { formatDate, formatDateTime } from "@/lib/dates";
import { childAgeLabel, programName } from "@/lib/site-config";

type EnrollmentCardProps = {
  inquiry: EnrollmentInquiry;
  onChange: (inquiry: EnrollmentInquiry) => void;
  /** Takes the card out of the list once deleted. */
  onDeleted: (id: number, notice: string) => void;
};

// One enrollment inquiry. Mobile first: a card, details stacked; the
// action below, full width on phones.
export function EnrollmentCard({ inquiry, onChange, onDeleted }: EnrollmentCardProps) {
  const handled = inquiry.status === "handled";
  return (
    <article className="flex flex-col gap-4 rounded-2xl bg-background p-5 md:p-6">
      <header className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-0.5">
          <h2 className="text-xl text-primary">{inquiry.parent_name}</h2>
          <p className="text-sm text-muted-foreground">Received {formatDateTime(inquiry.created_at)}</p>
        </div>
        {/* Read aloud when it changes, so she hears the button worked. */}
        <span aria-live="polite" className="shrink-0">
          <StatusBadge label={handled ? "Handled" : "New"} tone={handled ? "closed" : "waiting"} />
        </span>
      </header>

      <dl className="grid gap-3 md:grid-cols-2">
        <Detail label="Child">
          <span className="font-semibold">
            {inquiry.child_first_name} · {childAgeLabel(inquiry.child_age_months)}
          </span>
        </Detail>
        <Detail label="Program">
          <span className="font-semibold">{programName(inquiry.program)}</span>
        </Detail>
        <Detail label="Would like to start">
          <span className="font-semibold">{formatDate(inquiry.desired_start_date)}</span>
        </Detail>
        <Detail label="Contact" wide>
          <ContactLinks phone={inquiry.phone} email={inquiry.email} />
        </Detail>
        {inquiry.message && (
          <Detail label="Message" wide>
            <MessageText>{inquiry.message}</MessageText>
          </Detail>
        )}
      </dl>

      <HandledToggle
        status={inquiry.status}
        save={async (status) => onChange(await api.admin.setEnrollmentStatus(inquiry.id, status))}
      />
      <DeleteRequest
        noun="inquiry"
        del={() => api.admin.deleteEnrollment(inquiry.id)}
        onDeleted={(notice) => onDeleted(inquiry.id, notice)}
      />
    </article>
  );
}
