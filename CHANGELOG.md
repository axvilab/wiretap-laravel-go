# Changelog

Wiretap's server has [its own](https://github.com/axvilab/wiretap/blob/master/CHANGELOG.md).

## 0.2.4 - 2026-12-23

- With `WIRETAP_SAMPLE` below `1`, a request, job or command that failed is always sent. Before, the share applied to it too.

## 0.2.3 - 2026-12-23

### Security
- The text of a database error is sent without the values the database repeats in it, such as `Duplicate entry '...' for key 'users.email'` or
  `invalid input syntax for type integer: "..."`: in exceptions, failed jobs, scheduled tasks and log lines, wrapped errors included.
  Before, they were sent. The SQLSTATE, the names of tables, columns and constraints and the SQL with its placeholders stay. The message
  of a trigger or a procedure of your own becomes `***`.

If your users' data is private, look over what your Wiretap server already keeps: older traces may hold these values.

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
