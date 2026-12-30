import "server-only";

/** securityHeaders returns the security headers of an answer. A script runs only with nonce, which must be new for each request. login says that people reach the app over HTTPS. */
export function securityHeaders(
  nonce: string,
  login: boolean,
): Record<string, string> {
  // In development, React reads the stack of a server error with eval.
  const dev = process.env.NODE_ENV === "development" ? " 'unsafe-eval'" : "";
  const policy = [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${dev}`,
    // Radix and the charts set inline styles in the browser, without a nonce.
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data:",
    "object-src 'none'",
    "base-uri 'none'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ];
  return {
    "Content-Security-Policy": policy.join("; "),
    "X-Content-Type-Options": "nosniff",
    "Referrer-Policy": "same-origin",
    ...(login && { "Strict-Transport-Security": "max-age=31536000" }),
  };
}
