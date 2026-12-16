import type { Metadata } from "next";

import { AdminGate } from "@/components/admin/admin-shell";
import { EnrollmentsManager } from "@/components/admin/enrollments-manager";

export const metadata: Metadata = { title: "Enrollment inquiries" };

export default function AdminEnrollmentsPage() {
  return (
    <AdminGate>
      <EnrollmentsManager />
    </AdminGate>
  );
}
