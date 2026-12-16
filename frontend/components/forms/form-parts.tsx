"use client";

import { ChevronDown, CircleAlert, CircleCheck, LoaderCircle } from "lucide-react";
import { motion } from "motion/react";
import { useEffect, useRef, type ComponentProps, type ReactNode, type Ref } from "react";
import { cn } from "cn";

import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel, FieldLegend, FieldSet } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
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
 * A labelled drop-down list. Native <select>: on phones it opens the
 * system picker, the easiest to use with a thumb.
 */
export function SelectField({
  name,
  label,
  description,
  error,
  optional,
  placeholder,
  options,
  className,
  ...selectProps
}: FieldBaseProps &
  Omit<ComponentProps<"select">, "name" | "id" | "children"> & {
    /** First, empty choice ("Select…"). Without it, pass a defaultValue. */
    placeholder?: string;
    options: { value: string; label: string }[];
  }) {
  const ids = useFieldIds(name);
  return (
    <FieldFrame ids={ids} name={name} label={label} optional={optional} description={description} error={error}>
      <div className="relative">
        <select
          id={ids.id}
          name={name}
          required={!optional}
          defaultValue={placeholder === undefined ? undefined : ""}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy(ids, description, error)}
          className={cn(
            "h-11 w-full appearance-none rounded-lg border border-input bg-background pr-10 pl-3 text-base outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20",
            className,
          )}
          {...selectProps}
        >
          {placeholder !== undefined && (
            <option value="" disabled>
              {placeholder}
            </option>
          )}
          {options.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
        <ChevronDown
          className="pointer-events-none absolute top-1/2 right-3 size-5 -translate-y-1/2 text-muted-foreground"
          aria-hidden
        />
      </div>
    </FieldFrame>
  );
}

/**
 * A choice among a few options, shown as large cards (radio buttons):
 * every option visible at once, the whole card is the touch target.
 */
export function ChoiceField<T extends string>({
  name,
  legend,
  options,
  value,
  onValueChange,
  error,
  className,
}: {
  name: string;
  legend: string;
  options: { value: T; label: string; hint?: string }[];
  /** null: nothing chosen yet. */
  value: T | null;
  onValueChange: (value: T) => void;
  error?: string;
  /** Grid of the cards (columns per screen width). */
  className?: string;
}) {
  const errorId = `field-${name}-error`;
  return (
    <FieldSet data-invalid={error ? true : undefined}>
      <FieldLegend className="text-base font-medium">{legend}</FieldLegend>
      <RadioGroup
        name={name}
        required
        value={value}
        onValueChange={(next) => onValueChange(next as T)}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? errorId : undefined}
        className={cn("grid gap-3", className)}
      >
        {options.map((option) => (
          <FieldLabel key={option.value} htmlFor={`${name}-${option.value}`} className="w-full">
            <Field orientation="horizontal" className="min-h-14 items-center">
              <RadioGroupItem id={`${name}-${option.value}`} value={option.value} />
              <span className="flex flex-col gap-0.5">
                <span className="text-base font-medium">{option.label}</span>
                {option.hint && <span className="text-sm font-normal text-muted-foreground">{option.hint}</span>}
              </span>
            </Field>
          </FieldLabel>
        ))}
      </RadioGroup>
      {error && <FieldError id={errorId}>{error}</FieldError>}
    </FieldSet>
  );
}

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

/**
 * Shown in place of the form once it is sent. Takes the focus.
 * `confirmationSent`: adds a reminder to check the spam folder, for forms that
 * send the parent a confirmation e-mail.
 */
export function FormSuccess({
  title,
  confirmationSent = false,
  children,
}: {
  title: string;
  confirmationSent?: boolean;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    ref.current?.focus();
  }, []);
  return (
    <motion.div
      ref={ref}
      role="status"
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.3, ease: "easeOut" }}
      tabIndex={-1}
      className="flex flex-col items-start gap-3 rounded-2xl bg-sky-soft p-6 outline-none focus-visible:ring-3 focus-visible:ring-ring/50 md:p-8"
    >
      <CircleCheck className="size-10 text-primary" aria-hidden />
      <h2 className="text-2xl text-primary">{title}</h2>
      <div className="flex flex-col gap-2 text-base">
        {children}
        {confirmationSent && (
          <p className="text-muted-foreground">
            If you don&apos;t see our confirmation e-mail within a few minutes, please check your
            spam folder.
          </p>
        )}
      </div>
    </motion.div>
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
