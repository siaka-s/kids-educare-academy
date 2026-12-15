import { AdminShell } from "@/components/admin/admin-shell";

// Every admin page except /admin/login: signed-in admins only.
export default function ProtectedAdminLayout({ children }: LayoutProps<"/admin">) {
  return <AdminShell>{children}</AdminShell>;
}
