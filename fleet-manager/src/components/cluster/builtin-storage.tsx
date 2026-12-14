import Link from "next/link";
import { ConditionList } from "@/components/fleet/condition-list";
import { NotRead } from "@/components/fleet/not-read";
import { ConditionBadge } from "@/components/setup/plugins/condition-badge";
import { LINK } from "@/components/setup/plugins/tab-parts";
import { classHref } from "@/lib/databaseservers/class-view";
import {
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Term, Terms } from "./claim-tab";
import { DetailSection } from "./detail-section";
import { type BuiltinStorage as Storage, storageFacts } from "./requests";

const NOT_REPORTED = "Not reported yet";

const CLASS_KINDS = {
  SearchServer: "SearchServerClass",
  DatabaseServer: "DatabaseServerClass",
} as const;

/**
 * BuiltinStorage shows the ElasticsearchCluster, SearchServer, or
 * DatabaseServer of a request of built-in storage, with what its status
 * holds. For an ElasticsearchCluster: the version, the snapshot repository,
 * and the volumes. For a SearchServer: its class with the state of the
 * class, the version, the snapshot repository, the fields that the class
 * does not use, and the volumes. For a DatabaseServer: its class with the
 * state of the class, the version, the earliest restore point, the
 * recovery, the fields that the class does not use, and the PostgreSQL
 * parameters that the server runs, from status.parameters, with a note that
 * a change can restart the instances. Then the conditions, which for a
 * DatabaseServer hold ParametersReady. A field that the status does not
 * hold says "Not reported yet". unread holds the kinds that the page could
 * not read or that are out of date: while it holds the kind of storage, the
 * box names that kind, and for an object that it has, it shows the
 * conditions as Not known, gives Not known in place of "Not reported yet",
 * and says nothing of missing volumes. While it holds the class kind of the
 * server, SearchServerClass or DatabaseServerClass, the state of the class
 * is Not known. Only the class of a DatabaseServer links to its page. An
 * object that is not in the namespace shows nothing, unless its kind is
 * unread. now is the time that the ages count to.
 */
export function BuiltinStorage({
  storage,
  unread,
  now,
}: {
  storage: Storage;
  unread: readonly string[];
  now: string;
}) {
  const kindUnread = unread.includes(storage.kind);
  if (!storage.object && !kindUnread) return null;
  const facts = storage.object && storageFacts(storage);
  // A list that is not current cannot say that a field is missing.
  const missing = kindUnread ? "Not known" : NOT_REPORTED;
  return (
    <DetailSection title={storage.kind} note={storage.name} region>
      {kindUnread && <NotRead kinds={[storage.kind]} />}
      {facts && (
        <>
          {facts.errors.map((error) => (
            <p key={error} className="text-sm text-bad">
              {error}
            </p>
          ))}
          <Terms>
            {facts.serverClass && (
              <Term label="Class">
                {storage.kind === "DatabaseServer" && storage.serverClass ? (
                  <Link
                    href={classHref(facts.serverClass.name)}
                    className={LINK}
                  >
                    {facts.serverClass.name}
                  </Link>
                ) : (
                  facts.serverClass.name
                )}
                {storage.kind !== "ElasticsearchCluster" &&
                unread.includes(CLASS_KINDS[storage.kind]) ? (
                  <span className="block text-xs text-muted">Not known</span>
                ) : (
                  !facts.serverClass.state.accepted && (
                    <span className="block text-xs text-warn">
                      {facts.serverClass.state.text}
                    </span>
                  )
                )}
              </Term>
            )}
            <Term label="Version">{facts.version ?? missing}</Term>
            {storage.kind === "DatabaseServer" ? (
              <>
                <Term label="Earliest restore point">
                  {facts.reachableFrom ?? missing}
                </Term>
                <Term label="Recovery request">
                  {facts.recovery?.requestID ?? missing}
                </Term>
                {facts.recovery?.targetTime && (
                  <Term label="Recovery target">
                    {facts.recovery.targetTime}
                  </Term>
                )}
                {facts.recovery?.startedAt && (
                  <Term label="Recovery started">
                    {facts.recovery.startedAt}
                  </Term>
                )}
              </>
            ) : (
              <Term label="Snapshot repository">
                {facts.snapshotRepository ?? missing}
              </Term>
            )}
            {facts.ignoredFields && (
              <Term label="Not used by the class">
                <ul aria-label="Fields that the class does not use">
                  {facts.ignoredFields.map((field) => (
                    <li key={field} className="font-mono text-xs">
                      spec.{field}
                    </li>
                  ))}
                </ul>
              </Term>
            )}
          </Terms>
          {facts.parameters && (
            <>
              <table
                aria-label="PostgreSQL parameters"
                className="w-full text-sm"
              >
                <TableHeader>
                  <TableRow>
                    <TableHead>PostgreSQL parameter</TableHead>
                    <TableHead>Value</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {facts.parameters.map((parameter) => (
                    <TableRow key={parameter.name}>
                      <TableCell className="font-mono text-xs whitespace-normal wrap-anywhere">
                        {parameter.name}
                      </TableCell>
                      <TableCell className="whitespace-normal wrap-anywhere">
                        {parameter.value}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </table>
              <p className="text-sm text-muted">
                A change of some parameters restarts the instances of the
                server. A server with one instance is down during the restart.
              </p>
            </>
          )}
          {storage.kind === "DatabaseServer" ? null : facts.volumes.length >
            0 ? (
            <table aria-label="Volumes" className="w-full text-sm">
              <TableHeader>
                <TableRow>
                  <TableHead>Volume</TableHead>
                  <TableHead>Capacity</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {facts.volumes.map((volume, i) =>
                  "error" in volume ? (
                    <TableRow key={i}>
                      <TableCell colSpan={2} className="whitespace-normal">
                        <span className="text-bad">{volume.error}</span>
                      </TableCell>
                    </TableRow>
                  ) : (
                    <TableRow key={volume.name}>
                      <TableCell className="font-mono text-xs whitespace-normal wrap-anywhere">
                        {volume.name}
                      </TableCell>
                      <TableCell>{volume.capacity}</TableCell>
                    </TableRow>
                  ),
                )}
              </TableBody>
            </table>
          ) : (
            !kindUnread && (
              <p className="text-sm text-muted">No volumes reported yet</p>
            )
          )}
          {kindUnread ? (
            <span className="flex flex-wrap gap-1.5">
              <ConditionBadge type="Ready" unknown />
            </span>
          ) : (
            <ConditionList
              label={`${storage.name} conditions`}
              conditions={facts.conditions}
              now={now}
            />
          )}
        </>
      )}
    </DetailSection>
  );
}
