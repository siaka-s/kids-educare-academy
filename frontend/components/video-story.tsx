"use client";

import Image from "next/image";
import { useEffect, useId, useRef, useState, type MouseEvent } from "react";
import { Play, RotateCcw, X } from "lucide-react";
import { cn } from "cn";

import { BookTourButton } from "@/components/book-tour-button";
import { buttonVariants } from "@/components/ui/button";
import { videos, type VideoId } from "@/lib/videos";

type VideoStoryProps = {
  /** Which video to play (see lib/videos.ts). */
  video: VideoId;
  /** "card": the video's poster with a play button; "button": a plain button. */
  variant?: "card" | "button";
  className?: string;
};

/**
 * "Immersion": one of the center's videos, full screen like a story on phones,
 * centered on computers. Nothing is downloaded before the parent presses play
 * (preload="none"), and playback starts from that press, so sound is allowed.
 * The native <dialog> keeps keyboard focus inside, closes with Escape and
 * gives focus back to the button that opened it.
 */
export function VideoStory({ video: id, variant = "card", className }: VideoStoryProps) {
  const video = videos[id];
  const descriptionId = useId();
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
    const player = videoRef.current;
    if (player) {
      // Set here, not as an attribute: a poster attribute is downloaded with
      // the page, even when nobody opens the video.
      player.poster ||= video.poster.src;
      player.currentTime = 0;
      void player.play().catch(() => {
        // Autoplay refused (rare, e.g. low-power mode): the controls stay usable.
      });
    }
  }

  function replay() {
    setEnded(false);
    const player = videoRef.current;
    if (player) {
      player.currentTime = 0;
      void player.play().catch(() => {});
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
          <Image src={video.poster} alt="" fill sizes="(min-width: 640px) 20rem, 50vw" placeholder="blur" className="object-cover" />
          <span className="absolute inset-0 flex items-center justify-center">
            <span className="flex size-14 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-lg transition-transform group-hover:scale-105 motion-reduce:transition-none sm:size-18">
              <Play className="ml-1 size-6 fill-current sm:size-8" aria-hidden />
            </span>
          </span>
          {/* Phones show two cards side by side: smaller label there. */}
          <span className="absolute inset-x-2 bottom-2 flex flex-col rounded-xl bg-background/95 px-3 py-2 sm:inset-x-3 sm:bottom-3 sm:rounded-2xl sm:px-4 sm:py-3">
            <span className="font-heading text-base leading-tight text-primary sm:text-lg">{video.cardTitle}</span>
            <span className="text-sm text-muted-foreground">{video.duration}, sound on</span>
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
          {video.buttonLabel}
        </button>
      )}

      <dialog
        ref={dialogRef}
        aria-label={video.dialogLabel}
        aria-describedby={descriptionId}
        onClose={handleClose}
        // A click on the dark area around the video closes the tour.
        onClick={(event) => {
          if (event.target === event.currentTarget) dialogRef.current?.close();
        }}
        className="m-0 h-dvh max-h-none w-screen max-w-none overflow-hidden bg-foreground p-0 backdrop:bg-foreground/85 md:m-auto md:h-[90dvh] md:w-auto md:aspect-9/16 md:rounded-3xl"
      >
        <p id={descriptionId} className="sr-only">
          {video.description}
        </p>
        <video
          ref={videoRef}
          src={video.src}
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
          <span className="sr-only">Close the video</span>
        </button>
      </dialog>
    </>
  );
}
