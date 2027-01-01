# Release go-fsfix v0.3.0

Tags go-fsfix's root module v0.3.0 from main. It ships E-2742 and everything unreleased since v0.2.2. It waits for E-2472, so the generated Release workflow runs every test before it tags.

## Steps

1. On main, with E-2742 and E-2472 landed, run vet, the tests with `-race` and golangci-lint v2.15.0 in each module with `GOWORK=off`.
2. Check the release description below against the diff from v0.2.2, and show it to Mike.
3. Mike pushes main and dispatches the Release workflow, because agent sessions cannot dispatch Actions. The session gives him the exact command for the inputs the generated workflow declares, then watches the run.
4. Confirm the tag on origin, that the module proxy serves it, and that the tagged commit passes vet.
5. Read the Release run's annotations and report the result to E-2472, whose post-land item needs it.

## Release description (draft)

Requires go-dt v0.9.0 and Go 1.27. go-fsfix's own declarations do not change, but its methods accept and return go-dt types, and go-dt v0.9.0 breaks its public API. Upgrading go-fsfix moves your build to go-dt v0.9.0, so check your own go-dt calls against the go-dt v0.9.0 release notes.
