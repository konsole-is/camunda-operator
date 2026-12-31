"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { usePerson } from "@/components/auth/person-context";
import { hrefOf } from "@/components/setup/management-releases/model";
import { hasRole } from "@/lib/auth/person";

/**
 * DowngradeLink leads an admin to the rollout page of the management release
 * called release, where they confirm a downgrade. A cluster manager cannot
 * open that page, so they read who can confirm it.
 */
export function DowngradeLink({
  release,
  children,
}: {
  release: string;
  children: ReactNode;
}): ReactNode {
  if (!hasRole(usePerson(), "admin"))
    return (
      <p className="text-sm text-muted">
        Only an admin can confirm a downgrade.
      </p>
    );
  return (
    <Link
      className="inline-flex min-h-6 w-fit items-center text-sm break-all underline"
      href={hrefOf(release) + "?tab=rollout"}
    >
      {children}
    </Link>
  );
}
