import type { Metadata } from "next";
import Image from "next/image";

import { LoginForm } from "@/components/admin/login-form";
import { siteConfig } from "@/lib/site-config";

export const metadata: Metadata = { title: "Sign in" };

// Mobile first: the card fills the phone screen; from md it stays a
// readable width, centered on the light blue background.
export default function AdminLoginPage() {
  return (
    <main className="flex flex-1 items-start justify-center px-4 py-10 md:items-center md:py-16">
      <div className="flex w-full flex-col gap-6 rounded-2xl bg-background p-6 shadow-sm md:max-w-md md:p-8">
        <div className="flex flex-col items-center gap-3 text-center">
          <Image
            src="/brand/logo-mark.png"
            alt={siteConfig.name}
            width={735}
            height={625}
            priority
            className="h-16 w-auto"
          />
          <h1 className="text-2xl text-primary md:text-3xl">Admin sign in</h1>
          <p className="text-muted-foreground">Tour requests, enrollments, messages and reviews.</p>
        </div>
        <LoginForm />
      </div>
    </main>
  );
}
