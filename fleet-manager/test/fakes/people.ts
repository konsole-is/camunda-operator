import type { Person } from "@/lib/auth/person";

/** ada is a signed-in admin. */
export const ada: Person = {
  id: "ada-id",
  name: "Ada Admin",
  email: "ada@example.com",
  role: "admin",
};

/** carl is a signed-in cluster manager. */
export const carl: Person = {
  id: "carl-id",
  name: "Carl Manager",
  email: "carl@example.com",
  role: "cluster-manager",
};
