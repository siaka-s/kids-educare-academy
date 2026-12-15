"use client";

import { Eye, EyeOff, LogIn } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";

import { FormAlert, SubmitButton, TextField } from "@/components/forms/form-parts";
import { Button } from "@/components/ui/button";
import { Field, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { api } from "@/lib/api";
import { useFormSubmit } from "@/lib/use-form-submit";

/**
 * Where to go after signing in: the admin page asked for in ?next=,
 * only if it is an /admin page of this site. Anything else (another site,
 * "//evil.com", the login page itself) falls back to /admin.
 */
export function safeAdminPath(raw: string | null): string {
  if (!raw) return "/admin";
  try {
    const url = new URL(raw, window.location.origin);
    const isAdminPage = url.pathname === "/admin" || url.pathname.startsWith("/admin/");
    if (url.origin === window.location.origin && isAdminPage && url.pathname !== "/admin/login") {
      return url.pathname + url.search;
    }
  } catch {
    // Not a URL: ignore it.
  }
  return "/admin";
}

function nextPath(): string {
  return safeAdminPath(new URLSearchParams(window.location.search).get("next"));
}

type Credentials = { username: string; password: string };

// Admin sign-in. The API checks the password and sets the session cookie
// (HttpOnly: this page never sees it).
export function LoginForm() {
  const router = useRouter();
  const [showPassword, setShowPassword] = useState(false);
  const { status, message, submit, formRef, alertRef } = useFormSubmit((input: Credentials) =>
    api.admin.login(input.username, input.password),
  );

  // Already signed in (e.g. back button): go straight to the admin area.
  useEffect(() => {
    let cancelled = false;
    api.admin
      .me()
      .then(() => {
        if (!cancelled) router.replace(nextPath());
      })
      .catch(() => {
        // Signed out: stay on this page.
      });
    return () => {
      cancelled = true;
    };
  }, [router]);

  useEffect(() => {
    if (status === "success") router.replace(nextPath());
  }, [status, router]);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    void submit({
      username: String(data.get("username") ?? "").trim(),
      password: String(data.get("password") ?? ""),
    });
  }

  const busy = status === "submitting" || status === "success";

  return (
    <form ref={formRef} onSubmit={handleSubmit} className="flex flex-col gap-5">
      {status === "error" && message && <FormAlert ref={alertRef} message={message} withPhones={false} />}

      <TextField
        name="username"
        label="Username"
        autoComplete="username"
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        maxLength={32}
      />

      <Field>
        <FieldLabel htmlFor="field-password" className="text-base">
          Password
        </FieldLabel>
        <div className="relative">
          <Input
            id="field-password"
            name="password"
            type={showPassword ? "text" : "password"}
            autoComplete="current-password"
            required
            maxLength={72}
            className="h-11 bg-background px-3 pr-12 text-base md:text-base"
          />
          <Button
            type="button"
            variant="ghost"
            size="icon-lg"
            onClick={() => setShowPassword((shown) => !shown)}
            aria-label={showPassword ? "Hide password" : "Show password"}
            aria-pressed={showPassword}
            className="absolute top-1/2 right-1 size-10 -translate-y-1/2"
          >
            {showPassword ? <EyeOff aria-hidden /> : <Eye aria-hidden />}
          </Button>
        </div>
      </Field>

      <SubmitButton sending={busy} sendingLabel="Signing in…" className="md:w-full">
        <LogIn data-icon="inline-start" aria-hidden />
        Sign in
      </SubmitButton>
    </form>
  );
}
