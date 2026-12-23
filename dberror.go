package wiretap

import (
	"regexp"
	"strings"
)

// databaseMarks are what tells the text of a database error from any other text.
var databaseMarks = []string{
	"(SQLSTATE ", " (SQL: ", "Error 1644 (",
	"Duplicate entry '", " value: '", "error in your SQL syntax", "out of range in '", "no partition for value ",
	"invalid input ", "syntax error in ", "malformed ", "out of range", "Key (", "Failing row contains (",
}

// databaseValues are the places where a database repeats a value in its message, each with what
// is sent in its place. The value may hold quotes itself, so each reaches as far as it can. A
// message matches one of the lines of a group at most.
var databaseValues = [][]databaseValue{
	// MySQL
	{replace(`(Duplicate entry )'.*'( for key )`, `$1'***'$2`), replace(`(Duplicate entry )'.*`, `$1'***'`)},
	{replace(`( value: )'.*'( for (?:column|function) )`, `$1'***'$2`), replace(`( value: )'.*'`, `$1'***'`)},
	{replace(`( string )'.*'( from )`, `$1'***'$2`)},
	{replace(`( out of range in )'.*'`, `$1'***'`)},
	{replace(`( no partition for value ).*`, `$1***`)},
	{{regexp.MustCompile(`(?s) near '.*' at line `), nearQuote}},
	// PostgreSQL and SQLite
	{{regexp.MustCompile(`(?s) near ".*"`), nearWord}},
	{replace(`: ".*"`, `: "***"`)},
	{replace(`(value )".*"( is out of range| for )`, `$1"***"$2`)},
	// The same in a text written with %q or as JSON.
	{replace(`: \\".*\\"`, `: \"***\"`)},
	{replace(`(value )\\".*\\"( is out of range| for )`, `$1\"***\"$2`)},
	{
		replace(`(Key \([^=]*\)=)\(.*\)( already exists| is not present in table | is still referenced from table )`, `$1(***)$2`),
		replace(`(Key \([^=]*\)=)\(.*`, `$1(***)`),
	},
	{replace(`(Failing row contains )\(.*\)`, `$1(***)`)},
	// The words of a trigger or a procedure are its own: where a value is can't be told.
	{replace(`(Error 1644 \(\w+\): ).*`, `$1***`)},
	{replace(`(\p{Lu}+: ).*?( \(SQLSTATE P0001\))`, `$1***$2`)},
}

type databaseValue struct {
	pattern *regexp.Regexp
	replace func(p *regexp.Regexp, text string) string
}

func replace(pattern, with string) databaseValue {
	return databaseValue{regexp.MustCompile(`(?s)` + pattern), func(p *regexp.Regexp, text string) string {
		return p.ReplaceAllString(text, with)
	}}
}

// withoutDatabaseValues returns the text of a database error, or a text that repeats it, without
// the values the database put into it: Duplicate entry 'ann@example.com' for key 'users.email'.
// The SQLSTATE and the names of tables, columns and constraints stay, and so does the SQL, which
// has only placeholders. Any other text is returned as it is.
func withoutDatabaseValues(text string) string {
	if !fromDatabase(text) {
		return text
	}

	// What follows the SQL is read apart: a joined error may repeat the value there.
	if at := strings.LastIndex(text, " (SQL: "); at >= 0 {
		return replaceValues(text[:at]) + replaceValues(text[at:])
	}

	return replaceValues(text)
}

func replaceValues(text string) string {
	for _, group := range databaseValues {
		for _, value := range group {
			if value.pattern.MatchString(text) {
				text = value.replace(value.pattern, text)
				break
			}
		}
	}

	return text
}

func fromDatabase(text string) bool {
	for _, mark := range databaseMarks {
		if strings.Contains(text, mark) {
			return true
		}
	}

	return false
}

var (
	quoteOrDigit = regexp.MustCompile(`(?s)['"\d].*`)
	bareWord     = regexp.MustCompile(`^(\w+|\W)$`)
)

// nearQuote keeps the SQL that MySQL quotes in a syntax error up to the first value in it.
func nearQuote(p *regexp.Regexp, text string) string {
	return p.ReplaceAllStringFunc(text, func(near string) string {
		sql := strings.TrimSuffix(strings.TrimPrefix(near, " near '"), "' at line ")
		return " near '" + quoteOrDigit.ReplaceAllString(sql, mask) + "' at line "
	})
}

// nearWord keeps the word PostgreSQL and SQLite quote in a syntax error: a value has quotes of
// its own there.
func nearWord(p *regexp.Regexp, text string) string {
	return p.ReplaceAllStringFunc(text, func(near string) string {
		if bareWord.MatchString(strings.TrimSuffix(strings.TrimPrefix(near, ` near "`), `"`)) {
			return near
		}
		return ` near "***"`
	})
}

// cleanErrors takes the values out of every database error in value, at any depth. Maps and
// lists are changed in place; the clean text is returned for a string.
func cleanErrors(value any) any {
	switch value := value.(type) {
	case string:
		return withoutDatabaseValues(value)
	case map[string]any:
		for key, inner := range value {
			value[key] = cleanErrors(inner)
		}
	case []any:
		for i, inner := range value {
			value[i] = cleanErrors(inner)
		}
	}

	return value
}
