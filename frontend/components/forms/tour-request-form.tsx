"use client";

import { CalendarHeart } from "lucide-react";
import { useState, useSyncExternalStore, type FormEvent } from "react";

import { ctaClassName } from "@/components/book-tour-button";
import {
  FormAlert,
  FormSuccess,
  Honeypot,
  HONEYPOT_NAME,
  SubmitButton,
  TextareaField,
  TextField,
} from "@/components/forms/form-parts";
import { Field, FieldError, FieldLabel, FieldLegend, FieldSet } from "@/components/ui/field";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { api, type PreferredTime } from "@/lib/api";
import { ohioDate } from "@/lib/dates";
import { siteConfig } from "@/lib/site-config";
import { useFormSubmit } from "@/lib/use-form-submit";

const timeOptions: { value: PreferredTime; label: string; hint: string }[] = [
  { value: "morning", label: "Morning", hint: "7:00 AM to noon" },
  { value: "afternoon", label: "Afternoon", hint: "Noon to 6:00 PM" },
  { value: "no_preference", label: "No preference", hint: "Any time that day" },
];

/** Today's date does not need live updates while the form is open. */
const noSubscribe = () => () => {};

// Tour request form. The tour is never booked automatically: the parent
// suggests a day, and the center calls or e-mails back to confirm a time.
export function TourRequestForm() {
  const { status, message, fieldErrors, submit, formRef, alertRef } = useFormSubmit(api.submitTour);
  const [preferredTime, setPreferredTime] = useState<PreferredTime>("no_preference");
  // Today's date is only known in the browser. On the server the limits are
  // left out, so the page itself stays static (see the Next.js docs on Date
  // in Client Components). The API checks the date again anyway.
  const minDate = useSyncExternalStore(noSubscribe, () => ohioDate(), () => undefined);
  const maxDate = useSyncExternalStore(noSubscribe, () => ohioDate(12), () => undefined);

  if (status === "success") {
    return (
      <FormSuccess title="Thank you! Your request is on its way.">
        <p>
          We will call or e-mail you shortly to confirm a day and time that works for you. A
          confirmation has been sent to your e-mail address.
        </p>
        <p className="text-muted-foreground">
          Your visit is confirmed only once we have contacted you.
        </p>
      </FormSuccess>
    );
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const text = (name: string) => String(data.get(name) ?? "").trim();
    void submit({
      parent_name: text("parent_name"),
      email: text("email"),
      phone: text("phone"),
      preferred_date: text("preferred_date"),
      preferred_time: preferredTime,
      message: text("message") || undefined,
      website: text(HONEYPOT_NAME),
    });
  }

  const sending = status === "submitting";

  return (
    <form ref={formRef} onSubmit={handleSubmit} className="relative flex flex-col gap-6">
      {status === "error" && message && <FormAlert ref={alertRef} message={message} />}

      <Honeypot />

      <TextField
        name="parent_name"
        label="Your name"
        autoComplete="name"
        maxLength={100}
        error={fieldErrors.parent_name}
      />

      {/* Two columns from tablet width; one column on phones. */}
      <div className="grid gap-6 md:grid-cols-2">
        <TextField
          name="email"
          label="E-mail"
          type="email"
          autoComplete="email"
          inputMode="email"
          maxLength={254}
          error={fieldErrors.email}
        />
        <TextField
          name="phone"
          label="Phone"
          type="tel"
          autoComplete="tel"
          inputMode="tel"
          maxLength={30}
          error={fieldErrors.phone}
        />
      </div>

      <TextField
        name="preferred_date"
        label="Preferred day for your visit"
        type="date"
        min={minDate}
        max={maxDate}
        description={`We are open ${siteConfig.hours.days}, ${siteConfig.hours.time}.`}
        error={fieldErrors.preferred_date}
        className="md:max-w-xs"
      />

      <FieldSet data-invalid={fieldErrors.preferred_time ? true : undefined}>
        <FieldLegend className="text-base font-medium">Preferred time</FieldLegend>
        <RadioGroup
          name="preferred_time"
          value={preferredTime}
          onValueChange={(value) => setPreferredTime(value as PreferredTime)}
          className="grid gap-3 md:grid-cols-3"
        >
          {timeOptions.map((option) => (
            // The whole card is the label: a large target on phones.
            <FieldLabel key={option.value} htmlFor={`time-${option.value}`} className="w-full">
              <Field orientation="horizontal" className="min-h-14 items-center">
                <RadioGroupItem id={`time-${option.value}`} value={option.value} />
                <span className="flex flex-col gap-0.5">
                  <span className="text-base font-medium">{option.label}</span>
                  <span className="text-sm font-normal text-muted-foreground">{option.hint}</span>
                </span>
              </Field>
            </FieldLabel>
          ))}
        </RadioGroup>
        {fieldErrors.preferred_time && <FieldError>{fieldErrors.preferred_time}</FieldError>}
      </FieldSet>

      <TextareaField
        name="message"
        label="Anything you would like us to know?"
        optional
        maxLength={1000}
        description="For example, the program you are interested in, or your questions."
        error={fieldErrors.message}
      />

      <div className="flex flex-col gap-3">
        <SubmitButton sending={sending} className={ctaClassName}>
          <CalendarHeart data-icon="inline-start" aria-hidden />
          Request my visit
        </SubmitButton>
        <p className="text-sm text-muted-foreground">
          We only use your details to arrange your visit. See our{" "}
          <a href={siteConfig.privacyPolicy.href} className="text-primary underline underline-offset-4">
            privacy policy
          </a>
          .
        </p>
      </div>
    </form>
  );
}
