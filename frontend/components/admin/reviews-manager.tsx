"use client";

import { AdminList, type Page } from "@/components/admin/admin-list";
import { ReviewCard } from "@/components/admin/review-card";
import { api, type AdminReview, type ReviewStatus } from "@/lib/api";

type Filter = ReviewStatus | "all";

const filters = [
  { value: "pending", label: "Pending" },
  { value: "approved", label: "Published" },
  { value: "rejected", label: "Rejected" },
  { value: "all", label: "All" },
] as const satisfies readonly { value: Filter; label: string }[];

const emptyMessages: Record<Filter, string> = {
  pending: "No review waiting for approval.",
  approved: "No published review.",
  rejected: "No rejected review.",
  all: "No review yet.",
};

async function fetchPage(filter: Filter, limit: number, offset: number): Promise<Page<AdminReview>> {
  const page = await api.admin.reviews({ status: filter === "all" ? undefined : filter, limit, offset });
  return { items: page.reviews, total: page.total };
}

// Reviews to moderate, newest first, filtered by status.
export function ReviewsManager() {
  return (
    <AdminList<AdminReview, Filter>
      title="Reviews"
      intro="A review shows on the site only once you approve it. You can remove it later."
      filters={filters}
      emptyMessages={emptyMessages}
      nouns={["review", "reviews"]}
      fetchPage={fetchPage}
      renderItem={(review, { replace }) => <ReviewCard review={review} onChange={replace} />}
    />
  );
}
