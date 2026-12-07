package service

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var (
	errEmptySQL          = errors.New("SQL 不能为空")
	errMultipleSQL       = errors.New("只允许执行单条 SQL")
	errReadOnlySQL       = errors.New("只允许 SELECT 或只读 WITH 查询")
	errInvalidParameter  = errors.New("SQL 参数名不合法")
	errUnterminatedToken = errors.New("SQL 包含未闭合的字符串、注释或标识符")
)

type sqlTokenKind uint8

const (
	tokenWord sqlTokenKind = iota
	tokenSymbol
	tokenParameter
)

type sqlToken struct {
	kind sqlTokenKind
	text string
}

var prohibitedSQLWords = map[string]struct{}{
	"ALTER": {}, "ATTACH": {}, "CALL": {}, "COPY": {}, "CREATE": {},
	"DELETE": {}, "DETACH": {}, "DROP": {}, "EXEC": {}, "EXECUTE": {},
	"GRANT": {}, "INSERT": {}, "LOCK": {}, "MERGE": {}, "OUTFILE": {},
	"PRAGMA": {}, "REPLACE": {}, "REVOKE": {}, "TRUNCATE": {},
	"UNLOCK": {}, "UPDATE": {}, "UPSERT": {}, "VACUUM": {},
}

// ValidateReadOnlySQL parses the statement boundary and lexical structure used
// by Dataset SQL. It returns unique named parameters in first-seen order.
func ValidateReadOnlySQL(query string) ([]string, error) {
	tokens, err := scanSQL(query)
	if err != nil {
		return nil, err
	}
	if len(tokens) == 0 {
		return nil, errEmptySQL
	}

	statementEnd := len(tokens)
	semicolonCount := 0
	depth := 0
	for i, token := range tokens {
		if token.kind != tokenSymbol {
			continue
		}
		switch token.text {
		case "(":
			depth++
		case ")":
			depth--
			if depth < 0 {
				return nil, fmt.Errorf("SQL 括号不匹配")
			}
		case ";":
			semicolonCount++
			statementEnd = i
			if i != len(tokens)-1 {
				return nil, errMultipleSQL
			}
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("SQL 括号不匹配")
	}
	if semicolonCount > 1 {
		return nil, errMultipleSQL
	}

	statement := tokens[:statementEnd]
	if len(statement) == 0 || statement[0].kind != tokenWord {
		return nil, errReadOnlySQL
	}
	root := strings.ToUpper(statement[0].text)
	if root != "SELECT" && root != "WITH" {
		return nil, errReadOnlySQL
	}

	parameters := make([]string, 0)
	seenParameters := make(map[string]struct{})
	hasSelect := root == "SELECT"
	for i, token := range statement {
		switch token.kind {
		case tokenParameter:
			if _, exists := seenParameters[token.text]; !exists {
				seenParameters[token.text] = struct{}{}
				parameters = append(parameters, token.text)
			}
		case tokenWord:
			word := strings.ToUpper(token.text)
			if word == "SELECT" {
				hasSelect = true
			}
			if _, prohibited := prohibitedSQLWords[word]; prohibited {
				return nil, fmt.Errorf("SQL 包含禁止关键字 %s", word)
			}
			if word == "INTO" {
				return nil, fmt.Errorf("SQL 包含禁止子句 INTO")
			}
			if word == "FOR" && i+1 < len(statement) && statement[i+1].kind == tokenWord {
				next := strings.ToUpper(statement[i+1].text)
				if next == "UPDATE" || next == "SHARE" {
					return nil, fmt.Errorf("SQL 包含禁止锁定子句 FOR %s", next)
				}
			}
		}
	}
	if !hasSelect {
		return nil, errReadOnlySQL
	}
	return parameters, nil
}

func scanSQL(query string) ([]sqlToken, error) {
	tokens := make([]sqlToken, 0, 32)
	for i := 0; i < len(query); {
		ch := query[i]
		switch {
		case isSQLSpace(ch):
			i++
		case ch == '-' && i+1 < len(query) && query[i+1] == '-':
			i += 2
			for i < len(query) && query[i] != '\n' && query[i] != '\r' {
				i++
			}
		case ch == '/' && i+1 < len(query) && query[i+1] == '*':
			end := strings.Index(query[i+2:], "*/")
			if end < 0 {
				return nil, errUnterminatedToken
			}
			i += end + 4
		case ch == '\'' || ch == '"' || ch == '`':
			next, ok := scanQuoted(query, i, ch)
			if !ok {
				return nil, errUnterminatedToken
			}
			i = next
		case ch == '[':
			end := strings.IndexByte(query[i+1:], ']')
			if end < 0 {
				return nil, errUnterminatedToken
			}
			i += end + 2
		case ch == ':':
			if i+1 < len(query) && query[i+1] == ':' {
				tokens = append(tokens, sqlToken{kind: tokenSymbol, text: "::"})
				i += 2
				continue
			}
			if i+1 >= len(query) || !isParameterStart(rune(query[i+1])) {
				return nil, errInvalidParameter
			}
			start := i + 1
			i = start + 1
			for i < len(query) && isParameterPart(rune(query[i])) {
				i++
			}
			if i < len(query) && query[i] == '-' && i+1 < len(query) && isParameterPart(rune(query[i+1])) {
				return nil, errInvalidParameter
			}
			tokens = append(tokens, sqlToken{kind: tokenParameter, text: query[start:i]})
		case isWordStart(rune(ch)):
			start := i
			i++
			for i < len(query) && isWordPart(rune(query[i])) {
				i++
			}
			tokens = append(tokens, sqlToken{kind: tokenWord, text: query[start:i]})
		default:
			tokens = append(tokens, sqlToken{kind: tokenSymbol, text: string(ch)})
			i++
		}
	}
	return tokens, nil
}

func scanQuoted(query string, start int, quote byte) (int, bool) {
	for i := start + 1; i < len(query); i++ {
		if query[i] != quote {
			continue
		}
		if i+1 < len(query) && query[i+1] == quote {
			i++
			continue
		}
		return i + 1, true
	}
	return len(query), false
}

func isSQLSpace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f'
}

func isWordStart(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isWordPart(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' || ch == '$'
}

func isParameterStart(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isParameterPart(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_'
}
