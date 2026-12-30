"use client";

import { createContext, type ReactNode, useContext, useEffect } from "react";
import { followSession } from "@/lib/auth/browser-session";
import { LOCAL_PERSON, type Person } from "@/lib/auth/person";

const PersonContext = createContext(LOCAL_PERSON);

/**
 * PersonProvider gives the pages below it the person of the request, and
 * follows their session, which ends at endsAt. Leave both unset without
 * login. What a page hides from a role is not a check: the server checks
 * each request.
 */
export function PersonProvider({
  person = LOCAL_PERSON,
  endsAt,
  children,
}: {
  person?: Person;
  endsAt?: number;
  children: ReactNode;
}): ReactNode {
  useEffect(
    () => (endsAt === undefined ? undefined : followSession(endsAt)),
    [endsAt],
  );
  return <PersonContext value={person}>{children}</PersonContext>;
}

/** usePerson returns the person of the page. Without login, and without a PersonProvider, it is LOCAL_PERSON. */
export function usePerson(): Person {
  return useContext(PersonContext);
}
