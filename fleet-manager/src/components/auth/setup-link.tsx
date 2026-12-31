"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { hasRole } from "@/lib/auth/person";
import { usePerson } from "./person-context";

/**
 * SetupLink is a link from a Fleet page to a Setup page. For a cluster
 * manager, who cannot open Setup, it is the plain text.
 */
export function SetupLink({
  href,
  className,
  children,
}: {
  href: string;
  className?: string;
  children: ReactNode;
}): ReactNode {
  if (!hasRole(usePerson(), "admin")) return children;
  return (
    <Link href={href} className={className}>
      {children}
    </Link>
  );
}
