"use client";

import { Send } from "lucide-react";
import { useState, useSyncExternalStore, type FormEvent } from "react";

import {
  ChoiceField,
  FormAlert,
  FormSuccess,
  Honeypot,
  HONEYPOT_NAME,
  SelectField,
  SubmitButton,
  TextareaField,
  TextField,
} from "@/components/forms/form-parts";
import { api, type ProgramId } from "@/lib/api";
import { ohioDate } from "@/lib/dates";
import { siteConfig } from "@/lib/site-config";
import { useFormSubmit } from "@/lib/use-form-submit";

/**
 * Ages offered to the parent, in months (what the API stores): every month
 * up to 23 months (it matters for babies), then every year up to 12.
 */
const ageOptions: { value: string; label: string }[] = [
  { value: "0", label: "Under 1 month" },
  ...Array.from({ length: 23 }, (_, i) => ({
    value: String(i + 1),
    label: `${i + 1} ${i === 0 ? "month" : "months"}`,
  })),
  ...Array.from({ length: 11 }, (_, i) => ({ value: String((i + 2) * 12), label: `${i + 2} years` })),
];

const programOptions = siteConfig.programs.map((program) => ({
  value: program.id as ProgramId,
  label: program.name,
  hint: "ages" in program ? program.ages : undefined,
}));

const noSubscribe = () => () => {};

// Enrollment inquiry: a simple request, no documents, no payment. Only
// the minimum about the child (first name, age): these are a minor's data.
export function EnrollmentForm() {
  const { status, message, fieldErrors, submit, clearFieldError, handleFieldChange, formRef, alertRef } =
    useFormSubmit(api.submitEnrollment);
  const [program, setProgram] = useState<ProgramId | null>(null);
  // Today is only known in the browser (the page itself stays static).
  const minDate = useSyncExternalStore(noSubscribe, () => ohioDate(), () => undefined);
  const maxDate = useSyncExternalStore(noSubscribe, () => ohioDate(24), () => undefined);

  if (status === "success") {
    return (
      <FormSuccess title="Thank you! We received your inquiry.">
        <p>
          We will call or e-mail you shortly to talk about the next steps. A confirmation has been
          sent to your e-mail address.
        </p>
      </FormSuccess>
    );
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const text = (name: string) => String(data.get(name) ?? "").trim();
    const age = text("child_age_months");
    void submit({
      parent_name: text("parent_name"),
      email: text("email"),
      phone: text("phone"),
      child_first_name: text("child_first_name"),
      child_age_months: age === "" ? null : Number(age),
      program: (program ?? "") as ProgramId,
      desired_start_date: text("desired_start_date"),
      message: text("message") || undefined,
      website: text(HONEYPOT_NAME),
    });
  }

  return (
    <form ref={formRef} onSubmit={handleSubmit} onChange={handleFieldChange} className="relative flex flex-col gap-8">
      {status === "error" && message && <FormAlert ref={alertRef} message={message} />}

      <Honeypot />

      <fieldset className="flex flex-col gap-6">
        <legend className="mb-4 font-heading text-xl text-primary">About you</legend>
        <TextField
          name="parent_name"
          label="Your name"
          autoComplete="name"
          maxLength={100}
          error={fieldErrors.parent_name}
        />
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
      </fieldset>

      <fieldset className="flex flex-col gap-6">
        <legend className="mb-1 font-heading text-xl text-primary">About your child</legend>
        <p className="-mt-2 text-sm text-muted-foreground">
          We only ask for your child&apos;s first name and age.
        </p>
        <div className="grid gap-6 md:grid-cols-2">
          <TextField
            name="child_first_name"
            label="Child's first name"
            autoComplete="off"
            maxLength={50}
            error={fieldErrors.child_first_name}
          />
          <SelectField
            name="child_age_months"
            label="Child's age"
            placeholder="Select an age"
            options={ageOptions}
            error={fieldErrors.child_age_months}
          />
        </div>
        <ChoiceField
          name="program"
          legend="Program"
          options={programOptions}
          value={program}
          onValueChange={(value) => {
            setProgram(value);
            clearFieldError("program");
          }}
          error={fieldErrors.program}
          className="md:grid-cols-2 xl:grid-cols-3"
        />
        <TextField
          name="desired_start_date"
          label="Desired start date"
          type="date"
          min={minDate}
          max={maxDate}
          error={fieldErrors.desired_start_date}
          className="md:max-w-xs"
        />
      </fieldset>

      <TextareaField
        name="message"
        label="Anything you would like us to know?"
        optional
        maxLength={1000}
        description="For example, the days or hours you need, or your questions."
        error={fieldErrors.message}
      />

      <div className="flex flex-col gap-3">
        <SubmitButton sending={status === "submitting"}>
          <Send data-icon="inline-start" aria-hidden />
          Send my inquiry
        </SubmitButton>
        <p className="text-sm text-muted-foreground">
          We only use your details to answer your inquiry. See our{" "}
          <a href={siteConfig.privacyPolicy.href} className="text-primary underline underline-offset-4">
            privacy policy
          </a>
          .
        </p>
      </div>
    </form>
  );
}
