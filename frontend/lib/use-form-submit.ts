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
    }
  }

  useEffect(() => {
    if (status !== "error") return;
    const firstInvalid = formRef.current?.querySelector<HTMLElement>('[aria-invalid="true"]');
    (firstInvalid ?? alertRef.current)?.focus();
  }, [status, fieldErrors]);

  return { status, message, fieldErrors, submit, formRef, alertRef };
}
