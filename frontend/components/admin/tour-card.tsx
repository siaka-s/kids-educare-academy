"use client";

import { DeleteRequest } from "@/components/admin/delete-request";
import { CalendarCheck, CalendarX, Check } from "lucide-react";
import { useState, type FormEvent } from "react";

import { useSessionExpiredRedirect } from "@/components/admin/admin-shell";
import { ContactLinks, Detail, MessageText, StatusBadge } from "@/components/admin/request-parts";
import { FormAlert, SubmitButton, TextField } from "@/components/forms/form-parts";
import { Button } from "@/components/ui/button";
import { ApiError, api, type PreferredTime, type TourRequest, type TourStatus } from "@/lib/api";
import { formatDateTime, formatDay, toOhioInputs } from "@/lib/dates";
import { siteConfig } from "@/lib/site-config";

const timeLabels: Record<PreferredTime, string> = {
  morning: "Morning",
  afternoon: "Afternoon",
  no_preference: "No preference",
};

// Suggested time when confirming, from the parent's preference.
const suggestedTime: Record<PreferredTime, string> = {
  morning: "09:00",
  afternoon: "14:00",
  no_preference: "10:00",
};

const statusStyles: Record<TourStatus, { label: string; tone: "waiting" | "done" | "closed" }> = {
  pending: { label: "Pending", tone: "waiting" },
  confirmed: { label: "Confirmed", tone: "done" },
  declined: { label: "Declined", tone: "closed" },
};

type Mode = "view" | "confirm" | "decline";

type TourCardProps = {
  tour: TourRequest;
  /** Today in Ohio ("YYYY-MM-DD"), for the date picker. */
  today?: string;
  onChange: (tour: TourRequest) => void;
  /** Takes the card out of the list once deleted. */
  onDeleted: (id: number, notice: string) => void;
};

// One tour request. Mobile first: a card, details stacked; actions below.
export function TourCard({ tour, today, onChange, onDeleted }: TourCardProps) {
  const [mode, setMode] = useState<Mode>("view");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  // The decision just saved, to say what happens next.
  const [justDecided, setJustDecided] = useState<TourStatus | null>(null);
  const sessionExpired = useSessionExpiredRedirect();
  const status = statusStyles[tour.status];

  async function decide(decision: Parameters<typeof api.admin.decideTour>[1]) {
    setSaving(true);
    setError(null);
    try {
      const updated = await api.admin.decideTour(tour.id, decision);
      onChange(updated);
      setMode("view");
      setJustDecided(updated.status);
    } catch (err) {
      if (sessionExpired(err)) return;
      setError(err instanceof ApiError ? err : new ApiError(0, "Something went wrong. Please try again."));
    } finally {
      setSaving(false);
    }
  }

  function handleConfirm(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    void decide({
      status: "confirmed",
      confirmed_at: `${String(data.get("visit_date"))}T${String(data.get("visit_time"))}`,
    });
  }

  function openMode(next: Mode) {
    setError(null);
    setJustDecided(null);
    setMode(next);
  }

  // Default values of the confirm form: the current confirmed time, or the
  // parent's suggested day (if not past) and a time from their preference.
  const current = tour.confirmed_at ? toOhioInputs(tour.confirmed_at) : null;
  const defaultDate =
    current?.date ?? (today && tour.preferred_date < today ? today : tour.preferred_date);
  const defaultTime = current?.time ?? suggestedTime[tour.preferred_time];

  return (
    <article className="flex flex-col gap-4 rounded-2xl bg-background p-5 md:p-6">
      <header className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-0.5">
          <h2 className="text-xl text-primary">{tour.parent_name}</h2>
          <p className="text-sm text-muted-foreground">Received {formatDateTime(tour.created_at)}</p>
        </div>
        <StatusBadge label={status.label} tone={status.tone} />
      </header>

      <dl className="grid gap-3 md:grid-cols-2">
        <Detail label="Suggested day">
          <span className="font-semibold">
            {formatDay(tour.preferred_date)} · {timeLabels[tour.preferred_time]}
          </span>
        </Detail>
        {tour.status === "confirmed" && tour.confirmed_at && (
          <Detail label="Confirmed visit">
            <span className="font-semibold text-primary">{formatDateTime(tour.confirmed_at)}</span>
          </Detail>
        )}
        <Detail label="Contact" wide>
          <ContactLinks phone={tour.phone} email={tour.email} />
        </Detail>
        {tour.message && (
          <Detail label="Message" wide>
            <MessageText>{tour.message}</MessageText>
          </Detail>
        )}
      </dl>

      {justDecided && (
        <p role="status" className="flex gap-2 rounded-lg bg-sky-soft p-3">
          <Check className="mt-0.5 size-5 shrink-0 text-primary" aria-hidden />
          <span>
            {justDecided === "confirmed"
              ? `Saved. A confirmation e-mail with the date and time is being sent to ${tour.email}.`
              : `Saved. Remember to call or e-mail ${tour.parent_name}: the parent is not notified automatically.`}
          </span>
        </p>
      )}

      {error && mode === "view" && <FormAlert message={error.message} withPhones={false} />}

      {mode === "confirm" && (
        <form onSubmit={handleConfirm} className="flex flex-col gap-4 rounded-xl border border-border p-4">
          <h3 className="text-lg text-primary">
            {tour.status === "confirmed" ? "Change the visit time" : "Confirm the visit"}
          </h3>
          <p className="text-muted-foreground">The parent will receive an e-mail with this date and time.</p>
          {error && !error.fields.confirmed_at && <FormAlert message={error.message} withPhones={false} />}
          <div className="grid gap-4 md:grid-cols-2">
            <TextField
              name="visit_date"
              label="Date"
              type="date"
              defaultValue={defaultDate}
              min={today}
              error={error?.fields.confirmed_at}
            />
            <TextField
              name="visit_time"
              label="Time"
              type="time"
              defaultValue={defaultTime}
              min={siteConfig.hours.opens}
              max={siteConfig.hours.closes}
              step={900}
              description="Ohio time"
            />
          </div>
          <div className="flex flex-col gap-2 md:flex-row">
            <SubmitButton sending={saving} sendingLabel="Saving…">
              <CalendarCheck data-icon="inline-start" aria-hidden />
              Confirm visit
            </SubmitButton>
            <Button type="button" variant="outline" size="lg" className="h-12 text-base" onClick={() => openMode("view")}>
              Cancel
            </Button>
          </div>
        </form>
      )}

      {mode === "decline" && (
        <div role="group" aria-label="Decline" className="flex flex-col gap-3 rounded-xl border border-destructive/40 p-4">
          <p className="font-semibold">
            {tour.status === "confirmed" ? "Cancel this visit?" : "Decline this request?"}
          </p>
          {error && <FormAlert message={error.message} withPhones={false} />}
          <div className="flex flex-col gap-2 md:flex-row">
            <Button
              variant="destructive"
              size="lg"
              className="h-12 text-base"
              disabled={saving}
              onClick={() => void decide({ status: "declined" })}
            >
              <CalendarX data-icon="inline-start" aria-hidden />
              {saving ? "Saving…" : tour.status === "confirmed" ? "Yes, cancel the visit" : "Yes, decline"}
            </Button>
            <Button variant="outline" size="lg" className="h-12 text-base" onClick={() => openMode("view")}>
              Keep it
            </Button>
          </div>
        </div>
      )}

      {mode === "view" && (
        <div className="flex flex-col gap-2 md:flex-row">
          <Button size="lg" className="h-12 text-base" onClick={() => openMode("confirm")}>
            <CalendarCheck data-icon="inline-start" aria-hidden />
            {tour.status === "confirmed" ? "Change time" : "Confirm"}
          </Button>
          {tour.status !== "declined" && (
            <Button variant="outline" size="lg" className="h-12 text-base" onClick={() => openMode("decline")}>
              <CalendarX data-icon="inline-start" aria-hidden />
              {tour.status === "confirmed" ? "Cancel visit" : "Decline"}
            </Button>
          )}
        </div>
      )}
      {mode === "view" && (
        <DeleteRequest
          noun="tour request"
          del={() => api.admin.deleteTour(tour.id)}
          onDeleted={(notice) => onDeleted(tour.id, notice)}
        />
      )}
    </article>
  );
}
