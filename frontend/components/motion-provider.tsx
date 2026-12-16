"use client";

import { MotionConfig } from "motion/react";
import type { ReactNode } from "react";

// Motion settings for the public pages. reducedMotion="user": when the
// visitor has turned on "reduce motion", Motion skips movement (position,
// scale) and keeps at most a fade.
export function MotionProvider({ children }: { children: ReactNode }) {
  return <MotionConfig reducedMotion="user">{children}</MotionConfig>;
}
