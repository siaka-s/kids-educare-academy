"use client";

import { AdminList, type Page } from "@/components/admin/admin-list";
import { ContactCard } from "@/components/admin/contact-card";
import { api, type ContactMessage, type RequestStatus } from "@/lib/api";

type Filter = RequestStatus | "all";

const filters = [
  { value: "new", label: "New" },
  { value: "handled", label: "Handled" },
  { value: "all", label: "All" },
] as const satisfies readonly { value: Filter; label: string }[];

const emptyMessages: Record<Filter, string> = {
  new: "No new message.",
  handled: "No handled message.",
  all: "No message yet.",
};

async function fetchPage(filter: Filter, limit: number, offset: number): Promise<Page<ContactMessage>> {
  const page = await api.admin.contacts({ status: filter === "all" ? undefined : filter, limit, offset });
  return { items: page.contacts, total: page.total };
}

// Contact form messages, newest first, filtered by status.
export function ContactsManager() {
  return (
    <AdminList<ContactMessage, Filter>
      title="Messages"
      intro="Questions sent from the Contact page. Reply by phone or e-mail, then mark the message as handled."
      filters={filters}
      emptyMessages={emptyMessages}
      nouns={["message", "messages"]}
      fetchPage={fetchPage}
      renderItem={(contact, { replace, remove }) => (
        <ContactCard contact={contact} onChange={replace} onDeleted={remove} />
      )}
    />
  );
}
