"use client";

import { Send } from "lucide-react";
import type { FormEvent } from "react";

import {
  FormAlert,
  FormSuccess,
  Honeypot,
  HONEYPOT_NAME,
  SubmitButton,
  TextareaField,
  TextField,
} from "@/components/forms/form-parts";
import { api } from "@/lib/api";
import { siteConfig } from "@/lib/site-config";
import { useFormSubmit } from "@/lib/use-form-submit";

// Contact form: a question for the center. Every field is required: the
// e-mail receives the automatic acknowledgment, the phone lets us call back.
export function ContactForm() {
  const { status, message, fieldErrors, submit, handleFieldChange, formRef, alertRef } =
    useFormSubmit(api.submitContact, "contact");

  if (status === "success") {
    return (
      <FormSuccess title="Thank you! Your message is on its way." confirmationSent>
        <p>We will get back to you shortly. A confirmation has been sent to your e-mail address.</p>
      </FormSuccess>
    );
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const text = (name: string) => String(data.get(name) ?? "").trim();
    void submit({
      name: text("name"),
      email: text("email"),
      phone: text("phone"),
      message: text("message"),
      website: text(HONEYPOT_NAME),
    });
  }

  return (
    <form ref={formRef} noValidate onSubmit={handleSubmit} onChange={handleFieldChange} className="relative flex flex-col gap-6">
      <h2 className="text-2xl text-primary">Send us a message</h2>

      {status === "error" && message && <FormAlert ref={alertRef} message={message} />}

      <Honeypot />

      <TextField name="name" label="Your name" autoComplete="name" maxLength={100} error={fieldErrors.name} />
      <TextField
        name="email"
        label="E-mail"
        type="email"
        autoComplete="email"
        inputMode="email"
        maxLength={254}
        description="We will send you a confirmation that we received your message."
        error={fieldErrors.email}
      />
      <TextField
        name="phone"
        label="Phone"
        type="tel"
        autoComplete="tel"
        inputMode="tel"
        maxLength={30}
        description="So we can call you back if that is easier."
        error={fieldErrors.phone}
      />
      <TextareaField
        name="message"
        label="Your message"
        minLength={2}
        maxLength={2000}
        className="min-h-40"
        error={fieldErrors.message}
      />

      <div className="flex flex-col gap-3">
        <SubmitButton sending={status === "submitting"}>
          <Send data-icon="inline-start" aria-hidden />
          Send my message
        </SubmitButton>
        <p className="text-sm text-muted-foreground">
          We only use your details to answer you. See our{" "}
          <a href={siteConfig.privacyPolicy.href} className="text-primary underline underline-offset-4">
            privacy policy
          </a>
          .
        </p>
      </div>
    </form>
  );
}
