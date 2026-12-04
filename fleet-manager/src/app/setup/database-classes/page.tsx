import { DataTable } from "@/components/fleet/data-table";
import { byCodeUnit } from "@/lib/policy";
import { loadDatabaseClasses } from "./load";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function DatabaseClassesPage() {
  const { classes, readErrors } = await loadDatabaseClasses();
  const rows = classes
    .map((cls) => ({
      name: cls.metadata.name ?? "",
      controller: cls.spec.controller,
    }))
    .sort((a, b) => byCodeUnit(a.name, b.name));
  return (
    <div className="flex flex-col gap-6">
      <h1 className="font-heading text-3xl font-bold tracking-[-0.02em]">
        Database classes
      </h1>
      {readErrors.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      <DataTable
        label="Database classes"
        toolbar={false}
        emptyText={readErrors.length > 0 ? "" : "No database class yet."}
        columns={[
          { key: "name", label: "Name" },
          { key: "controller", label: "Controller" },
        ]}
        rows={rows.map((row) => ({
          id: row.name,
          label: row.name,
          cells: { name: row.name, controller: row.controller },
        }))}
      />
    </div>
  );
}
