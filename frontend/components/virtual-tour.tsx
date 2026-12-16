"use client";

import Image from "next/image";
import { useEffect, useRef, useState, type MouseEvent } from "react";
import { Play, RotateCcw, X } from "lucide-react";
import { cn } from "cn";

import { BookTourButton } from "@/components/book-tour-button";
import { buttonVariants } from "@/components/ui/button";
import { siteConfig } from "@/lib/site-config";
import poster from "@/public/videos/virtual-tour-poster.jpg";

// Served by our own server: no YouTube, so no cookies or tracking.
const VIDEO_SRC = "/videos/virtual-tour.mp4";
const DURATION = "42 seconds";
const DESCRIPTION_ID = "virtual-tour-description";

type VirtualTourProps = {
  /** "card": the video's opening image with a play button; "button": a plain button. */
  variant?: "card" | "button";
  className?: string;
};

/**
 * "Immersion": the center's video tour, full screen like a story on phones,
 * centered on computers. Nothing is downloaded before the parent presses play
 * (preload="none"), and playback starts from that press, so sound is allowed.
 * The native <dialog> keeps keyboard focus inside, closes with Escape and
 * gives focus back to the button that opened it.
 */
export function VirtualTour({ variant = "card", className }: VirtualTourProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const videoRef = useRef<HTMLVideoElement>(null);
  // The button that opened the tour gets the focus back on close (Safari
  // does not focus a button on click, so the browser cannot do it alone).
  const openerRef = useRef<HTMLButtonElement | null>(null);
  const [ended, setEnded] = useState(false);

  function open(event: MouseEvent<HTMLButtonElement>) {
    openerRef.current = event.currentTarget;
    setEnded(false);
    dialogRef.current?.showModal();
    // The page behind must not scroll while the tour is open.
    document.documentElement.style.overflow = "hidden";
    const video = videoRef.current;
    if (video) {
      video.currentTime = 0;
      void video.play().catch(() => {
        // Autoplay refused (rare, e.g. low-power mode): the controls stay usable.
      });
    }
  }

  function replay() {
    setEnded(false);
    const video = videoRef.current;
    if (video) {
      video.currentTime = 0;
      void video.play().catch(() => {});
    }
  }

  // Runs on every way of closing: the X button, Escape, or a click outside.
  function handleClose() {
    videoRef.current?.pause();
    document.documentElement.style.overflow = "";
    openerRef.current?.focus();
  }

  // Leaving the page with the tour open must not leave the page unscrollable.
  useEffect(() => () => void (document.documentElement.style.overflow = ""), []);

  return (
    <>
      {variant === "card" ? (
        <button
          type="button"
          onClick={open}
          className={cn(
            "group relative block aspect-9/16 w-full overflow-hidden rounded-3xl bg-muted text-left shadow-sm transition-shadow hover:shadow-lg focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none",
            className,
          )}
        >
          <Image src={poster} alt="" fill sizes="20rem" placeholder="blur" className="object-cover" />
          <span className="absolute inset-0 flex items-center justify-center">
            <span className="flex size-18 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-lg transition-transform group-hover:scale-105 motion-reduce:transition-none">
              <Play className="ml-1 size-8 fill-current" aria-hidden />
            </span>
          </span>
          <span className="absolute inset-x-3 bottom-3 flex flex-col rounded-2xl bg-background/95 px-4 py-3">
            <span className="font-heading text-lg text-primary">Take a virtual tour</span>
            <span className="text-sm text-muted-foreground">{DURATION}, sound on</span>
          </span>
        </button>
      ) : (
        <button
          type="button"
          onClick={open}
          className={cn(
            buttonVariants({ variant: "outline" }),
            "h-11 border-primary/30 px-4 text-base text-primary",
            className,
          )}
        >
          <Play data-icon="inline-start" className="fill-current" aria-hidden />
          Watch the virtual tour
        </button>
      )}

      <dialog
        ref={dialogRef}
        aria-label={`Virtual tour of ${siteConfig.name}`}
        aria-describedby={DESCRIPTION_ID}
        onClose={handleClose}
        // A click on the dark area around the video closes the tour.
        onClick={(event) => {
          if (event.target === event.currentTarget) dialogRef.current?.close();
        }}
        className="m-0 h-dvh max-h-none w-screen max-w-none overflow-hidden bg-foreground p-0 backdrop:bg-foreground/85 md:m-auto md:h-[90dvh] md:w-auto md:aspect-9/16 md:rounded-3xl"
      >
        <p id={DESCRIPTION_ID} className="sr-only">
          A {DURATION} video tour of the center, with music and no narration: the welcome corner, the
          arts and shapes classroom, the literacy area, the play and discovery area, the infant room
          and its nap area, the toddler room and the school-age room.
        </p>
        <video
          ref={videoRef}
          src={VIDEO_SRC}
          poster={poster.src}
          preload="none"
          controls
          playsInline
          onEnded={() => setEnded(true)}
          onPlay={() => setEnded(false)}
          className="size-full object-contain"
        />

        {ended && (
          <div className="absolute inset-0 flex flex-col items-center justify-center gap-4 bg-foreground/70 p-6 text-center">
            <p className="font-heading text-2xl text-background">Come see it for yourself</p>
            <BookTourButton />
            <button
              type="button"
              onClick={replay}
              className="inline-flex min-h-11 items-center gap-2 rounded-lg px-4 font-semibold text-background underline underline-offset-4"
            >
              <RotateCcw className="size-4" aria-hidden />
              Watch again
            </button>
          </div>
        )}

        <button
          type="button"
          autoFocus
          onClick={() => dialogRef.current?.close()}
          className="absolute top-3 right-3 flex size-11 items-center justify-center rounded-full bg-foreground/70 text-background focus-visible:ring-3 focus-visible:ring-background/60 focus-visible:outline-none"
        >
          <X className="size-6" aria-hidden />
          <span className="sr-only">Close the virtual tour</span>
        </button>
      </dialog>
    </>
  );
}
