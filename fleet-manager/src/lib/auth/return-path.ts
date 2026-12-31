import "server-only";

const HOME = "/fleet";
const BASE = "https://fleet.invalid";

// The cookie of a sign-in holds the path as JSON, and a browser drops a cookie over 4096 bytes.
const MAX_LENGTH = 2000;

/**
 * returnPath returns where a person goes after sign-in: value when it is a
 * path of the app, and /fleet for anything else. No result leads to another
 * host or to a page of sign-in, other than /auth/signed-in.
 */
export function returnPath(
  value: string | string[] | null | undefined,
): string {
  if (
    typeof value !== "string" ||
    !value.startsWith("/") ||
    !URL.canParse(value, BASE)
  )
    return HOME;
  // A browser resolves dots, backslashes, and control characters too, so
  // the checks look at the address that it would open.
  const { origin, pathname, search, hash } = new URL(value, BASE);
  if (origin !== BASE || pathname.startsWith("//") || isSignIn(pathname))
    return HOME;
  const path = pathname + search + hash;
  return JSON.stringify(path).length > MAX_LENGTH ? HOME : path;
}

function isSignIn(pathname: string): boolean {
  if (pathname === "/auth/signed-in") return false;
  try {
    return /^\/auth(\/|$)/.test(decodeURIComponent(pathname));
  } catch {
    return true;
  }
}
