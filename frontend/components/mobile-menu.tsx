"use client";

import { Menu, Phone } from "lucide-react";
import { useState } from "react";

import { BookTourButton } from "@/components/book-tour-button";
import { NavLinks } from "@/components/nav-links";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { siteConfig } from "@/lib/site-config";

// Menu of small screens: a panel that slides in from the right.
// It closes when a link is chosen, with Escape, or with the close button.
export function MobileMenu() {
  const [open, setOpen] = useState(false);

  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger render={<Button variant="ghost" size="icon-lg" className="size-11" aria-label="Open menu" />}>
        <Menu className="size-6" aria-hidden />
      </SheetTrigger>
      <SheetContent side="right" className="w-4/5">
        <SheetHeader>
          <SheetTitle className="text-lg">{siteConfig.name}</SheetTitle>
        </SheetHeader>
        <nav aria-label="Main" className="px-2">
          <NavLinks layout="column" onNavigate={() => setOpen(false)} />
        </nav>
        <SheetFooter className="gap-3">
          <BookTourButton className="w-full" />
          {siteConfig.phones.map((phone) => (
            <a
              key={phone.tel}
              href={`tel:${phone.tel}`}
              className="flex items-center justify-center gap-2 rounded-lg border py-2 font-medium text-primary hover:bg-muted"
            >
              <Phone className="size-4" aria-hidden />
              {phone.display}
            </a>
          ))}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
