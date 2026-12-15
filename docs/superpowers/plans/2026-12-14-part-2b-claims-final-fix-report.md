# Final fix wave report

Status: DONE_WITH_CONCERNS (one concern, see the end)

## Commits (on top of 67ec363b7, not pushed)

- b2b5d50ab test(pluginstartup): assert the exact default of each section (#1312)
- b72cdd99a fix(pluginstartup): describe instanceClass of search-server as a search service (#1312)
- 6ef2916c4 test(builtin): tie the name limit of search-server to the rule of the server (#1312)
- 608bf1e3e test(builtin): create a cluster for a claim on search-server (#1312)
- edce42706 fix(fleet-manager): name spec.searchServerClasses in the note of search-server (#1312)
- 8d24b4c9f chore(fleet-manager): say why a listed class without its object stays offered (#1312)
- 340974e29 chore(wrappers): use search names in the search server tests and comments (#1312)
- 09a3e1b13 test(e2e): delete the class and the settings without a wait (#1312)
- a9713fdf6 chore(fleet-manager): regenerate the page scenarios with the instanceClass text of search-server (#1312)

## Per item

1. `internal/pluginstartup/registrations_test.go` TestRegistrationsHaveOneDefaultPerSection: the
   check is now `assert.Equal` on the whole map
   `{"secondary-storage": {"search-server"}, "management-database": {"management-database-server"}}`,
   as the removed `TestEachSectionHasAtMostOneDefaultBuiltIn` on main had it with `elasticsearch`. A
   default in a third section fails it.
2. `searchserver_test.go` TestSearchServerNameLimitMatchesTheRuleOfTheServer reads
   `config/crd/bases/core.camunda.io_searchservers.yaml` and asserts that a root
   `x-kubernetes-validations` rule holds `self.metadata.name.size() <= <serverNameLimit>`.
3. `option-settings.tsx` NO_CHOICE.SearchServerClass now says: "... is refused until
   spec.searchServerClasses of the Environment names one." No test or story held the old text (see the concern).
4. `schemas.go` `sizeProperty(description, instanceClassDescription)`. Database server: the same text as
   before (TestTheDatabaseServerSchemaDoesNotChange passes). Search server: "The instance type of a
   managed search service, for example m6g.large.search." (the pattern and maxLength accept it).
   The conformance copy and 15 generated scenario YAML files follow. The scenario diff holds only that
   description (checked with a uniq count of the changed lines). `make manifests generate` and
   `make claimpolicy-fixtures` left no diff.
5. claim_test.go: new spec "creates a cluster with spec.storage.search for a claim on search-server".
   `newClaimNamespace` sets `SearchServerClasses: {choice}`, allows `search-server` in
   secondary-storage, and gives it the class-editable policy. Its doc comment now says five
   registrations and the search server class. Handler twins: TestSearchServerChecksOnlyTheSizeThatTheServerGets
   and TestSearchServerAcceptsASizeOfZero.
6. The previous copy (at 5e5c396e4) was a short "shaped" schema of the old Elasticsearch option, not an exact copy.
   Its lines were short, so lint passed it. The test meaning (parseSchema accepts a schema with the shape of a
   built-in schema) stays. The schema is now an exact copy, so the test is renamed to
   TestSchemaAcceptsTheSchemaOfTheBuiltinSearchServer. The JSON is in
   `conformance/testdata/builtin-search-server-schema.json` and is read with `os.ReadFile`. The `//nolint:lll` is gone. The root test
   TestTheConformanceCopyOfTheSearchServerSchemaMatches in `internal/pluginstartup/registrations_test.go`
   compares the file with the rendered parameters of `search-server` with JSONEq.
7. `db-port` → `search-port`. `(CL4)` removed from names.go. `require.NotNil(server.Spec.Storage)` added.
   builtins.ts: the doc comment of builtinOption is reflowed. listedItems has one comment line: "The claim policy accepts each class that
   the Environment lists, also one with no loaded object." (pkg/claimpolicy checks the class against
   spec.searchServerClasses only.) e2e AfterAll: `--wait=false` on the class and the settings deletes.

## Gates (all through the bounded lines of the rules file)

| Command | Exit | Last line |
| --- | --- | --- |
| go test ./internal/pluginstartup/... ./internal/controller/plugins/builtin/... ./pkg/wrappers/searchserver/... | 0 | ok ... pkg/wrappers/searchserver |
| go -C conformance test ./... | 0 | ok conformance 491.788s |
| go vet -tags=e2e ./test/e2e/ | 0 | (no output) |
| make lint | 0 | 0 issues. |
| make manifests generate | 0 | git status clean |
| make claimpolicy-fixtures | 0 | git status clean |
| make fleet-scenarios | 0 | 15 scenario YAML changed, only the instanceClass description, committed a9713fdf6 |
| make fleet-lint | 0 | Types generated successfully |
| make fleet-test | 0 | 534 files, 9656 tests passed |
| make fleet-scenarios-test (wrapper, no --memory: no row) | 0 | 69 passed (5.8m) |

There were no wrapper waits. Each run started at once. No background shell is still running. The tree is clean.

## Concern

The SearchServerClass note in option-settings.tsx never renders. `settings.ts` (line ~176) sets
`choiceKind` only for ElasticsearchClusterPreset and DatabaseServerClass. So no test can show the
note until the editor gives the class parameter of search-server a choiceKind. I changed only the
text, as the item asks. I did not widen the editor, because a choiceKind for SearchServerClass also
turns the class field into a select from spec.searchServerClasses. That is a behavior change outside
this item.
