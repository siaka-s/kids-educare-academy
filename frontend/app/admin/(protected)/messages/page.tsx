import type { Metadata } from "next";

import { AdminGate } from "@/components/admin/admin-shell";
import { ContactsManager } from "@/components/admin/contacts-manager";

export const metadata: Metadata = { title: "Messages" };

export default function AdminMessagesPage() {
  return (
    <AdminGate>
      <ContactsManager />
    </AdminGate>
  );
}
