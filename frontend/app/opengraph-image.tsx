import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { ImageResponse } from "next/og";

import { servingList, siteConfig } from "@/lib/site-config";

// Picture shown when a page is shared (Facebook, WhatsApp, iMessage, X…),
// generated once at build time: the logo and pitch next to a classroom
// photo (no child in it).

export const alt = `${siteConfig.name}: child care in ${siteConfig.address.city}, Ohio`;
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

// This image cannot read the site's CSS variables: the palette colors
// (globals.css) are repeated here, for this file only.
const colors = {
  blue: "#1D6FA5",
  pinkDeep: "#C2185B",
  sky: "#4FB3E8",
  slate: "#1F2937",
};

const logo = await readFile(join(process.cwd(), "public/brand/logo.png"), "base64");
const photo = await readFile(join(process.cwd(), "public/images/center-welcome-classroom.jpg"), "base64");

export default function OpengraphImage() {
  return new ImageResponse(
    (
      <div style={{ display: "flex", width: "100%", height: "100%", backgroundColor: "#FFFFFF" }}>
        <div
          style={{
            display: "flex",
            flexDirection: "column",
            justifyContent: "center",
            width: 640,
            padding: "56px 56px 56px 64px",
            borderTop: `12px solid ${colors.sky}`,
          }}
        >
          <img src={`data:image/png;base64,${logo}`} width={200} height={140} alt="" />
          <div style={{ marginTop: 28, fontSize: 60, fontWeight: 700, lineHeight: 1.1, color: colors.blue }}>
            {`Child care in ${siteConfig.address.city}, Ohio`}
          </div>
          <div style={{ marginTop: 20, fontSize: 28, lineHeight: 1.4, color: colors.slate }}>
            {"Infants, toddlers, preschool, school-age, before & after school and summer camp."}
          </div>
          <div style={{ marginTop: 28, fontSize: 22, color: colors.pinkDeep, fontWeight: 700 }}>
            {`Serving ${servingList()}`}
          </div>
        </div>
        <img
          src={`data:image/jpeg;base64,${photo}`}
          width={560}
          height={630}
          alt=""
          style={{ objectFit: "cover", objectPosition: "50% 60%" }}
        />
      </div>
    ),
    size,
  );
}
