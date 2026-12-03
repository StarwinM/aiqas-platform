# Verification results

Each run of `make verify` (`scripts/verify.sh`) adds two files:

- `<UTC time>_<commit>.md`: the summary. It records the result, application version, Git commit, Go and PostgreSQL versions, machine, command and the outcome of each test.
- `<UTC time>_<commit>.log`: the full `go test -v` output.

Commit the result files together with the code version they describe. Earlier runs are never edited or removed. If a test fails, the failed run is kept, and the fix and the new run are added next to it.
