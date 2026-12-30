import type { ReactNode } from "react";
import { PersonProvider } from "@/components/auth/person-context";
import { AppShell } from "@/components/fleet/app-shell";
import { GitBanner } from "@/components/fleet/git-banner";
import { SetupBreadcrumb } from "@/components/fleet/setup-breadcrumb";
import { SetupNav } from "@/components/fleet/setup-nav";
import { currentAccess } from "@/lib/auth/access";

export default async function SetupLayout({
  children,
}: {
  children: ReactNode;
}) {
  const access = await currentAccess();
  return (
    <PersonProvider person={access?.person} endsAt={access?.endsAt}>
      <AppShell banner={<GitBanner />} sideNav={<SetupNav />}>
        <SetupBreadcrumb />
        {children}
      </AppShell>
    </PersonProvider>
  );
}
