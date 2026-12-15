"use client";

import { useEffect, useRef, useState } from "react";

import { ApiError } from "@/lib/api";

export type FormStatus = "idle" | "submitting" | "success" | "error";

/**
 * The three states every public form handles: sending (button disabled),
 * success, error. Shared by the tour, enrollment, contact and review forms.
 *
 * After an error, focus moves to the first field the API rejected (or to
 * the error message), so keyboard and screen reader users land on it.
 */
export function useFormSubmit<T>(send: (input: T) => Promise<unknown>) {
  const [status, setStatus] = useState<FormStatus>("idle");
  const [message, setMessage] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  // Bumped after each failed send: moves the focus to the first error.
  const [focusRequest, setFocusRequest] = useState(0);
  const formRef = useRef<HTMLFormElement>(null);
  const alertRef = useRef<HTMLDivElement>(null);

  async function submit(input: T) {
    if (status === "submitting") return; // no double send
    setStatus("submitting");
    setMessage(null);
    setFieldErrors({});
    try {
      await send(input);
      setStatus("success");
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
