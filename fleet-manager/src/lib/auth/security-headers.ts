import "server-only";

/** securityHeaders returns the security headers of an answer. A script runs only with nonce, which must be new for each request. login says that people reach the app over HTTPS. */
export function securityHeaders(
  nonce: string,
  login: boolean,
): Record<string, string> {
  const policy = [
    "default-src 'self'",
    // Ajv compiles the schemas of the forms with eval. A registration brings
    // its schema at run time, so no build can compile it.
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic' 'unsafe-eval'`,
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
