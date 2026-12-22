# Changelog

Wiretap's server has [its own](https://github.com/axvilab/wiretap/blob/master/CHANGELOG.md).

## 0.2.2 - 2026-12-22

- The module has its own repository and a new path: `github.com/axvilab/wiretap-laravel-go`, in place of
  `github.com/axvilab/wiretap/go/wiretap-laravel`. The package is still called `wiretap`, so only the import and `go get` change.

## 0.2.1 - 2026-12-22

No changes in the module.

## 0.2.0 - 2026-12-22

- Requests, queries with the place that ran them, transactions, exceptions, validation errors, jobs, commands, scheduled tasks, cache,
  outgoing HTTP, mail and logs, sent in format v2 from a background sender.
- `wiretap.Dump(ctx, value)` to look at a value.
- `HTTP: wiretap.HTTP` sends a `traceparent` header with outgoing requests, so the service called joins the trace.
