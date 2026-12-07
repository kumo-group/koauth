package service

import (
	"fmt"
	"strings"
	"unicode"
)

type sqlDynamicFilter struct {
	parameter string
	predicate string
	start     int
	end       int
}

type sqlDynamicTemplate struct {
	query     string
	filters   []sqlDynamicFilter
	connector string
}

func analyzeDatasetSQL(query string) ([]string, []string, error) {
	template, err := parseSQLDynamicTemplate(query)
	if err != nil {
		return nil, nil, err
	}
	active := make(map[string]any, len(template.filters))
	optional := make([]string, 0, len(template.filters))
	seenOptional := make(map[string]struct{}, len(template.filters))
	for _, filter := range template.filters {
		active[filter.parameter] = true
		if _, exists := seenOptional[filter.parameter]; exists {
			continue
		}
		seenOptional[filter.parameter] = struct{}{}
		optional = append(optional, filter.parameter)
	}
	rendered := template.render(active)
	parameters, err := ValidateReadOnlySQL(rendered)
	if err != nil {
		return nil, nil, err
	}
	return parameters, optional, nil
}

func renderDatasetSQL(query string, values map[string]any) (string, error) {
	template, err := parseSQLDynamicTemplate(query)
	if err != nil {
		return "", err
	}
	return template.render(values), nil
}

func parseSQLDynamicTemplate(query string) (sqlDynamicTemplate, error) {
	template := sqlDynamicTemplate{query: query}
	var current *sqlDynamicFilter
	for i := 0; i < len(query); {
		switch {
		case query[i] == '-' && i+1 < len(query) && query[i+1] == '-':
			i += 2
			for i < len(query) && query[i] != '\n' && query[i] != '\r' {
				i++
			}
		case query[i] == '/' && i+1 < len(query) && query[i+1] == '*':
			commentEnd := strings.Index(query[i+2:], "*/")
			if commentEnd < 0 {
				return template, errUnterminatedToken
			}
			commentEnd += i + 4
			content := strings.TrimSpace(query[i+2 : commentEnd-2])
			directive, parameter, directiveErr := parseSQLDynamicDirective(content)
			if directiveErr != nil {
				return template, directiveErr
			}
			switch directive {
			case "filter":
				if current != nil {
					return template, fmt.Errorf("SQL 动态条件不允许嵌套")
				}
				current = &sqlDynamicFilter{parameter: parameter, start: i}
				current.end = commentEnd
			case "end":
				if current == nil {
					return template, fmt.Errorf("SQL 动态条件存在多余的 @end")
				}
				current.predicate = strings.TrimSpace(query[current.end:i])
				current.end = commentEnd
				if err := validateSQLDynamicFilter(*current); err != nil {
					return template, err
				}
				template.filters = append(template.filters, *current)
				current = nil
			}
			i = commentEnd
		case query[i] == '\'' || query[i] == '"' || query[i] == '`':
			next, ok := scanQuoted(query, i, query[i])
			if !ok {
				return template, errUnterminatedToken
			}
			i = next
		case query[i] == '[':
			end := strings.IndexByte(query[i+1:], ']')
			if end < 0 {
				return template, errUnterminatedToken
			}
			i += end + 2
		default:
			i++
		}
	}
	if current != nil {
		return template, fmt.Errorf("SQL 动态条件 %s 缺少 /* @end */", current.parameter)
	}
	for i := 1; i < len(template.filters); i++ {
		between := query[template.filters[i-1].end:template.filters[i].start]
		if strings.TrimSpace(between) != "" {
			return template, fmt.Errorf("SQL 动态条件必须连续书写，不能被其他 SQL 子句分隔")
		}
	}
	if len(template.filters) > 0 {
		prefix := query[:template.filters[0].start]
		suffix := query[template.filters[len(template.filters)-1].end:]
		connector, err := sqlDynamicFilterConnector(prefix, suffix)
		if err != nil {
			return template, err
		}
		template.connector = connector
	}
	return template, nil
}

func parseSQLDynamicDirective(content string) (string, string, error) {
	fields := strings.Fields(content)
	if len(fields) == 0 {
		return "", "", nil
	}
	command := strings.ToLower(fields[0])
	switch command {
	case "@filter":
		if len(fields) != 2 || !isSafeIdentifier(fields[1]) {
			return "", "", fmt.Errorf("SQL 动态条件写法应为 /* @filter 参数名 */")
		}
		return "filter", fields[1], nil
	case "@end":
		if len(fields) != 1 {
			return "", "", fmt.Errorf("SQL 动态条件结束标记应为 /* @end */")
		}
		return "end", "", nil
	default:
		return "", "", nil
	}
}

func validateSQLDynamicFilter(filter sqlDynamicFilter) error {
	if filter.predicate == "" {
		return fmt.Errorf("SQL 动态条件 %s 不能为空", filter.parameter)
	}
	tokens, err := scanSQL(filter.predicate)
	if err != nil {
		return err
	}
	usesController := false
	for _, token := range tokens {
		if token.kind != tokenParameter {
			continue
		}
		if token.text != filter.parameter {
			return fmt.Errorf("SQL 动态条件 %s 只能使用同名占位符 :%s", filter.parameter, filter.parameter)
		}
		usesController = true
	}
	if !usesController {
		return fmt.Errorf("SQL 动态条件 %s 必须使用占位符 :%s", filter.parameter, filter.parameter)
	}
	return nil
}

func (template sqlDynamicTemplate) render(values map[string]any) string {
	if len(template.filters) == 0 {
		return template.query
	}
	prefix := strings.TrimRightFunc(template.query[:template.filters[0].start], unicode.IsSpace)
	suffix := strings.TrimLeftFunc(template.query[template.filters[len(template.filters)-1].end:], unicode.IsSpace)
	predicates := make([]string, 0, len(template.filters))
	for _, filter := range template.filters {
		if emptyTableParameterValue(values[filter.parameter]) {
			continue
		}
		predicates = append(predicates, "("+filter.predicate+")")
	}
	parts := make([]string, 0, 3)
	if prefix != "" {
		parts = append(parts, prefix)
	}
	if len(predicates) > 0 {
		parts = append(parts, template.connector+strings.Join(predicates, " AND "))
	}
	if suffix != "" {
		parts = append(parts, suffix)
	}
	return strings.Join(parts, "\n")
}

func sqlDynamicFilterConnector(prefix, suffix string) (string, error) {
	tokens, err := scanSQL(prefix)
	if err != nil {
		return "", err
	}
	depth := 0
	hasFrom := false
	hasWhere := false
	for _, token := range tokens {
		if token.kind == tokenSymbol {
			switch token.text {
			case "(":
				depth++
			case ")":
				depth--
			}
			continue
		}
		if depth != 0 || token.kind != tokenWord {
			continue
		}
		word := strings.ToUpper(token.text)
		switch word {
		case "UNION", "EXCEPT", "INTERSECT":
			hasFrom = false
			hasWhere = false
		case "FROM":
			hasFrom = true
		case "JOIN":
			if !hasFrom {
				return "", fmt.Errorf("SQL 动态条件必须写在 FROM/JOIN 之后")
			}
		case "WHERE":
			if hasFrom {
				hasWhere = true
			}
		case "GROUP", "HAVING", "WINDOW", "QUALIFY", "ORDER", "LIMIT", "OFFSET", "FETCH", "FOR":
			if hasFrom {
				return "", fmt.Errorf("SQL 动态条件必须写在 GROUP BY/ORDER BY 等尾部子句之前")
			}
		}
	}
	if depth != 0 {
		return "", fmt.Errorf("SQL 动态条件目前只支持最外层查询")
	}
	if !hasFrom {
		return "", fmt.Errorf("SQL 动态条件必须写在 FROM/JOIN 之后")
	}

	suffixTokens, err := scanSQL(suffix)
	if err != nil {
		return "", err
	}
	depth = 0
	for _, token := range suffixTokens {
		if token.kind == tokenSymbol {
			switch token.text {
			case "(":
				depth++
			case ")":
				depth--
			}
			continue
		}
		if depth == 0 && token.kind == tokenWord {
			switch strings.ToUpper(token.text) {
			case "FROM", "JOIN", "WHERE":
				return "", fmt.Errorf("SQL 动态条件必须写在 FROM/JOIN 和固定 WHERE 之后")
			}
		}
	}
	if hasWhere {
		return "AND ", nil
	}
	return "WHERE ", nil
}
