import { BookTourButton } from "@/components/book-tour-button";
import { siteConfig } from "@/lib/site-config";

// Temporary home page, until the real one (milestone 6).
export default function Home() {
  return (
    <main className="page-container flex flex-1 flex-col items-start justify-center gap-5 py-12 md:py-20">
      <h1 className="text-4xl text-primary md:text-5xl">{siteConfig.name}</h1>
      <p className="text-lg md:text-xl">
        Child care in {siteConfig.address.city}, Ohio. Open {siteConfig.hours.days},{" "}
        {siteConfig.hours.time}.
      </p>
      <BookTourButton />
    </main>
  );
}
