# End-to-end tests

An end-to-end test uses the app the way a user does. These tests build both
services, start them as real programs, and send them HTTP requests. There is one
test for each scenario in `features/*.feature`.

## Run

You only need Go. In this folder (`tests/`):

    go test -count=1 -v ./...

`-count=1` makes Go run the tests again instead of showing an old result.

The tests use free ports, a random secret and temporary databases, so they do
not touch your own data or your `.env` file. They stop the services at the end.
If a test run crashes or is killed, `e2e-auth.exe` or `e2e-todo.exe` can be left running.

## The rate limit test

This test needs a running Valkey. Without it, the test is shown as `SKIP`, which
means the rate limit was **not** tested. To run it, give the address of Valkey.

PowerShell:

    $env:E2E_VALKEY_ADDR = "localhost:6379"
    go test -count=1 -v ./...

Git Bash:

    E2E_VALKEY_ADDR=localhost:6379 go test -count=1 -v ./...
