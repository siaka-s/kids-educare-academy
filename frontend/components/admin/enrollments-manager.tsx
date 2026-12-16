"use client";

import { AdminList, type Page } from "@/components/admin/admin-list";
import { EnrollmentCard } from "@/components/admin/enrollment-card";
import { api, type EnrollmentInquiry, type RequestStatus } from "@/lib/api";

type Filter = RequestStatus | "all";

const filters = [
  { value: "new", label: "New" },
  { value: "handled", label: "Handled" },
  { value: "all", label: "All" },
] as const satisfies readonly { value: Filter; label: string }[];

const emptyMessages: Record<Filter, string> = {
  new: "No new inquiry.",
  handled: "No handled inquiry.",
  all: "No enrollment inquiry yet.",
};

async function fetchPage(filter: Filter, limit: number, offset: number): Promise<Page<EnrollmentInquiry>> {
  const page = await api.admin.enrollments({ status: filter === "all" ? undefined : filter, limit, offset });
  return { items: page.enrollments, total: page.total };
}

// Enrollment inquiries, newest first, filtered by status.
export function EnrollmentsManager() {
  return (
    <AdminList<EnrollmentInquiry, Filter>
      title="Enrollment inquiries"
      intro="Parents who would like a place for their child. Contact them, then mark the inquiry as handled."
      filters={filters}
      emptyMessages={emptyMessages}
      nouns={["inquiry", "inquiries"]}
      fetchPage={fetchPage}
      renderItem={(inquiry, { replace, remove }) => (
        <EnrollmentCard inquiry={inquiry} onChange={replace} onDeleted={remove} />
      )}
    />
  );
}
