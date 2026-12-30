// This module runs in the browser and on the server.

/**
 * Role is what a person can do. A cluster manager manages Camunda clusters
 * and management planes. An admin also manages the fleet manager.
 */
export type Role = "admin" | "cluster-manager";

/** Person is who uses the app. id is the subject of the OIDC provider, which never changes and is never empty. */
export type Person = { id: string; name: string; email: string; role: Role };

/** LOCAL_PERSON is everyone who reaches an app without login. */
export const LOCAL_PERSON: Person = {
  id: "",
  name: "",
  email: "",
  role: "admin",
};

/** isLocal says that the app has no login, so that nobody knows who person is. */
export function isLocal(person: Person): boolean {
  return person.id === LOCAL_PERSON.id;
}

/** hasRole says that person can do what role can do. */
export function hasRole(person: Person, role: Role): boolean {
  return person.role === "admin" || person.role === role;
}
