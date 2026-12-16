// What the Programs page (and the home page preview) says about each program.
// Names and ages stay in site-config.ts; this file adds the words and photos.
//
// Draft copy: only what the photos and the client's brief show. Nothing about
// licenses, curriculum, meals, transport or prices until the client confirms.
// No photo shows a child: the client's photos with children are not used.

import type { StaticImageData } from "next/image";

import parentCorner from "@/public/images/center-parent-corner.jpg";
import infantRoom from "@/public/images/program-infant-room.jpg";
import preschoolLiteracy from "@/public/images/program-preschool-literacy.jpg";
import schoolAgeRoom from "@/public/images/program-school-age-room.jpg";
import toddlerRoom from "@/public/images/program-toddler-room.jpg";
import welcomeClassroom from "@/public/images/center-welcome-classroom.jpg";
import { siteConfig } from "@/lib/site-config";

export type ProgramId = (typeof siteConfig.programs)[number]["id"];

export type ProgramDetails = {
  /** One or two sentences, shown on the Programs page and the home page. */
  summary: string;
  /** What children do there, 3 or 4 short points. */
  highlights: string[];
  photo: {
    src: StaticImageData;
    alt: string;
    /** CSS object-position: which part of the portrait photo stays visible. */
    focus: string;
  };
};

export const programDetails: Record<ProgramId, ProgramDetails> = {
  infant: {
    summary:
      "A calm, gentle room where babies are cared for on their own rhythm, with plenty of cuddles, songs and first discoveries.",
    highlights: [
      "Feeding and nap times that follow your baby's routine",
      "A quiet sleep area with an individual crib for each baby",
      "Tummy time, soft toys and gentle play",
      "Songs, words and smiles all day long",
    ],
    photo: {
      src: infantRoom,
      alt: "The infant room, with rows of cribs under a wall that reads “The Future of the World is in This Room”",
      focus: "50% 45%",
    },
  },
  toddler: {
    summary:
      "Busy little explorers learn to talk, play and do things on their own, in a clean, organized room made for their size.",
    highlights: [
      "Child-size tables and chairs for meals and activities",
      "First words through songs, picture books and stories",
      "Learning to share, take turns and help",
      "A clean, organized room with its own changing area",
    ],
    photo: {
      src: toddlerRoom,
      alt: "The toddler room, with a small white table and chairs, a changing table and a high chair",
      focus: "50% 65%",
    },
  },
  preschool: {
    summary:
      "Learning through play to get ready for kindergarten: letters, numbers, shapes, stories and new friends.",
    highlights: [
      "Letters, numbers, shapes and colors",
      "A reading corner and story time",
      "Arts, crafts and pretend play in the play kitchen",
      "Making friends and growing confidence",
    ],
    photo: {
      src: preschoolLiteracy,
      alt: "The preschool literacy area, with an alphabet poster, a book shelf, a world map and a play kitchen",
      focus: "50% 55%",
    },
  },
  school_age: {
    summary:
      "A room of their own for older children, to learn, create and spend time with friends in a safe place.",
    highlights: [
      "A dedicated school-age room",
      "Time for homework and reading",
      "Group games, projects and activities",
      "A friendly team that knows every child",
    ],
    photo: {
      src: schoolAgeRoom,
      alt: "The school-age room, with a table, chairs, a map of the United States and a “Together we can change the world” wall",
      focus: "50% 62%",
    },
  },
  before_after_school: {
    summary: `Care before school starts and after it ends, ${siteConfig.hours.days}, ${siteConfig.hours.time}.`,
    highlights: [
      "A calm start to the day before school",
      "Time to relax and play after a long school day",
      "A quiet place for homework",
      "Care that fits working parents' schedules",
    ],
    photo: {
      src: parentCorner,
      alt: "The welcome corner, with colorful kids' armchairs and a “Welcome to Kids Educare Academy” board",
      focus: "50% 70%",
    },
  },
  summer_camp: {
    summary:
      "Summer days full of fun and learning, so children keep growing and having a great time while school is out.",
    highlights: [
      "Arts, crafts and themed activities",
      "Games and group play",
      "Reading and learning to keep skills fresh",
      "Ask us about this year's dates",
    ],
    photo: {
      src: welcomeClassroom,
      alt: "A bright classroom with a colorful table and chairs, a “Welcome” banner and a shapes poster",
      focus: "50% 70%",
    },
  },
};
