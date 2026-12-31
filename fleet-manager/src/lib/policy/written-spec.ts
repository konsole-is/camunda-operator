const envDefaults = {
  "secretKeyRef.name": "",
  "configMapKeyRef.name": "",
  "secretRef.name": "",
  "configMapRef.name": "",
  "fileKeyRef.optional": false,
};

const specDefaults = {
  CamundaManagementRelease: envDefaults,
  CamundaManagementClusterClaim: {
    ...envDefaults,
    "mail.smtpPort": 587,
    "credentialsSecretRef.usernameKey": "username",
    "credentialsSecretRef.passwordKey": "password",
    "adminCredentialsSecretRef.usernameKey": "username",
    "adminCredentialsSecretRef.passwordKey": "password",
  },
  CamundaClusterClaim: {
    ...envDefaults,
    "retained.completed": 7,
    "retained.failed": 3,
    "persistentVolumeClaimRetentionPolicy.whenDeleted": "Delete",
  },
};

/** matchesWrittenSpec permits only the extra fields that admission defaults for this kind. */
export function matchesWrittenSpec(
  kind: keyof typeof specDefaults,
  live: unknown,
  sent: unknown,
): boolean {
  return holdsSent(live, sent, "spec", specDefaults[kind]);
}

function holdsSent(
  live: unknown,
  sent: unknown,
  parent: string,
  fieldDefaults: Record<string, unknown>,
): boolean {
  // The parameters of a selection are free JSON and get no default.
  const defaults: Record<string, unknown> =
    parent === "plugins" ? {} : fieldDefaults;
  if (Array.isArray(sent))
    return (
      Array.isArray(live) &&
      live.length === sent.length &&
      sent.every((item, i) => holdsSent(live[i], item, parent, defaults))
    );
  if (typeof sent !== "object" || sent === null) return live === sent;
  if (typeof live !== "object" || live === null || Array.isArray(live))
    return false;
  const fields = sent as Record<string, unknown>;
  return (
    Object.entries(live).every(([key, value]) =>
      Object.hasOwn(fields, key)
        ? holdsSent(value, fields[key], key, defaults)
        : Object.hasOwn(defaults, `${parent}.${key}`) &&
          value === defaults[`${parent}.${key}`],
    ) && Object.keys(fields).every((key) => Object.hasOwn(live, key))
  );
}
