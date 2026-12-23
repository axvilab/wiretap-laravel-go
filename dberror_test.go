package wiretap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"
)

func TestValuesLeaveADatabaseErrorAndNamesStay(t *testing.T) {
	for _, c := range [][2]string{
		{`Error 1062 (23000): Duplicate entry 'o'brien@x.test' for key 'users.email' (SQL: INSERT INTO users (email) VALUES (?))`,
			`Error 1062 (23000): Duplicate entry '***' for key 'users.email' (SQL: INSERT INTO users (email) VALUES (?))`},
		{`Error 1366 (HY000): Incorrect integer value: 'a 'b' c' for column 'age' at row 1`,
			`Error 1366 (HY000): Incorrect integer value: '***' for column 'age' at row 1`},
		{`Error 1292 (22007): Truncated incorrect DOUBLE value: 'a@x.test'`, `Error 1292 (22007): Truncated incorrect DOUBLE value: '***'`},
		{`Error 1690 (22003): BIGINT UNSIGNED value is out of range in '(5 - 1234)'`, `Error 1690 (22003): BIGINT UNSIGNED value is out of range in '***'`},
		{`Error 1064 (42000): You have an error in your SQL syntax; near 'FORM users WHERE email = 'a@x.test'' at line 1`,
			`Error 1064 (42000): You have an error in your SQL syntax; near 'FORM users WHERE email = ***' at line 1`},
		{`Error 1644 (45000): a@x.test is known (SQL: INSERT INTO users (email) VALUES (?))`, `Error 1644 (45000): *** (SQL: INSERT INTO users (email) VALUES (?))`},
		{`Error 1406 (22001): Data too long for column 'name' at row 1`, `Error 1406 (22001): Data too long for column 'name' at row 1`},
		{`ERROR: duplicate key value violates unique constraint "users_email_unique" (SQLSTATE 23505)`,
			`ERROR: duplicate key value violates unique constraint "users_email_unique" (SQLSTATE 23505)`},
		{`saving: ERROR: invalid input syntax for type integer: "a "b" c" (SQLSTATE 22P02) (SQL: SELECT * FROM "users" WHERE "id" = $1)`,
			`saving: ERROR: invalid input syntax for type integer: "***" (SQLSTATE 22P02) (SQL: SELECT * FROM "users" WHERE "id" = $1)`},
		{`"ERROR: invalid input syntax for type integer: \"a@x.test\" (SQLSTATE 22P02)"`,
			`"ERROR: invalid input syntax for type integer: \"***\" (SQLSTATE 22P02)"`},
		{`ERROR: invalid input syntax for type integer: "a@x.test" (SQLSTATE 22P02) (SQL: SELECT $1)` + "\n" + `ERROR: invalid input syntax for type integer: "a@x.test" (SQLSTATE 22P02)`,
			`ERROR: invalid input syntax for type integer: "***" (SQLSTATE 22P02) (SQL: SELECT $1)` + "\n" + `ERROR: invalid input syntax for type integer: "***" (SQLSTATE 22P02)`},
		{`ERROR: value "99999999999" is out of range for type integer (SQLSTATE 22003)`, `ERROR: value "***" is out of range for type integer (SQLSTATE 22003)`},
		{`ERROR: invalid value "a@x." for "YYYY" (SQLSTATE 22007)`, `ERROR: invalid value "***" for "YYYY" (SQLSTATE 22007)`},
		{`ERROR: null value in column "name" of relation "users" violates not-null constraint (SQLSTATE 23502)`,
			`ERROR: null value in column "name" of relation "users" violates not-null constraint (SQLSTATE 23502)`},
		{`ERROR: syntax error at or near "FORM" (SQLSTATE 42601)`, `ERROR: syntax error at or near "FORM" (SQLSTATE 42601)`},
		{`ERROR: syntax error at or near "'a@x.test'" (SQLSTATE 42601)`, `ERROR: syntax error at or near "***" (SQLSTATE 42601)`},
		{`ПОМИЛКА: a@x.test is known (SQLSTATE P0001)`, `ПОМИЛКА: *** (SQLSTATE P0001)`},
		{`Key (lower(email), name)=(a@x.test, A)n) already exists.`, `Key (lower(email), name)=(***) already exists.`},
		{`Key (email)=(a@x.test) is not present in table "users".`, `Key (email)=(***) is not present in table "users".`},
		{`Failing row contains (1, a@x.test, null).`, `Failing row contains (***).`},
		{`constraint failed: UNIQUE constraint failed: users.email (2067) (SQL: INSERT INTO users (email) VALUES (?))`,
			`constraint failed: UNIQUE constraint failed: users.email (2067) (SQL: INSERT INTO users (email) VALUES (?))`},
		{`the mail to "Ann": "a@x.test" failed near 'x'`, `the mail to "Ann": "a@x.test" failed near 'x'`},
	} {
		if got := withoutDatabaseValues(c[0]); got != c[1] {
			t.Errorf("%s\n got %s\nwant %s", c[0], got, c[1])
		}
	}
}

func TestADatabaseErrorSendsNoValueAnywhere(t *testing.T) {
	r := testRecorder(t)
	err := error(&db.QueryError{
		SQL: "INSERT INTO users (email) VALUES (?)",
		Err: errors.New("Error 1062 (23000): Duplicate entry 'a@x.test' for key 'users.email'"),
	})

	f := newFrame(kindRequest, "")
	ctx := context.WithValue(context.Background(), frameKey{}, f)
	r.reportError(ctx, fmt.Errorf("saving: %w", err))
	testLogger(r).ErrorContext(ctx, "Import: "+err.Error(), "error", err, "all", []any{map[string]any{"cause": err.Error()}})
	Dump(ctx, err)
	r.push(f)
	_ = r.jobProcessed(context.Background(), queue.JobProcessed{Err: err})
	_ = r.taskFinished(context.Background(), schedule.TaskFinished{Result: schedule.Result{Err: err}})

	batch := r.buffer.take()
	if len(batch) != 3 {
		t.Fatalf("batch = %+v", batch)
	}
	for _, done := range batch {
		sent, _ := json.Marshal([]any{done.trace, done.spans})
		if strings.Contains(string(sent), "a@x.test") {
			t.Errorf("a value was sent: %s", sent)
		}
		if !strings.Contains(done.trace.Error, "Duplicate entry '***' for key 'users.email' (SQL: INSERT INTO users (email) VALUES (?))") {
			t.Errorf("error = %q", done.trace.Error)
		}
	}
}
