/**
 * AccessSection shows how to open the app: the address externalUrl of an app
 * with login, or the kubectl port-forward command. Without serviceName, the
 * command names a placeholder for the Service.
 */
export function AccessSection({
  namespace,
  serviceName,
  externalUrl,
}: {
  namespace: string;
  serviceName?: string;
  externalUrl?: string;
}) {
  if (externalUrl)
    return (
      <p className="text-sm [overflow-wrap:anywhere]">
        People open the fleet manager at{" "}
        <a
          href={externalUrl}
          className="text-info underline underline-offset-2"
        >
          {externalUrl}
        </a>{" "}
        and sign in there.
      </p>
    );
  const service = serviceName ?? "<fleet manager Service>";
  return (
    <div className="space-y-2 text-sm">
      <pre className="rounded-md bg-panel-2 px-3 py-2 whitespace-pre-wrap [overflow-wrap:anywhere]">
        <code className="font-mono text-xs text-text">
          {`kubectl -n ${namespace} port-forward service/${service} 3000:3000`}
        </code>
      </pre>
      <p className="text-muted">Then open http://localhost:3000.</p>
    </div>
  );
}
