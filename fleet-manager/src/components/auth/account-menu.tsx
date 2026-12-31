"use client";

import { LogOut } from "lucide-react";
import type { ReactNode } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { isLocal, type Role } from "@/lib/auth/person";
import { usePerson } from "./person-context";

const ROLE_LABELS: Record<Role, string> = {
  admin: "Admin",
  "cluster-manager": "Cluster manager",
};

/**
 * AccountMenu shows the name, the email, and the role of the person, and
 * signs out. A person without a name goes by the email, else by the id. It
 * renders nothing without login.
 */
export function AccountMenu(): ReactNode {
  const person = usePerson();
  if (isLocal(person)) return null;
  const name = person.name || person.email || person.id;
  const initials = initialsOf(name);
  return (
    <Popover>
      <PopoverTrigger asChild>
        <button
          type="button"
          aria-label={`${initials}, account of ${name}`}
          className="inline-flex size-10 items-center justify-center rounded-full border border-control-edge bg-panel-2 text-sm font-medium text-text hover:border-control-edge-strong"
        >
          {initials}
        </button>
      </PopoverTrigger>
      <PopoverContent align="end" sideOffset={8} aria-label="Account">
        <div className="flex flex-col gap-1.5 px-1 pt-1 break-words">
          <span className="font-medium text-text">{name}</span>
          {person.email && person.email !== name && (
            <span className="text-muted">{person.email}</span>
          )}
          <Badge variant="outline" className="mt-1 self-start">
            {ROLE_LABELS[person.role]}
          </Badge>
        </div>
        <form
          method="post"
          action="/auth/sign-out"
          className="border-t border-divider pt-2"
        >
          <Button
            type="submit"
            variant="ghost"
            className="w-full justify-start"
          >
            <LogOut aria-hidden />
            Sign out
          </Button>
        </form>
      </PopoverContent>
    </Popover>
  );
}

function initialsOf(name: string): string {
  const words = name.split(/\s+/).filter(Boolean);
  const ends = words.length > 1 ? [words[0], words.at(-1)!] : words;
  return ends.map((word) => [...word][0].toUpperCase()).join("");
}
