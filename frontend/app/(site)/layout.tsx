import { Analytics } from "@/components/analytics";
import { CallBar } from "@/components/call-bar";
import { MotionProvider } from "@/components/motion-provider";
import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";
import { childCareJsonLd, jsonLdScript } from "@/lib/seo";

// Layout of the public pages. The parentheses of "(site)" keep it out of
// the URL: app/(site)/book-a-tour is served at /book-a-tour.
export default function SiteLayout({ children }: LayoutProps<"/">) {
  return (
    // Bottom padding below 1024 px: room for the fixed call bar.
    <div className="flex flex-1 flex-col pb-[calc(4rem+env(safe-area-inset-bottom))] lg:pb-0">
      {/* Structured data about the center, for Google (schema.org ChildCare). */}
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: jsonLdScript(childCareJsonLd()) }} />
      <MotionProvider>
        <SiteHeader />
        {children}
        <SiteFooter />
        <CallBar />
        <Analytics />
      </MotionProvider>
    </div>
  );
}
