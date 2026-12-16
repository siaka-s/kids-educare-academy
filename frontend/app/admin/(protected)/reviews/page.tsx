import type { Metadata } from "next";

import { AdminGate } from "@/components/admin/admin-shell";
import { ReviewsManager } from "@/components/admin/reviews-manager";

export const metadata: Metadata = { title: "Reviews" };

export default function AdminReviewsPage() {
  return (
    <AdminGate>
      <ReviewsManager />
    </AdminGate>
  );
}
