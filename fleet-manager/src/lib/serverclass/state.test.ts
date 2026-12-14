import { describe, expect, it } from "vitest";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import type { SearchServerClass } from "@/generated/crds/searchserverclass";
import { MISSING_CLASS_TEXT, NOT_ACCEPTED_TEXT, classState } from "./state";

function cls(
  conditions?: NonNullable<DatabaseServerClass["status"]>["conditions"],
): DatabaseServerClass {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name: "cloudnative-pg" },
    spec: { controller: "camunda.io/cloudnative-pg" },
    ...(conditions && { status: { conditions } }),
  };
}

const accepted = (status: "True" | "False", reason: string, message = "") => ({
  type: "Accepted",
  status,
  reason,
  message,
  lastTransitionTime: "2026-11-30T09:00:00Z",
});

describe("classState", () => {
  it("says Accepted while the Accepted condition is True", () => {
    expect(classState(cls([accepted("True", "Accepted")]))).toEqual({
      accepted: true,
      text: "Accepted",
    });
  });

  it("gives the message of a class that its controller refuses", () => {
    expect(
      classState(
        cls([
          accepted(
            "False",
            "InvalidParameters",
            'CloudNativePGSettings "default" does not exist',
          ),
        ]),
      ),
    ).toEqual({
      accepted: false,
      text: 'CloudNativePGSettings "default" does not exist',
    });
  });

  it("gives the reason of a refusal without a message", () => {
    expect(classState(cls([accepted("False", "InvalidParameters")])).text).toBe(
      "InvalidParameters",
    );
  });

  it("says that no controller accepted a class without the condition", () => {
    expect(classState(cls())).toEqual({
      accepted: false,
      text: NOT_ACCEPTED_TEXT,
    });
  });

  it("says that a missing class does not exist", () => {
    expect(classState(undefined)).toEqual({
      accepted: false,
      text: MISSING_CLASS_TEXT,
    });
  });

  it("classState of a SearchServerClass reads its Accepted condition", () => {
    const search: SearchServerClass = {
      apiVersion: "core.camunda.io/v1",
      kind: "SearchServerClass",
      metadata: { name: "eck" },
      spec: { controller: "camunda.io/eck" },
      status: {
        conditions: [
          accepted("False", "InvalidParameters", 'Size offer "x": no storage'),
        ],
      },
    };
    expect(classState(search)).toEqual({
      accepted: false,
      text: 'Size offer "x": no storage',
    });
  });
});
