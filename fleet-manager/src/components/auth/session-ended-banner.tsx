"use client";

import { CircleAlert } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { useSessionEnded } from "@/lib/auth/browser-session";

/**
 * SessionEndedBannerView asks the person to sign in on a new tab, so that
 * the page keeps its edits. It brings its own page gutter.
 */
export function SessionEndedBannerView(): ReactNode {
  return (
    <div className="px-4 pt-4 md:px-8">
      <div
        role="alert"
        className="flex flex-wrap items-center gap-3 rounded-lg border border-border bg-panel px-3.5 py-2.5 text-sm"
      >
        <CircleAlert aria-hidden className="size-4 shrink-0 text-bad" />
        <span className="min-w-0 flex-1 text-text">
          Your session ended. Your changes are still on this page. Sign in on
          the new tab that opens, then come back here.
        </span>
        <Button asChild variant="outline">
          <a
            href="/auth/sign-in?return=/auth/signed-in"
            target="_blank"
            rel="noreferrer"
          >
            Open sign-in
          </a>
        </Button>
      </div>
    </div>
  );
}

/** SessionEndedBanner is SessionEndedBannerView while the session of the page is over, and nothing otherwise. */
export function SessionEndedBanner(): ReactNode {
  return useSessionEnded() ? <SessionEndedBannerView /> : null;
}
