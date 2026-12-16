"use client";

import { DeleteRequest } from "@/components/admin/delete-request";
import { HandledToggle } from "@/components/admin/handled-toggle";
import { ContactLinks, Detail, MessageText, StatusBadge } from "@/components/admin/request-parts";
import { api, type ContactMessage } from "@/lib/api";
import { formatDateTime } from "@/lib/dates";

type ContactCardProps = {
  contact: ContactMessage;
  onChange: (contact: ContactMessage) => void;
  /** Takes the card out of the list once deleted. */
  onDeleted: (id: number, notice: string) => void;
};

// One message from the contact form: the message first, then how to
// answer (the phone number is optional on the form).
export function ContactCard({ contact, onChange, onDeleted }: ContactCardProps) {
  const handled = contact.status === "handled";
  return (
    <article className="flex flex-col gap-4 rounded-2xl bg-background p-5 md:p-6">
      <header className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-0.5">
          <h2 className="text-xl text-primary">{contact.name}</h2>
          <p className="text-sm text-muted-foreground">Received {formatDateTime(contact.created_at)}</p>
        </div>
        <span aria-live="polite" className="shrink-0">
          <StatusBadge label={handled ? "Handled" : "New"} tone={handled ? "closed" : "waiting"} />
        </span>
      </header>

      <dl className="grid gap-3">
        <Detail label="Message">
          <MessageText>{contact.message}</MessageText>
        </Detail>
        <Detail label="Reply to">
          <ContactLinks phone={contact.phone} email={contact.email} />
        </Detail>
      </dl>

      <HandledToggle
        status={contact.status}
        save={async (status) => onChange(await api.admin.setContactStatus(contact.id, status))}
      />
      <DeleteRequest
        noun="message"
        del={() => api.admin.deleteContact(contact.id)}
        onDeleted={(notice) => onDeleted(contact.id, notice)}
      />
    </article>
  );
}
