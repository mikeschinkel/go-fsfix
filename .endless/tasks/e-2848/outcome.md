Replaced the Test and Release workflows with go-goutil's, adapted for go-fsfix. The release is dispatched after the land, as v0.3.0 of the root module, with this description:

Requires go-dt v0.9.1 and Go 1.27. go-fsfix's own declarations do not change, but its methods accept and return go-dt types, so check your own go-dt calls when you upgrade.

go-fsfix v0.2.2 required go-dt v0.2.5 and does not compile with go-dt v0.4.0 or later. Upgrading to this release moves your build to go-dt v0.9.1, past breaking changes in go-dt v0.3.0, v0.4.0, v0.5.0, v0.6.0 and v0.9.0. The [go-dt v0.9.0 release notes](https://github.com/mikeschinkel/go-dt/releases/tag/v0.9.0) list that release's changes and their replacements. If you already use go-dt v0.9.0 or later, this upgrade needs no code changes.
