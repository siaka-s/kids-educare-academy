"use client";

import { useSyncExternalStore } from "react";

import { AdminList, type Page } from "@/components/admin/admin-list";
import { TourCard } from "@/components/admin/tour-card";
import { TourReport } from "@/components/admin/tour-report";
import { api, type TourRequest, type TourStatus } from "@/lib/api";
import { ohioDate } from "@/lib/dates";

type Filter = TourStatus | "all";

const filters = [
  { value: "pending", label: "Pending" },
  { value: "confirmed", label: "Confirmed" },
  { value: "declined", label: "Declined" },
  { value: "all", label: "All" },
] as const satisfies readonly { value: Filter; label: string }[];

const emptyMessages: Record<Filter, string> = {
  pending: "No request waiting for an answer.",
  confirmed: "No confirmed visit.",
  declined: "No declined request.",
  all: "No tour request yet.",
};

async function fetchPage(filter: Filter, limit: number, offset: number): Promise<Page<TourRequest>> {
  const page = await api.admin.tours({ status: filter === "all" ? undefined : filter, limit, offset });
  return { items: page.tours, total: page.total };
}

const noSubscribe = () => () => {};

// Tour requests, newest first, filtered by status.
export function ToursManager() {
  const today = useSyncExternalStore(noSubscribe, () => ohioDate(), () => undefined);
  return (
    <AdminList<TourRequest, Filter>
      title="Tour requests"
      intro="Parents suggest a day; you confirm a time with them, then record it here."
      toolbar={<TourReport />}
      filters={filters}
      emptyMessages={emptyMessages}
      nouns={["request", "requests"]}
      fetchPage={fetchPage}
      renderItem={(tour, { replace, remove }) => (
        <TourCard tour={tour} today={today} onChange={replace} onDeleted={remove} />
      )}
    />
  );
}
