"use client";

import { Send } from "lucide-react";
import { useState, type FormEvent } from "react";

import {
  FormAlert,
  FormSuccess,
  Honeypot,
  HONEYPOT_NAME,
  SubmitButton,
  TextareaField,
  TextField,
} from "@/components/forms/form-parts";
import { StarRatingInput } from "@/components/forms/star-rating-input";
import { api } from "@/lib/api";
import { useFormSubmit } from "@/lib/use-form-submit";

// New review. Published only after the owner approves it (admin area).
export function ReviewForm() {
  const { status, message, fieldErrors, submit, clearFieldError, handleFieldChange, formRef, alertRef } =
    useFormSubmit(api.submitReview, "review");
  const [rating, setRating] = useState<number | null>(null);

  if (status === "success") {
    return (
      <FormSuccess title="Thank you for your review!">
        <p>It will appear on this page once we have read it.</p>
      </FormSuccess>
    );
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const text = (name: string) => String(data.get(name) ?? "").trim();
    void submit({
      author_name: text("author_name"),
      rating,
      comment: text("comment"),
      website: text(HONEYPOT_NAME),
    });
  }

  return (
    <form ref={formRef} noValidate onSubmit={handleSubmit} onChange={handleFieldChange} className="relative flex flex-col gap-6">
      {status === "error" && message && <FormAlert ref={alertRef} message={message} withPhones={false} />}

      <Honeypot />

      <StarRatingInput
        name="rating"
        value={rating}
        onChange={(stars) => {
          setRating(stars);
          clearFieldError("rating");
        }}
        error={fieldErrors.rating}
      />
      <TextField
        name="author_name"
        label="Your name"
        description="As it will appear with your review, for example Jane D."
        autoComplete="name"
        maxLength={60}
        error={fieldErrors.author_name}
      />
      <TextareaField
        name="comment"
        label="Your review"
        minLength={2}
        maxLength={1000}
        className="min-h-36"
        error={fieldErrors.comment}
      />

      <div className="flex flex-col gap-3">
        <SubmitButton sending={status === "submitting"}>
          <Send data-icon="inline-start" aria-hidden />
          Send my review
        </SubmitButton>
        <p className="text-sm text-muted-foreground">
          Reviews are published after we read them. We never show your e-mail or phone: we do not ask
          for them.
        </p>
      </div>
    </form>
  );
}
