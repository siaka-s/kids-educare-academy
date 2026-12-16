"use client";

import { motion } from "motion/react";
import type { ReactNode } from "react";

// Fades a block in, with a short rise, the first time it scrolls into view.
// Use it below the fold only: content at the top of a page must show at once
// (it would delay the main paint and lower the mobile score).
export function Reveal({ className, children }: { className?: string; children: ReactNode }) {
  return (
    <motion.div
      className={className}
      initial={{ opacity: 0, y: 16 }}
      whileInView={{ opacity: 1, y: 0 }}
      // Starts as soon as the top of the block is 64 px inside the screen;
      // only once, so scrolling back up does not replay it.
      viewport={{ once: true, margin: "0px 0px -64px 0px" }}
      transition={{ duration: 0.4, ease: "easeOut" }}
    >
      {children}
    </motion.div>
  );
}
