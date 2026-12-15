import type { Metadata } from "next";

import { AdminGate } from "@/components/admin/admin-shell";
import { ToursManager } from "@/components/admin/tours-manager";

export const metadata: Metadata = { title: "Tour requests" };

export default function AdminToursPage() {
  return (
    <AdminGate>
      <ToursManager />
    </AdminGate>
  );
}
