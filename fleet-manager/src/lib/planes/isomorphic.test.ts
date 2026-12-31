import { describeIsomorphic } from "../../../test/imports/scan";

// versionfloors holds constants. Each library has its own import guard.
describeIsomorphic(new URL(".", import.meta.url), [
  "@/generated/versionfloors",
  "@/lib/labels",
  "@/lib/claims/names",
  "@/lib/claims/hosts",
  "@/lib/clusters/draft",
  "@/lib/drafts",
  "@/lib/environments",
  "@/lib/fields",
  "@/lib/fields/plane-urls",
  "@/lib/fields/slots",
  "@/lib/merge",
  "@/lib/policy",
  "@/lib/schema",
  "@/lib/session",
  "@/lib/session/precheck",
  "@/lib/text",
  "@/lib/write/create",
]);
