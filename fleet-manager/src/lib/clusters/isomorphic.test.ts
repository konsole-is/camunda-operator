import { describeIsomorphic } from "../../../test/imports/scan";

// The modules of @/lib that the draft imports are isomorphic under their own
// guards.
describeIsomorphic(new URL(".", import.meta.url), [
  "@/lib/claims/hosts",
  "@/lib/claims/names",
  "@/lib/claims/requests",
  "@/lib/drafts",
  "@/lib/environments",
  "@/lib/fields",
  "@/lib/fields/slots",
  "@/lib/k8s/kinds",
  "@/lib/labels",
  "@/lib/merge",
  "@/lib/policy",
  "@/lib/session/locks",
  "@/lib/session/steps",
  "@/lib/write/create",
]);
