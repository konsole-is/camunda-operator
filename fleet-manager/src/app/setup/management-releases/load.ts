import { notFound } from "next/navigation";
import { SOURCE_KINDS } from "@/components/setup/management-releases/model";
import { knownAbsent, loadSnapshot } from "@/lib/k8s/snapshot";
import { ENVIRONMENT_LABEL } from "@/lib/labels";
import { listSecretRefsIn } from "@/lib/secrets";
import { writeMode } from "@/lib/write/writer";
import {
  applyManagementMove,
  applyManagementReleaseChange,
  previewManagementMove,
  previewManagementReleaseChange,
} from "./actions";

export async function loadManagementReleases() {
  const [initial, mode] = await Promise.all([
    loadSnapshot(SOURCE_KINDS),
    writeMode().catch(() => undefined),
  ]);
  return { initial, mode };
}

export async function loadManagementEditor(name?: string) {
  const { initial, mode } = await loadManagementReleases();
  if (
    name &&
    knownAbsent(
      initial.readErrors,
      "CamundaManagementRelease",
      initial.releases,
      name,
    )
  )
    notFound();
  const environments = new Set(
    initial.environments
      .filter(
        (e) => !name || e.spec.managementReleases?.allowed?.includes(name),
      )
      .map((e) => e.metadata.name),
  );
  const namespaces = new Set([
    ...initial.namespaces
      .filter((n) => environments.has(n.metadata?.labels?.[ENVIRONMENT_LABEL]))
      .map((n) => n.metadata?.name),
    ...[...initial.claims, ...initial.planes]
      .filter((r) => !name || r.spec.releaseRef === name)
      .map((r) => r.metadata.namespace),
  ]);
  const secrets = await listSecretRefsIn(
    [...namespaces].filter((ns): ns is string => Boolean(ns)),
  );
  return {
    initial,
    mode,
    secrets,
    name,
    actions: {
      previewChange: previewManagementReleaseChange,
      applyChange: applyManagementReleaseChange,
      previewMove: previewManagementMove,
      applyMove: applyManagementMove,
    },
  };
}
