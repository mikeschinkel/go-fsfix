## Objective

Switch go-fsfix off go-dt's removed `HasDotDotPrefix` and tag a go-fsfix release that requires go-dt v0.9.0, so gomion's test modules can require go-fsfix by published version.

## What a session needs to start

- go-dt v0.9.0 (E-2740) removes `HasDotDotPrefix` from every filesystem path type and adds `IsLocal()`, which calls `filepath.IsLocal`.
- go-fsfix main's `root_fixture.go` calls `dt.EntryPath(rel).HasDotDotPrefix()` on the result of `DirPath.Rel`; the replacement is `!rel.IsLocal()`.
- go-fsfix main is 119 commits ahead of its last tag, v0.2.2, and requires go-dt v0.3.3. Mike, 2026-12-04: agreed that this release ships all of that unreleased work, not just this fix.
- gomion (E-2678) is moving to require go-pkgs by published version; four of its test modules need go-fsfix.

## Success criteria

- A go-fsfix tag exists on origin that requires go-dt v0.9.0 or later and passes `GOWORK=off go vet ./...`.
