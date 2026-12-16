import type { StaticImageData } from "next/image";

import activitiesPoster from "@/public/videos/day-of-activities-poster.jpg";
import tourPoster from "@/public/videos/virtual-tour-poster.jpg";

// "Immersion" videos, served by our own server (no YouTube: no cookies or
// tracking). 720×1280 H.264, about 10 MB each; originals stay out of Git.
// No child's face is visible in any of them (checked frame by frame).

export type VideoId = "tour" | "activities";

export type VideoDetails = {
  src: string;
  poster: StaticImageData;
  /** Card title, e.g. "Take a virtual tour". */
  cardTitle: string;
  /** Button label, e.g. "Watch the virtual tour". */
  buttonLabel: string;
  /** Name of the dialog for screen readers. */
  dialogLabel: string;
  duration: string;
  /** What the video shows, for screen readers (no narration in the videos). */
  description: string;
};

export const videos: Record<VideoId, VideoDetails> = {
  tour: {
    src: "/videos/virtual-tour.mp4",
    poster: tourPoster,
    cardTitle: "Take a virtual tour",
    buttonLabel: "Watch the virtual tour",
    dialogLabel: "Virtual tour of the center",
    duration: "42 seconds",
    description:
      "A 42 second video tour of the center, with music and no narration: the welcome corner, the arts and shapes classroom, the literacy area, the play and discovery area, the infant room and its nap area, the toddler room and the school-age room.",
  },
  activities: {
    src: "/videos/day-of-activities.mp4",
    poster: activitiesPoster,
    cardTitle: "A day of activities",
    buttonLabel: "Watch a day of activities",
    dialogLabel: "A day of activities at the center",
    duration: "30 seconds",
    description:
      "A 30 second video of the children's activities, filmed from above, with music and no narration: shapes recognition, building with triangles, pom-pom art, threading for hand-eye coordination, alphabet recognition, matching colors and shapes, and creative crafts around the table.",
  },
};
