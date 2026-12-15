"use client";

import { CircleAlert, CircleCheck, LoaderCircle } from "lucide-react";
import { useEffect, useRef, type ComponentProps, type ReactNode, type Ref } from "react";
import { cn } from "cn";

import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { siteConfig } from "@/lib/site-config";

// Building blocks shared by every public form (tour, enrollment, contact,
// review). Mobile first: 44 px tall fields, 16 px text (no zoom on iPhone).

const fieldClassName = "h-11 bg-background px-3 text-base md:text-base";

type FieldBaseProps = {
  name: string;
  label: string;
  /** Help text under the label. */
  description?: ReactNode;
  /** Message from the API for this field. */
  error?: string;
  /** Shows "(optional)" after the label. */
  optional?: boolean;
};

function useFieldIds(name: string) {
  return { id: `field-${name}`, descriptionId: `field-${name}-description`, errorId: `field-${name}-error` };
}

function describedBy(ids: ReturnType<typeof useFieldIds>, description?: ReactNode, error?: string) {
  return [description ? ids.descriptionId : null, error ? ids.errorId : null].filter(Boolean).join(" ") || undefined;
}

function FieldFrame({
  ids,
  label,
  optional,
  description,
  error,
  children,
}: FieldBaseProps & { ids: ReturnType<typeof useFieldIds>; children: ReactNode }) {
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor={ids.id} className="text-base">
        {label}
        {optional && <span className="font-normal text-muted-foreground">(optional)</span>}
      </FieldLabel>
      {description && <FieldDescription id={ids.descriptionId}>{description}</FieldDescription>}
      {children}
      {error && <FieldError id={ids.errorId}>{error}</FieldError>}
    </Field>
  );
}

/** A labelled input with its help text and its error message. */
export function TextField({
  name,
  label,
  description,
  error,
  optional,
  className,
  ...inputProps
}: FieldBaseProps & Omit<ComponentProps<"input">, "name" | "id">) {
  const ids = useFieldIds(name);
  return (
    <FieldFrame ids={ids} name={name} label={label} optional={optional} description={description} error={error}>
      <Input
        id={ids.id}
        name={name}
        required={!optional}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(ids, description, error)}
        className={cn(fieldClassName, className)}
        {...inputProps}
      />
    </FieldFrame>
  );
}

/** A labelled multi-line text field. */
export function TextareaField({
  name,
  label,
  description,
  error,
  optional,
  className,
  ...textareaProps
}: FieldBaseProps & Omit<ComponentProps<"textarea">, "name" | "id">) {
  const ids = useFieldIds(name);
  return (
    <FieldFrame ids={ids} name={name} label={label} optional={optional} description={description} error={error}>
      <Textarea
        id={ids.id}
        name={name}
        required={!optional}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(ids, description, error)}
        className={cn("min-h-28 bg-background px-3 py-2.5 text-base md:text-base", className)}
        {...textareaProps}
      />
    </FieldFrame>
  );
}

/** Name of the trap field in the page (sent to the API as "website"). */
export const HONEYPOT_NAME = "kea_trap";

/**
 * Trap for spam robots: hidden from people (and screen readers), but robots
 * filling every field fill it too. The API then drops the request silently.
 *
 * Its name and label must not look like anything a browser or password
 * manager autofills (a field named "website" was filled by Chrome's
 * autofill, and the parent's real request was dropped as spam).
 */
export function Honeypot() {
  return (
    <div aria-hidden className="absolute -left-[10000px] h-px w-px overflow-hidden">
      <label htmlFor="field-kea-trap">Leave this field empty</label>
      <input
        id="field-kea-trap"
        name={HONEYPOT_NAME}
        type="text"
        tabIndex={-1}
        autoComplete="off"
        data-1p-ignore
        data-lpignore="true"
        data-bwignore
        data-form-type="other"
      />
    </div>
  );
}

/** Error message above the form, with the phone numbers as a way out. */
export function FormAlert({
  message,
  ref,
  withPhones = true,
}: {
  message: string;
  ref?: Ref<HTMLDivElement>;
  /** Public forms: offer to call instead. Not in the admin area. */
  withPhones?: boolean;
}) {
  return (
    <div
      ref={ref}
      role="alert"
      tabIndex={-1}
      className="flex gap-3 rounded-xl border border-destructive/40 bg-background p-4 text-destructive outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
    >
      <CircleAlert className="mt-0.5 size-5 shrink-0" aria-hidden />
      <div className="flex flex-col gap-1">
        <p className="font-semibold">{message}</p>
        {withPhones && (
          <p className="text-sm text-foreground">
            You can also call us:{" "}
            {siteConfig.phones.map((phone, i) => (
              <span key={phone.tel}>
                {i > 0 && " or "}
                <a href={`tel:${phone.tel}`} className="font-semibold text-primary underline underline-offset-4">
                  {phone.display}
                </a>
              </span>
            ))}
            .
          </p>
        )}
      </div>
    </div>
  );
}

/** Shown in place of the form once it is sent. Takes the focus. */
export function FormSuccess({ title, children }: { title: string; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    ref.current?.focus();
  }, []);
  return (
    <div
      ref={ref}
      role="status"
      tabIndex={-1}
      className="flex flex-col items-start gap-3 rounded-2xl bg-sky-soft p-6 outline-none focus-visible:ring-3 focus-visible:ring-ring/50 md:p-8"
    >
      <CircleCheck className="size-10 text-primary" aria-hidden />
      <h2 className="text-2xl text-primary">{title}</h2>
      <div className="flex flex-col gap-2 text-base">{children}</div>
    </div>
  );
}

/** The submit button: disabled with a spinner while sending. */
export function SubmitButton({
  sending,
  sendingLabel = "Sending…",
  children,
  className,
}: {
  sending: boolean;
  sendingLabel?: string;
  children: ReactNode;
  className?: string;
}) {
  return (
    <Button
      type="submit"
      size="lg"
      disabled={sending}
      aria-disabled={sending}
      className={cn("h-12 w-full px-6 text-base md:w-auto", className)}
    >
      {sending ? (
        <>
          <LoaderCircle className="animate-spin motion-reduce:animate-none" aria-hidden />
          {sendingLabel}
        </>
      ) : (
        children
      )}
    </Button>
  );
}
