import "server-only";
import fs from "node:fs";
import {
  lstat,
  mkdir,
  mkdtemp,
  readFile,
  rm,
  stat,
  writeFile,
} from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import git, { type HttpClient } from "isomorphic-git";
import gitHttp from "isomorphic-git/http/node";
import { parse } from "yaml";
import { z } from "zod";
import { apiVersionOf, KindMap } from "@/lib/k8s/kinds";
import { REVISION_ANNOTATION, isDNSLabel, isDNSSubdomain } from "@/lib/labels";
import type { Person } from "@/lib/auth/person";
import { matchesWrittenSpec } from "@/lib/policy/written-spec";
import { inOrder } from "@/lib/serial";
import { apiErrorsOf, existsError, reasonOf, staleError } from "./errors";
import { type GitAuthor, gitCredentials } from "./git-auth";
import {
  appliedClientSide,
  gitBase,
  gitOpsManager,
  gitPath,
  renderObject,
} from "./git-files";
import type {
  ApiError,
  Change,
  KubeObject,
  ObjectRef,
  Preview,
  PreviewObject,
  RefKey,
  WriteResult,
  Writer,
} from "./types";
import { commitMessage } from "./record";
import { createdObjects } from "./refs";
import {
  inNewNamespaces,
  kindInfoOf,
  previewObject,
  refKey,
  refOf,
  refsOf,
  refusalOf,
} from "./writer";

/** GitTarget is the repository of the settings. branch "" is the default branch of the remote. */
export type GitTarget = {
  url: string;
  branch: string;
  path: string;
  credentialsSecretRef: string;
};

/**
 * GitWriterOptions are the parts of the Git writer. direct runs the dry
 * runs and the directOnly changes. read returns the live object of a ref,
 * or undefined when it does not exist. http is the Git transport. The
 * default follows no redirect and gives up on a request after 30 s.
 */
export type GitWriterOptions = {
  target: GitTarget;
  direct: Writer;
  read: (ref: ObjectRef) => Promise<KubeObject | undefined>;
  http?: HttpClient;
};

const REQUEST_TIMEOUT_MS = 30_000;

// The transport keeps the credentials on a redirect, also to http://, so
// it follows none.
const defaultHttp: HttpClient = {
  request: (request) =>
    gitHttp.request({
      ...request,
      signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
      fetchOptions: { maxRedirects: 0 },
    } as Parameters<HttpClient["request"]>[0]),
};

type Remote = {
  fs: typeof fs;
  http: HttpClient;
  dir: string;
  url: string;
  onAuth?: () => { username: string; password: string };
  onAuthFailure: () => { cancel: true };
};

/**
 * gitWriter returns the writer of Git mode. A directOnly change goes to
 * direct. Any other change becomes one commit on the branch of target,
 * with the message of commitMessage, and the result carries the commit, the
 * revision and the file of each applied object, and the file of each
 * deleted object. A change whose files are already in the repository makes
 * no commit and returns the head commit.
 *
 * apply makes no commit when the fleet manager does not write a ref, a
 * Secret is in the change (Invalid), an object with a precondition changed or
 * was deleted in the cluster (Stale) or has a file that GitOps has not applied
 * yet (Conflict), an object to delete with a UID or a generation is gone from
 * the cluster or has another one there (Stale), an object to delete with a
 * generation has a file that GitOps has not applied yet (Conflict), an object
 * of create exists in the cluster or has a file in the repository (Stale), or
 * the dry run against the cluster fails. The dry run skips an ExternalSecret
 * and an object in a namespace that the same change creates. The preview shows
 * them as rendered. The dry run of an object that GitOps applied with
 * server-side apply, or of a custom resource that GitOps applied with
 * client-side apply, drops each field of GitOps that the change leaves out,
 * except the revision annotation. Any other object is dry-run as the app. A
 * delete of an object without a file, and a file behind a symbolic link of the
 * repository, are Invalid, in the preview too for an object to delete. A name
 * whose file name has more than 255 bytes is Invalid, in the preview too. The
 * UID is checked only before the push: GitOps later deletes the object of that
 * name, whatever its UID. A change with takeOver or remove and without
 * directOnly is Invalid in the preview and in apply: GitOps applies the file
 * under its own field manager, so a take-over by the fleet manager has no
 * meaning there. A preview has no ownership.
 *
 * When another push lands first, apply fetches and commits again on top
 * of it once. It fails with Conflict when that push changed a file of the
 * change, or when the branch moved again. The credentials of
 * target.credentialsSecretRef are a username and token, or GitHub App
 * keys, as gitCredentials reads them. They go only to an https://
 * address. The JWT of App keys goes only to api.github.com for a
 * github.com repository, or to the enterpriseHost of the keys for a
 * repository on that host. With App keys, the author of a commit is the
 * bot of the App, or GIT_AUTHOR when GitHub does not give the bot.
 * Otherwise it is GIT_AUTHOR. No error holds a credential or the text of
 * a Git server answer. Changes to one repository and branch run one after
 * the other in this server process.
 */
export function gitWriter(options: GitWriterOptions): Writer {
  const { target, direct, read } = options;
  const http = options.http ?? defaultHttp;

  const preview = async (change: Change): Promise<Preview> => {
    if (change.directOnly) {
      const { objects, errors, blocked } = await direct.preview(change);
      return { objects, errors, ...(blocked ? { blocked } : {}) };
    }
    const refusals = [
      ...takeOverRefusalsOf(change),
      ...refsOf(change).flatMap(gitRefusalOf),
    ];
    if (refusals.length > 0) return { objects: [], errors: refusals };
    const skipped = await notDryRun(change);
    const deletes = change.delete ?? [];
    const { apply, previewManagers, previewMergePatches, errors } =
      await asGitOps(
        change,
        change.apply.filter((o) => !skipped.has(o)),
      );
    // force: GitOps applies the objects under its own field manager, so a
    // dry run without force fails on each field that GitOps set.
    const checked: Change = {
      ...change,
      force: true,
      apply,
      previewManagers,
      previewMergePatches,
      delete: deletes.filter((r) => r.kind !== "ExternalSecret"),
    };
    const result =
      checked.apply.length + checked.delete!.length > 0
        ? await direct.preview(checked)
        : { objects: [], errors: [] };
    const shown: PreviewObject[] = [...skipped].map((o) =>
      previewObject(refOf(o), undefined, o),
    );
    for (const ref of deletes) {
      if (ref.kind !== "ExternalSecret") continue;
      shown.push(previewObject(ref, await read(ref), undefined));
    }
    return {
      objects: [...result.objects, ...shown],
      errors: [...errors, ...result.errors],
    };
  };

  // notDryRun returns the objects that the API server cannot dry-run: an
  // ExternalSecret, which the app may not write, and an object in a
  // namespace that only this change creates.
  const notDryRun = async (change: Change): Promise<Set<KubeObject>> =>
    new Set([
      ...change.apply.filter((o) => o.kind === "ExternalSecret"),
      ...(await inNewNamespaces(change.apply, read)),
    ]);

  // asGitOps marks each object that GitOps applied with server-side apply,
  // and each custom resource that GitOps applied with client-side apply, so
  // that the dry run removes the fields of GitOps that the file leaves out.
  const asGitOps = async (
    change: Change,
    objects: KubeObject[],
  ): Promise<{
    apply: KubeObject[];
    previewManagers: Record<RefKey, string>;
    previewMergePatches: RefKey[];
    errors: ApiError[];
  }> => {
    const previewManagers: Record<RefKey, string> = {};
    const previewMergePatches: RefKey[] = [];
    const apply: KubeObject[] = [];
    const errors: ApiError[] = [];
    for (const object of objects) {
      const ref = refOf(object);
      let live: KubeObject | undefined;
      try {
        live = await read(ref);
      } catch (error) {
        const precondition = change.preconditions?.[refKey(ref)];
        errors.push(...apiErrorsOf(error, ref, precondition !== undefined));
        continue;
      }
      const manager = gitOpsManager(live);
      if (manager !== undefined) {
        previewManagers[refKey(ref)] = manager;
      } else if (appliedClientSide(live)) {
        previewMergePatches.push(refKey(ref));
      } else {
        apply.push(object);
        continue;
      }
      apply.push(withLiveRevision(object, live!));
    }
    return { apply, previewManagers, previewMergePatches, errors };
  };

  const staleErrors = async (change: Change): Promise<ApiError[]> => {
    const errors: ApiError[] = [];
    for (const ref of checkedRefs(change)) {
      const expected = change.preconditions?.[refKey(ref)];
      const uid = change.uids?.[refKey(ref)];
      const generation = change.generations?.[refKey(ref)];
      if (
        expected === undefined &&
        uid === undefined &&
        generation === undefined
      )
        continue;
      try {
        const object = await read(ref);
        if (
          (expected !== undefined &&
            object?.metadata.resourceVersion !== expected) ||
          (uid !== undefined && object?.metadata.uid !== uid) ||
          (generation !== undefined &&
            object?.metadata.generation !== generation)
        ) {
          errors.push(staleError(ref));
        }
      } catch (error) {
        errors.push(...apiErrorsOf(error, ref, false));
      }
    }
    return errors;
  };

  const existErrors = async (change: Change): Promise<ApiError[]> => {
    const errors: ApiError[] = [];
    for (const object of createdObjects(change)) {
      const ref = refOf(object);
      try {
        if ((await read(ref)) !== undefined) errors.push(existsError(ref));
      } catch (error) {
        errors.push(...apiErrorsOf(error, ref, false));
      }
    }
    return errors;
  };

  const apply = async (
    change: Change,
    person: Person,
  ): Promise<WriteResult> => {
    if (change.directOnly) return direct.apply(change, person);
    return inOrder(`git ${target.url} ${target.branch}`, async () => {
      const refusals = [
        ...takeOverRefusalsOf(change),
        ...refsOf(change).flatMap(gitRefusalOf),
      ];
      if (refusals.length > 0) return { ok: false, errors: refusals };
      const stale = await staleErrors(change);
      if (stale.length > 0) return { ok: false, errors: stale };
      const existing = await existErrors(change);
      if (existing.length > 0) return { ok: false, errors: existing };
      const { errors } = await preview(change);
      if (errors.length > 0) return { ok: false, errors };
      return commitChange(change, person);
    });
  };

  const commitChange = async (
    change: Change,
    person: Person,
  ): Promise<WriteResult> => {
    const base = gitBase(target.path);
    if (base === undefined) return failure(GIT_PATH_ERROR);
    const auth = await gitCredentials(target.url, target.credentialsSecretRef);
    if (!auth.ok) return failure(auth.error);

    const dir = await mkdtemp(path.join(os.tmpdir(), "fleet-git-"));
    try {
      const credentials = auth.auth;
      const remote: Remote = {
        fs,
        http,
        dir,
        url: target.url,
        ...(credentials ? { onAuth: () => credentials } : {}),
        // Without cancel, a refused token makes isomorphic-git ask again.
        onAuthFailure: () => ({ cancel: true }),
      };
      return await pushChange(remote, base, change, person, auth.author);
    } catch (error) {
      const refusal = gitErrorOf(error, target);
      // A revoked App token stays cached until it expires otherwise.
      if (refusal.code === "Forbidden") auth.forget();
      return failure(refusal);
    } finally {
      await rm(dir, { recursive: true, force: true });
    }
  };

  // The live object of a ref with a precondition or a generation passes
  // the stale check until GitOps applies a pushed save, so a second save
  // from the same read would undo the first in the repository.
  const prepareChange = async (
    dir: string,
    base: string,
    change: Change,
  ): Promise<{ errors: ApiError[]; change: Change }> => {
    const errors: ApiError[] = [];
    const metadata = new Map<RefKey, KubeObject["metadata"]>();
    for (const ref of checkedRefs(change)) {
      const expected = change.preconditions?.[refKey(ref)];
      const generation = change.generations?.[refKey(ref)];
      const uid = change.uids?.[refKey(ref)];
      if (expected === undefined && generation === undefined) continue;
      const file = gitPath(base, kindInfoOf(ref.kind)!, ref);
      const manifest = await committedObject(dir, file);
      const committed = (
        manifest?.metadata?.annotations as Record<string, string> | undefined
      )?.[REVISION_ANNOTATION];
      try {
        // GitOps can apply an earlier save during the clone.
        const object = await read(ref);
        if (
          object === undefined ||
          (expected !== undefined &&
            object.metadata.resourceVersion !== expected) ||
          (generation !== undefined &&
            object.metadata.generation !== generation) ||
          (uid !== undefined && object.metadata.uid !== uid)
        ) {
          errors.push(staleError(ref));
          continue;
        }
        const annotations = object.metadata.annotations as
          Record<string, string> | undefined;
        const live = annotations?.[REVISION_ANNOTATION];
        if (
          (ref.kind === "CamundaManagementRelease" ||
            ref.kind === "CamundaManagementClusterClaim") &&
          manifest !== undefined
        ) {
          // A manual edit can leave the revision annotation unchanged.
          if (
            manifest.apiVersion !== ref.apiVersion ||
            manifest.kind !== ref.kind ||
            manifest.metadata?.name !== ref.name ||
            manifest.metadata?.namespace !== ref.namespace ||
            !matchesWrittenSpec(ref.kind, object.spec, manifest.spec)
          ) {
            errors.push({
              code: "Conflict",
              message: `${file} in ${target.url} differs from the live ${ref.kind} ${ref.name}. Wait for GitOps to apply it or correct the file, then open the page again.`,
              ref,
            });
            continue;
          }
          // Plane and release edits change only the spec. Preserve labels
          // and annotations that GitOps has not applied yet.
          metadata.set(refKey(ref), manifest.metadata);
        }
        if (committed === undefined) {
          // GitOps applied the object from a file that the branch no longer
          // holds, so a write would undo a pushed delete.
          if (
            live !== undefined &&
            (appliedRef(change, ref) ||
              ref.kind === "CamundaManagementRelease") &&
            !(await exists(path.join(dir, file)))
          )
            errors.push({
              code: "Conflict",
              message: `${target.url} holds a delete of the ${ref.kind} ${ref.name} that GitOps has not applied yet. Wait until GitOps applies it. To keep the ${ref.kind}, restore ${file} in the repository.`,
              ref,
            });
          continue;
        }
        if (live === committed) continue;
        errors.push({
          code: "Conflict",
          message: `${file} in ${target.url} holds a save that GitOps has not applied yet. Wait until GitOps applies it, then open the page again. If GitOps cannot apply it, correct or revert ${file} in the repository.`,
          ref,
        });
      } catch (error) {
        errors.push(...apiErrorsOf(error, ref, false));
      }
    }
    const apply = change.apply.map((object) => {
      const existing = metadata.get(refKey(refOf(object)));
      return existing ? { ...object, metadata: existing } : object;
    });
    return { errors, change: { ...change, apply } };
  };

  // A file of create can be in the repository while GitOps has not applied
  // it yet, so the object is not in the cluster.
  const takenErrors = async (
    dir: string,
    base: string,
    change: Change,
  ): Promise<ApiError[]> => {
    const errors: ApiError[] = [];
    for (const object of createdObjects(change)) {
      const ref = refOf(object);
      const file = gitPath(base, kindInfoOf(ref.kind)!, ref);
      // writeFiles refuses a file behind a link.
      if (await throughLink(dir, file)) continue;
      if (!(await exists(path.join(dir, file)))) continue;
      errors.push({
        code: "Stale",
        message: `${file} in ${target.url} already holds the ${ref.kind} ${ref.name}. Pick another name.`,
        ref,
      });
    }
    return errors;
  };

  const pushChange = async (
    remote: Remote,
    base: string,
    change: Change,
    person: Person,
    author: GitAuthor,
  ): Promise<WriteResult> => {
    const { dir } = remote;
    await git.clone({
      ...remote,
      depth: 1,
      singleBranch: true,
      ...(target.branch ? { ref: target.branch } : {}),
    });
    // A tag in git.branch clones to a detached HEAD, and a push of the tag
    // would not publish the commit.
    const branch = await git.currentBranch({ fs, dir });
    if (branch === undefined) {
      return failure({
        code: "Unavailable",
        message: `${target.url} has no branch ${target.branch}.`,
      });
    }
    const cloned = await git.resolveRef({ fs, dir, ref: "HEAD" });
    const prepared = await prepareChange(dir, base, change);
    if (prepared.errors.length > 0) return failure(...prepared.errors);
    const taken = await takenErrors(dir, base, change);
    if (taken.length > 0) return failure(...taken);

    const written = await writeFiles(dir, base, prepared.change);
    if (!written.ok) return failure(...written.errors);
    const { revisions, paths, deleted, files } = written;
    if (!(await changed(dir, files))) {
      return {
        ok: true,
        mode: "git",
        commit: cloned,
        revisions,
        paths,
        deleted,
      };
    }
    const commitAndPush = async () => {
      const commit = await git.commit({
        fs,
        dir,
        message: commitMessage(change.intent, person),
        author,
      });
      await git.push({ ...remote, ref: branch });
      return commit;
    };

    try {
      const commit = await commitAndPush();
      return { ok: true, mode: "git", commit, revisions, paths, deleted };
    } catch (error) {
      if (!isRejected(error)) throw error;
    }

    await git.fetch({ ...remote, ref: branch, depth: 1, singleBranch: true });
    const fetched = await git.resolveRef({
      fs,
      dir,
      ref: `refs/remotes/origin/${branch}`,
    });
    // The branch did not move, so the server refused the push itself, as a
    // protected branch does.
    if (fetched === cloned) {
      return failure({
        code: "Unavailable",
        message: `${target.url} refused the push to the branch ${branch}.`,
      });
    }
    for (const ref of checkedRefs(change)) {
      const file = gitPath(base, kindInfoOf(ref.kind)!, ref);
      if (
        (await blobOf(dir, cloned, file)) !== (await blobOf(dir, fetched, file))
      ) {
        return failure({
          code: "Conflict",
          message: `Someone changed ${file} in ${target.url} since the fleet manager read it. Open the page again.`,
        });
      }
    }
    await git.writeRef({
      fs,
      dir,
      ref: `refs/heads/${branch}`,
      value: fetched,
      force: true,
    });
    await git.checkout({ fs, dir, ref: branch, force: true });
    const again = await writeFiles(dir, base, prepared.change);
    if (!again.ok) return failure(...again.errors);
    try {
      const commit = await commitAndPush();
      return { ok: true, mode: "git", commit, revisions, paths, deleted };
    } catch (error) {
      if (!isRejected(error)) throw error;
      return failure({
        code: "Conflict",
        message: `${target.url} changed again while the fleet manager pushed. Save again.`,
      });
    }
  };

  // fileErrors refuses each of refs that has no file on the branch, or a
  // file behind a link, as the commit of its delete would.
  const fileErrors = async (
    refs: readonly ObjectRef[],
  ): Promise<ApiError[]> => {
    const base = gitBase(target.path);
    if (base === undefined) return [GIT_PATH_ERROR];
    const auth = await gitCredentials(target.url, target.credentialsSecretRef);
    if (!auth.ok) return [auth.error];
    const dir = await mkdtemp(path.join(os.tmpdir(), "fleet-git-"));
    try {
      const credentials = auth.auth;
      await git.clone({
        fs,
        http,
        dir,
        url: target.url,
        ...(credentials ? { onAuth: () => credentials } : {}),
        onAuthFailure: () => ({ cancel: true }),
        depth: 1,
        singleBranch: true,
        ...(target.branch ? { ref: target.branch } : {}),
      });
      const errors = await releaseDeleteErrors(dir, base, refs);
      for (const ref of refs) {
        const file = gitPath(base, kindInfoOf(ref.kind)!, ref);
        if (await throughLink(dir, file)) errors.push(linkError(file, ref));
        else if (!(await exists(path.join(dir, file))))
          errors.push(noFileError(file, ref));
      }
      return errors;
    } catch (error) {
      const refusal = gitErrorOf(error, target);
      if (refusal.code === "Forbidden") auth.forget();
      return [refusal];
    } finally {
      await rm(dir, { recursive: true, force: true });
    }
  };

  const previewWithFiles = async (change: Change): Promise<Preview> => {
    const result = await preview(change);
    const deletes = change.delete ?? [];
    if (change.directOnly || deletes.length === 0 || result.errors.length > 0)
      return result;
    return { ...result, errors: await fileErrors(deletes) };
  };

  return { mode: "git", preview: previewWithFiles, apply };
}

type Written =
  | {
      ok: true;
      revisions: Record<RefKey, string>;
      paths: Record<RefKey, string>;
      deleted: Record<RefKey, string>;
      files: string[];
    }
  | { ok: false; errors: ApiError[] };

// writeFiles writes and stages the files of change in the clone at dir.
async function writeFiles(
  dir: string,
  base: string,
  change: Change,
): Promise<Written> {
  const revisions: Record<RefKey, string> = {};
  const paths: Record<RefKey, string> = {};
  const deleted: Record<RefKey, string> = {};
  const files: string[] = [];
  const errors = await releaseDeleteErrors(dir, base, change.delete ?? []);
  if (errors.length) return { ok: false, errors };
  for (const object of change.apply) {
    const ref = refOf(object);
    const file = gitPath(base, kindInfoOf(ref.kind)!, ref);
    const { text, revision } = renderObject(object);
    if (await throughLink(dir, file)) {
      errors.push(linkError(file, ref));
      continue;
    }
    await mkdir(path.dirname(path.join(dir, file)), { recursive: true });
    await writeFile(path.join(dir, file), text);
    await git.add({ fs, dir, filepath: file });
    revisions[refKey(ref)] = revision;
    paths[refKey(ref)] = file;
    files.push(file);
  }
  for (const ref of change.delete ?? []) {
    const file = gitPath(base, kindInfoOf(ref.kind)!, ref);
    if (await throughLink(dir, file)) {
      errors.push(linkError(file, ref));
      continue;
    }
    if (!(await exists(path.join(dir, file)))) {
      errors.push(noFileError(file, ref));
      continue;
    }
    await rm(path.join(dir, file));
    await git.remove({ fs, dir, filepath: file });
    delete revisions[refKey(ref)];
    delete paths[refKey(ref)];
    deleted[refKey(ref)] = file;
    files.push(file);
  }
  if (errors.length > 0) return { ok: false, errors };
  return { ok: true, revisions, paths, deleted, files };
}

const releaseConsumers = [
  "Environment",
  "CamundaManagementClusterClaim",
  "CamundaManagementCluster",
  "DatabaseServer",
] as const;
const consumerSpec = z.object({
  releaseRef: z.string().nullish(),
  managementReleaseRef: z.string().nullish(),
  managementReleases: z
    .object({
      default: z.string().nullish(),
      allowed: z.array(z.string()).nullish(),
    })
    .nullish(),
});

// Git can hold references that the live lists do not show until GitOps applies them.
async function releaseDeleteErrors(
  dir: string,
  base: string,
  refs: readonly ObjectRef[],
): Promise<ApiError[]> {
  const releases = refs.filter(
    (ref) => ref.kind === "CamundaManagementRelease",
  );
  if (!releases.length) return [];
  const prefix = base ? base + "/" : "";
  for (const file of await git.listFiles({ fs, dir })) {
    if (!file.startsWith(prefix) || !file.endsWith(".yaml")) continue;
    const parts = file.slice(prefix.length).split("/");
    if (parts.length !== 3) continue;
    const kind = releaseConsumers.find((k) => KindMap[k].plural === parts[1]);
    if (!kind) continue;
    try {
      if (await throughLink(dir, file)) return [linkError(file, releases[0])];
      const object = parse(await readFile(path.join(dir, file), "utf8"));
      if (object?.kind !== kind) throw new Error("Unexpected kind");
      const spec = consumerSpec.parse(object.spec);
      const ref = releases.find(({ name }) => {
        switch (kind) {
          case "Environment":
            return (
              spec.managementReleases?.default === name ||
              spec.managementReleases?.allowed?.includes(name)
            );
          case "DatabaseServer":
            return spec.managementReleaseRef === name;
          default:
            return spec.releaseRef === name;
        }
      });
      if (ref)
        return [
          {
            code: "Conflict",
            message: `${file} still references management release ${ref.name}. Remove the reference before deleting the release.`,
            ref,
          },
        ];
    } catch {
      return [
        {
          code: "Unavailable",
          message: `Could not check management release references in ${file}.`,
          ref: releases[0],
        },
      ];
    }
  }
  return [];
}

// An absent file leaves room for a release managed outside Git. An unreadable
// file cannot confirm a rollout target, even if neither side has a revision.
async function committedObject(
  dir: string,
  file: string,
): Promise<Partial<KubeObject> | undefined> {
  if (await throughLink(dir, file)) return {};
  try {
    return parse(await readFile(path.join(dir, file), "utf8")) ?? {};
  } catch (error) {
    return (error as NodeJS.ErrnoException).code === "ENOENT" ? undefined : {};
  }
}

// changed reports whether a file of files differs from the head commit.
async function changed(dir: string, files: string[]): Promise<boolean> {
  const rows = await git.statusMatrix({ fs, dir, filepaths: files });
  return rows.some(
    ([, head, workdir, stage]) => !(head === 1 && workdir === 1 && stage === 1),
  );
}

async function blobOf(
  dir: string,
  commit: string,
  file: string,
): Promise<string | undefined> {
  try {
    return (await git.readBlob({ fs, dir, oid: commit, filepath: file })).oid;
  } catch (error) {
    if ((error as { code?: string }).code === "NotFoundError") return undefined;
    throw error;
  }
}

// A symbolic link in the repository can point out of the clone, and a
// write through it would change a file of the app server.
async function throughLink(dir: string, file: string): Promise<boolean> {
  let current = dir;
  for (const segment of file.split("/")) {
    current = path.join(current, segment);
    try {
      if ((await lstat(current)).isSymbolicLink()) return true;
    } catch {
      return false;
    }
  }
  return false;
}

function linkError(file: string, ref: ObjectRef): ApiError {
  return {
    code: "Invalid",
    message: `${file} is behind a symbolic link in the repository. The fleet manager does not write through a link.`,
    ref,
  };
}

async function exists(file: string): Promise<boolean> {
  try {
    await stat(file);
    return true;
  } catch {
    return false;
  }
}

// A push is rejected when the branch moved since the clone: isomorphic-git
// finds it before it sends the pack, or the server refuses the update.
function isRejected(error: unknown): boolean {
  const code = (error as { code?: string }).code;
  return code === "PushRejectedError" || code === "GitPushError";
}

// A plane move writes only claims, but a pending edit to its target can change
// the versions that GitOps applies after the move.
function checkedRefs(change: Change): ObjectRef[] {
  const refs = refsOf(change);
  if (
    !refs.length ||
    !refs.every((r) => r.kind === "CamundaManagementClusterClaim")
  )
    return refs;
  const kind = "CamundaManagementRelease";
  const prefix = kind + "//";
  for (const key of Object.keys(change.preconditions ?? {})) {
    if (!key.startsWith(prefix)) continue;
    const name = key.slice(prefix.length);
    if (isDNSSubdomain(name))
      refs.push({ kind, apiVersion: apiVersionOf(KindMap[kind]), name });
  }
  return refs;
}

// takeOverRefusalsOf refuses each object of a take-over list of change.
function takeOverRefusalsOf(change: Change): ApiError[] {
  const keys = new Set([
    ...Object.keys(change.takeOver ?? {}),
    ...Object.keys(change.remove ?? {}),
  ]);
  if (keys.size === 0) return [];
  const listed = change.apply.map(refOf).filter((r) => keys.has(refKey(r)));
  const refs: (ObjectRef | undefined)[] =
    listed.length > 0 ? listed : [undefined];
  return refs.map((ref) => ({
    code: "Invalid",
    message: "A take-over is for direct mode.",
    ...(ref === undefined ? {} : { ref }),
  }));
}

// Linux and most other file systems refuse a file name of more than 255
// bytes, so the clone cannot hold such a file.
const FILE_NAME_MAX_BYTES = 255;

function gitRefusalOf(ref: ObjectRef): ApiError[] {
  const refusals = refusalOf(ref);
  if (refusals.length > 0) return refusals;
  // The name and the namespace are segments of the file path, and the dry
  // run that would refuse such a name skips some objects. A namespace such
  // as .git would put the file inside the Git folder.
  const nameOK = ref.kind === "Namespace" ? isDNSLabel : isDNSSubdomain;
  if (
    !nameOK(ref.name) ||
    (ref.namespace !== undefined && !isDNSLabel(ref.namespace))
  ) {
    return [
      {
        code: "Invalid",
        message: `The name or the namespace of the ${ref.kind} is not a valid name.`,
        ref,
      },
    ];
  }
  const file = path.posix.basename(gitPath("", kindInfoOf(ref.kind)!, ref));
  const bytes = Buffer.byteLength(file);
  if (bytes > FILE_NAME_MAX_BYTES) {
    return [
      {
        code: "Invalid",
        message: `The name of the ${ref.kind} ${ref.name} is too long for a file in the Git repository. Its file name has ${bytes} bytes. The limit is ${FILE_NAME_MAX_BYTES} bytes.`,
        ref,
      },
    ];
  }
  if (ref.kind !== "Secret") return refusals;
  return [
    {
      code: "Invalid",
      message: "A Secret never goes to Git.",
      ref,
    },
  ];
}

function gitErrorOf(error: unknown, target: GitTarget): ApiError {
  const status = (error as { data?: { statusCode?: number } }).data?.statusCode;
  const code = (error as { code?: string }).code;
  if (code === "UserCanceledError" || status === 401 || status === 403) {
    return {
      code: "Forbidden",
      message: `${target.url} refused the credentials.`,
    };
  }
  if (nameTooLong(error)) {
    return {
      code: "Invalid",
      message: `A file name in ${target.url} is too long for the file system of the fleet manager. The fleet manager committed nothing.`,
    };
  }
  if (code === "NotFoundError" && target.branch) {
    return {
      code: "Unavailable",
      message: `${target.url} has no branch ${target.branch}.`,
    };
  }
  return {
    code: "Unavailable",
    message: `Could not reach ${target.url}: ${reasonOf(error)}`,
  };
}

// A clone gives the error of a file that it cannot write inside a
// MultipleGitError.
function nameTooLong(error: unknown): boolean {
  const { code, errors } = error as { code?: string; errors?: unknown[] };
  return code === "ENAMETOOLONG" || (errors ?? []).some(nameTooLong);
}

function appliedRef(change: Change, ref: ObjectRef): boolean {
  return change.apply.some((o) => refKey(refOf(o)) === refKey(ref));
}

function noFileError(file: string, ref: ObjectRef): ApiError {
  return {
    code: "Invalid",
    message: `${file} is not in the repository. GitOps does not manage ${ref.kind} ${ref.name}.`,
    ref,
  };
}

const GIT_PATH_ERROR: ApiError = {
  code: "Invalid",
  path: "git.path",
  message: "git.path must be a folder inside the repository.",
};

function failure(...errors: ApiError[]): WriteResult {
  return { ok: false, errors };
}

// The file carries the revision annotation, so the dry run must not remove
// it.
function withLiveRevision(object: KubeObject, live: KubeObject): KubeObject {
  const revision = (
    live.metadata.annotations as Record<string, string> | undefined
  )?.[REVISION_ANNOTATION];
  if (revision === undefined) return object;
  const annotations = (object.metadata.annotations ?? {}) as Record<
    string,
    string
  >;
  return {
    ...object,
    metadata: {
      ...object.metadata,
      annotations: { ...annotations, [REVISION_ANNOTATION]: revision },
    },
  };
}
