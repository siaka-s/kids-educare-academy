"use client";

import { Check, Download } from "lucide-react";
import { useState, useSyncExternalStore, type FormEvent } from "react";

import { useSessionExpiredRedirect } from "@/components/admin/admin-shell";
import { FormAlert, SelectField, SubmitButton } from "@/components/forms/form-parts";
import { ApiError, api } from "@/lib/api";
import { ohioDate } from "@/lib/dates";

/** First year offered: the site went live in 2026. */
const FIRST_YEAR = 2026;

const monthOptions = Array.from({ length: 12 }, (_, i) => ({
  value: String(i + 1).padStart(2, "0"),
  label: new Intl.DateTimeFormat("en-US", { month: "long", timeZone: "UTC" }).format(new Date(Date.UTC(2000, i, 1))),
}));

const noSubscribe = () => () => {};

/** Saves a downloaded file: Excel, Numbers or Google Sheets open it. */
function saveFile(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.append(link);
  link.click();
  link.remove();
  // Give the browser time to start the download before freeing the file.
  setTimeout(() => URL.revokeObjectURL(url), 10_000);
}

// Monthly report of tour requests: pick a month (the current one is
// preselected, in Ohio time), download a CSV. Native selects: the phone's
// own wheel picker, and they work in every browser (unlike type="month").
export function TourReport() {
  const today = useSyncExternalStore(noSubscribe, () => ohioDate(), () => undefined);
  const [downloading, setDownloading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const sessionExpired = useSessionExpiredRedirect();

  if (!today) return null;
  const [year, month] = today.split("-");
  const yearOptions = Array.from({ length: Number(year) - FIRST_YEAR + 1 }, (_, i) => {
    const y = String(Number(year) - i);
    return { value: y, label: y };
  });

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setDownloading(true);
    setError(null);
    setDone(null);
    try {
      const file = await api.admin.exportTours(`${String(data.get("year"))}-${String(data.get("month"))}`);
      saveFile(file.blob, file.filename);
      setDone(file.filename);
    } catch (err) {
      if (sessionExpired(err)) return;
      setError(err instanceof ApiError ? err.message : "Something went wrong. Please try again.");
    } finally {
      setDownloading(false);
    }
  }

  return (
    <section aria-labelledby="tour-report-title" className="flex flex-col gap-3 rounded-2xl bg-background p-5 md:p-6">
      <div className="flex flex-col gap-1">
        <h2 id="tour-report-title" className="text-lg text-primary">
          Monthly report
        </h2>
        <p className="text-muted-foreground">
          Every tour request received in a month, with its status and confirmed date, as a file for Excel or Google
          Sheets.
        </p>
      </div>
      <form onSubmit={handleSubmit} className="flex flex-col gap-3 md:flex-row md:items-end">
        <div className="grid grid-cols-2 gap-3 md:w-96">
          <SelectField name="month" label="Month" options={monthOptions} defaultValue={month} />
          <SelectField name="year" label="Year" options={yearOptions} defaultValue={year} />
        </div>
        <SubmitButton sending={downloading} sendingLabel="Preparing…">
          <Download data-icon="inline-start" aria-hidden />
          Download report (CSV)
        </SubmitButton>
      </form>
      {error && <FormAlert message={error} withPhones={false} />}
      {done && (
        <p role="status" className="flex gap-2 rounded-lg bg-sky-soft p-3">
          <Check className="mt-0.5 size-5 shrink-0 text-primary" aria-hidden />
          <span>
            Report downloaded ({done}). You can open it with Excel or Google Sheets.
          </span>
        </p>
      )}
    </section>
  );
}
