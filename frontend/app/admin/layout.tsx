import type { Metadata } from "next";

// Every /admin page: never indexed by search engines, own look (no public
// header, footer or call bar).
export const metadata: Metadata = {
  title: { template: "%s | Admin", default: "Admin" },
  robots: { index: false, follow: false },
};

export default function AdminLayout({ children }: LayoutProps<"/admin">) {
  return <div className="flex flex-1 flex-col bg-sky-soft">{children}</div>;
}
