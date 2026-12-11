package elasticsearch

import (
	"regexp"
	"strings"
)

var esqlCommandNameRegex = regexp.MustCompile(`^\s*([A-Za-z]+)\b`)

// needsEsqlTimeFilter mirrors the frontend rule that adds a WHERE on the time field
// when the source command is FROM or TS and no WHERE references timeField.
func needsEsqlTimeFilter(query, timeField string) bool {
	if timeField == "" {
		return false
	}

	commands := splitEsqlCommands(query)
	// SET commands precede the source command, each ended by a semicolon.
	for esqlCommandName(commands[0]) == "SET" {
		_, commands[0], _ = strings.Cut(commands[0], ";")
	}
	if source := esqlCommandName(commands[0]); source != "FROM" && source != "TS" {
		return false
	}

	quoted := regexp.QuoteMeta(timeField)
	fieldRef := regexp.MustCompile("`" + quoted + "`|(?:^|[^\\w@.`])" + quoted + "(?:$|[^\\w@.`])")
	for _, command := range commands[1:] {
		if esqlCommandName(command) == "WHERE" && fieldRef.MatchString(command) {
			return false
		}
	}
	return true
}

// esqlCommandName returns a command's keyword in upper case. A parenthesis can follow
// the keyword with no space, as in WHERE(a > 1).
func esqlCommandName(command string) string {
	if m := esqlCommandNameRegex.FindStringSubmatch(command); m != nil {
		return strings.ToUpper(m[1])
	}
	return ""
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
