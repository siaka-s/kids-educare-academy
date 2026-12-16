"use client";

import { useEffect, useRef, useState } from "react";

import { trackFormSent, type TrackedForm } from "@/lib/analytics";
import { ApiError } from "@/lib/api";

export type FormStatus = "idle" | "submitting" | "success" | "error";

/** Same banner text as the API's answer to invalid fields. */
const INVALID_MESSAGE = "Some fields are invalid.";

type Field = HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement;

/** The first problem of each named field, as the API would word it. */
function checkFields(form: HTMLFormElement): Record<string, string> {
  const errors: Record<string, string> = {};
  for (const element of Array.from(form.elements)) {
    const field = element as Field;
    if (!field.name || !field.willValidate || field.validity.valid || field.name in errors) continue;
    errors[field.name] = fieldMessage(field);
  }
  return errors;
}

function fieldMessage(field: Field): string {
  const { validity, type } = field;
  if (validity.valueMissing) {
    if (field.dataset.missingMessage) return field.dataset.missingMessage;
    if (type === "radio" || field instanceof HTMLSelectElement) return "Please choose an option.";
    if (type === "email") return "Please enter your email address.";
    if (type === "tel") return "Please enter your phone number.";
    if (type === "date") return "Please choose a date.";
    return "Please fill in this field.";
  }
  if (validity.typeMismatch && type === "email") return "Please enter a valid email address.";
  if (type === "date") {
    if (validity.rangeUnderflow) return "Please choose a date from today onward.";
    if (validity.rangeOverflow) return "Please choose an earlier date.";
    return "Please choose a valid date.";
  }
  if (validity.tooLong) return "Please keep this shorter.";
  return "Please check this field.";
}

/**
 * The three states every public form handles: sending (button disabled),
 * success, error. Shared by the tour, enrollment, contact and review forms.
 *
 * After an error, focus moves to the first field the API rejected (or to
 * the error message), so keyboard and screen reader users land on it.
 *
 * Before sending, the constraints written on the fields (required, email,
 * min date...) are checked here, with our own English messages: the forms
 * use noValidate, so the browser shows no bubble in its own language, and an
 * incomplete form sends no request (every request counts toward the
 * anti-spam limit per IP). The API still checks everything.
 */
export function useFormSubmit<T>(send: (input: T) => Promise<unknown>, form?: TrackedForm) {
  const [status, setStatus] = useState<FormStatus>("idle");
  const [message, setMessage] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  // Bumped after each failed send: moves the focus to the first error.
  const [focusRequest, setFocusRequest] = useState(0);
  const formRef = useRef<HTMLFormElement>(null);
  const alertRef = useRef<HTMLDivElement>(null);

  async function submit(input: T) {
    if (status === "submitting") return; // no double send
    const invalid = formRef.current ? checkFields(formRef.current) : {};
    if (Object.keys(invalid).length > 0) {
      setFieldErrors(invalid);
      setMessage(INVALID_MESSAGE);
      setStatus("error");
      setFocusRequest((n) => n + 1);
      return;
    }
    setStatus("submitting");
    setMessage(null);
    setFieldErrors({});
    try {
      await send(input);
      setStatus("success");
      // Public forms only, after a successful send (and only if accepted).
      if (form) trackFormSent(form);
    } catch (err) {
      const apiError =
        err instanceof ApiError
          ? err
          : new ApiError(0, "Something went wrong. Please try again or call us.");
      setFieldErrors(apiError.fields);
      setMessage(apiError.message);
      setStatus("error");
      setFocusRequest((n) => n + 1);
    }
  }

  /**
   * Called when the visitor edits a field: its error goes away at once.
   * Once every rejected field is edited, the banner above goes too.
   */
  function clearFieldError(name: string) {
    if (!(name in fieldErrors)) return;
    const rest = { ...fieldErrors };
    delete rest[name];
    setFieldErrors(rest);
    if (Object.keys(rest).length === 0) {
      setMessage(null);
      setStatus("idle");
    }
  }

  /** For the <form onChange>: every field edit bubbles up to it. */
  function handleFieldChange(event: { target: EventTarget }) {
    const name = (event.target as HTMLInputElement).name;
    if (name) clearFieldError(name);
  }

  // Focus only right after a failed send, not after each field edit.
  useEffect(() => {
    if (focusRequest === 0) return;
    const firstInvalid = formRef.current?.querySelector<HTMLElement>('[aria-invalid="true"]');
    (firstInvalid ?? alertRef.current)?.focus();
  }, [focusRequest]);

  return { status, message, fieldErrors, submit, clearFieldError, handleFieldChange, formRef, alertRef };
}
