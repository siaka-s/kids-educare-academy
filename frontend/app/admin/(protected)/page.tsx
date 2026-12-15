import type { Metadata } from "next";

import { AdminGate } from "@/components/admin/admin-shell";
import { AdminWelcome } from "@/components/admin/admin-welcome";

export const metadata: Metadata = { title: "Dashboard" };

// Temporary: the dashboard with pending counts comes in milestone 7.
export default function AdminHomePage() {
  return (
    <AdminGate>
      <AdminWelcome />
    </AdminGate>
  );
}
