import "server-only";

/** logEvent writes event and fields as one JSON line to the log of the server. fields must hold no secret, no token, and no spec. */
export function logEvent(event: string, fields: Record<string, unknown>): void {
  console.log(
    JSON.stringify({ ...fields, time: new Date().toISOString(), event }),
  );
}
