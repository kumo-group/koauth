package service

import (
	"fmt"
	"strings"
)

// CompileNamedSQL replaces Dataset :name parameters with driver-bound
// placeholders while preserving quoted values, identifiers and comments.
func CompileNamedSQL(query string, values map[string]any) (string, []any, error) {
	var out strings.Builder
	out.Grow(len(query))
	args := make([]any, 0)

	for i := 0; i < len(query); {
		ch := query[i]
		switch {
		case ch == '-' && i+1 < len(query) && query[i+1] == '-':
			end := i + 2
			for end < len(query) && query[end] != '\n' && query[end] != '\r' {
				end++
			}
			out.WriteString(query[i:end])
			i = end
		case ch == '/' && i+1 < len(query) && query[i+1] == '*':
			end := strings.Index(query[i+2:], "*/")
			if end < 0 {
				return "", nil, errUnterminatedToken
			}
			end += i + 4
			out.WriteString(query[i:end])
			i = end
		case ch == '\'' || ch == '"' || ch == '`':
			end, ok := scanQuoted(query, i, ch)
			if !ok {
				return "", nil, errUnterminatedToken
			}
			out.WriteString(query[i:end])
			i = end
		case ch == '[':
			end := strings.IndexByte(query[i+1:], ']')
			if end < 0 {
				return "", nil, errUnterminatedToken
			}
			end += i + 2
			out.WriteString(query[i:end])
			i = end
		case ch == ':' && i+1 < len(query) && query[i+1] == ':':
			out.WriteString("::")
			i += 2
		case ch == ':':
			if i+1 >= len(query) || !isParameterStart(rune(query[i+1])) {
				return "", nil, errInvalidParameter
			}
			start := i + 1
			i = start + 1
			for i < len(query) && isParameterPart(rune(query[i])) {
				i++
			}
			name := query[start:i]
			value, ok := values[name]
			if !ok {
				return "", nil, fmt.Errorf("缺少 SQL 参数 %s", name)
			}
			out.WriteByte('?')
			args = append(args, value)
		default:
			out.WriteByte(ch)
			i++
		}
	}
	return out.String(), args, nil
}
