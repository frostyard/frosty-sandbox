# frosty-sandbox

A sandbox for checking [Frosty](https://github.com/bketelsen/frosty) end to end on a real repository: tasks, draft pull requests, CI, approvals, merges and rebases.

Nothing here matters. Expect pull requests from the Frosty GitHub App, and expect them to be merged, sent back or closed as part of testing.

Package `textutil` has `Reverse`, `WordCount`, `Capitalize` and `Truncate`.

`main` requires the `test` check from CI (`.github/workflows/ci.yml`) and changes through pull requests.

Run the checks locally with:

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test -race ./...
```
