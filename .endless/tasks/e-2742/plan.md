# Switch go-fsfix to IsLocal and go-dt v0.9.0

go-dt v0.9.0 removes `HasDotDotPrefix`. go-fsfix calls it once, in `RootFixture.RemoveFiles` in `root_fixture.go`, to refuse to delete a directory outside the OS temp directory.

1. In `RootFixture.RemoveFiles`, replace `dt.EntryPath(rel).HasDotDotPrefix()` with `!rel.IsLocal()`. `rel` is the `dt.PathSegments` that `DirPath.Rel` returns, so it needs no conversion.
2. Require go-dt v0.9.0 in `go.mod`, `test/go.mod` and `examples/basic_usage/go.mod`, and run `go mod tidy` in each with `GOWORK=off`.
3. Add tests of `RemoveFiles` to the `test/` module. For the refusal case, create the fixture, then point the OS temp directory variable at another directory with `t.Setenv`, so the fixture's directory is no longer inside `dt.TempDir()`. Clean it up afterwards.
4. Keep Mike's README correction to the Dependencies section, copied from the main checkout.
5. With `GOWORK=off`, run vet, the tests with `-race`, and golangci-lint v2.15.0 in all three modules.

The release task that ships this one does the tagging.
