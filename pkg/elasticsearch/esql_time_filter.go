package elasticsearch

import (
	"regexp"
	"strings"
)

// needsEsqlTimeFilter mirrors the frontend rule that adds a WHERE on the time
// field when the query starts with FROM or TS and no WHERE references timeField.
func needsEsqlTimeFilter(query, timeField string) bool {
	if timeField == "" {
		return false
	}

	commands := splitEsqlCommands(query)
	source := strings.Fields(commands[0])
	if len(source) == 0 || (!strings.EqualFold(source[0], "FROM") && !strings.EqualFold(source[0], "TS")) {
		return false
	}

	quoted := regexp.QuoteMeta(timeField)
	fieldRef := regexp.MustCompile("`" + quoted + "`|(?:^|[^\\w@.`])" + quoted + "(?:$|[^\\w@.`])")
	for _, command := range commands[1:] {
		words := strings.Fields(command)
		if len(words) > 0 && strings.EqualFold(words[0], "WHERE") && fieldRef.MatchString(command) {
			return false
		}
	}
	return true
}

// splitEsqlCommands blanks comments and string literals, so their contents are
// never read as commands or identifiers.
func splitEsqlCommands(query string) []string {
	var commands []string
	var command strings.Builder
	for i := 0; i < len(query); i++ {
		rest := query[i:]
		var n int
		switch {
		case strings.HasPrefix(rest, "//"):
			n = tokenEnd(rest, 2, "\n")
		case strings.HasPrefix(rest, "/*"):
			n = tokenEnd(rest, 2, "*/")
		case strings.HasPrefix(rest, `"""`):
			n = tokenEnd(rest, 3, `"""`)
		case rest[0] == '"':
			n = quotedStringEnd(rest)
		case rest[0] == '`':
			n = tokenEnd(rest, 1, "`")
			command.WriteString(rest[:n])
			i += n - 1
			continue
		case rest[0] == '|':
			commands = append(commands, command.String())
			command.Reset()
			continue
		default:
			command.WriteByte(rest[0])
			continue
		}
		command.WriteByte(' ')
		i += n - 1
	}
	return append(commands, command.String())
}

func tokenEnd(s string, open int, closer string) int {
	if idx := strings.Index(s[open:], closer); idx >= 0 {
		return open + idx + len(closer)
	}
	return len(s)
}

func quotedStringEnd(s string) int {
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '"':
			return i + 1
		}
	}
	return len(s)
}
