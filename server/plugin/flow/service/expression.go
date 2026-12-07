package service

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gorm.io/datatypes"
)

var conditionOperators = []string{">=", "<=", "==", "!=", ">", "<"}

type conditionTokenType string

const (
	tokenEOF      conditionTokenType = "EOF"
	tokenLParen   conditionTokenType = "LPAREN"
	tokenRParen   conditionTokenType = "RPAREN"
	tokenOperator conditionTokenType = "OPERATOR"
	tokenAnd      conditionTokenType = "AND"
	tokenOr       conditionTokenType = "OR"
	tokenWord     conditionTokenType = "WORD"
	tokenString   conditionTokenType = "STRING"
)

type conditionToken struct {
	Type conditionTokenType
	Text string
	Pos  int
}

type conditionNode interface {
	Eval(data map[string]interface{}) (bool, error)
}

type comparisonNode struct {
	LeftPath      string
	Operator      string
	RightRaw      string
	RightIsQuoted bool
}

type logicalNode struct {
	Operator string
	Left     conditionNode
	Right    conditionNode
}

func (n comparisonNode) Eval(data map[string]interface{}) (bool, error) {
	leftValue, exists := getValueByPath(data, n.LeftPath)
	if !exists {
		return false, nil
	}
	rightValue := parseExpressionRightValue(n.RightRaw, n.RightIsQuoted)
	return compareConditionValues(leftValue, rightValue, n.Operator)
}

func (n logicalNode) Eval(data map[string]interface{}) (bool, error) {
	switch n.Operator {
	case "AND":
		left, err := n.Left.Eval(data)
		if err != nil {
			return false, err
		}
		if !left {
			return false, nil
		}
		return n.Right.Eval(data)
	case "OR":
		left, err := n.Left.Eval(data)
		if err != nil {
			return false, err
		}
		if left {
			return true, nil
		}
		return n.Right.Eval(data)
	default:
		return false, fmt.Errorf("不支持的逻辑操作符[%s]", n.Operator)
	}
}

type conditionParser struct {
	tokens []conditionToken
	pos    int
}

func validateConditionExpression(expression string) error {
	_, err := parseConditionExpression(expression)
	return err
}

func evaluateConditionExpression(expression string, attr datatypes.JSON) (bool, error) {
	node, err := parseConditionExpression(expression)
	if err != nil {
		return false, err
	}

	data := map[string]interface{}{}
	if len(attr) > 0 {
		if err := json.Unmarshal(attr, &data); err != nil {
			return false, fmt.Errorf("流程数据不是合法JSON: %w", err)
		}
	}

	return node.Eval(data)
}

func parseConditionExpression(expression string) (conditionNode, error) {
	tokens, err := tokenizeConditionExpression(expression)
	if err != nil {
		return nil, err
	}
	parser := &conditionParser{
		tokens: tokens,
		pos:    0,
	}
	node, err := parser.parseOr()
	if err != nil {
		return nil, err
	}
	if parser.current().Type != tokenEOF {
		t := parser.current()
		return nil, fmt.Errorf("表达式第%d位附近存在多余内容[%s]", t.Pos, t.Text)
	}
	return node, nil
}

func tokenizeConditionExpression(expression string) ([]conditionToken, error) {
	raw := strings.TrimSpace(expression)
	if raw == "" {
		return nil, fmt.Errorf("表达式不能为空")
	}

	tokens := make([]conditionToken, 0)
	for i := 0; i < len(expression); {
		r, size := utf8.DecodeRuneInString(expression[i:])
		if unicode.IsSpace(r) {
			i += size
			continue
		}

		switch r {
		case '(':
			tokens = append(tokens, conditionToken{Type: tokenLParen, Text: "(", Pos: i + 1})
			i += size
		case ')':
			tokens = append(tokens, conditionToken{Type: tokenRParen, Text: ")", Pos: i + 1})
			i += size
		case '&':
			if i+1 < len(expression) && expression[i+1] == '&' {
				tokens = append(tokens, conditionToken{Type: tokenAnd, Text: "AND", Pos: i + 1})
				i += 2
				continue
			}
			return nil, fmt.Errorf("表达式第%d位存在非法字符[&]，请使用 && 或 AND", i+1)
		case '|':
			if i+1 < len(expression) && expression[i+1] == '|' {
				tokens = append(tokens, conditionToken{Type: tokenOr, Text: "OR", Pos: i + 1})
				i += 2
				continue
			}
			return nil, fmt.Errorf("表达式第%d位存在非法字符[|]，请使用 || 或 OR", i+1)
		case '>', '<', '!', '=':
			start := i
			op := string(r)
			i += size
			if i < len(expression) && expression[i] == '=' {
				op += "="
				i++
			}
			if !isSupportedOperator(op) {
				return nil, fmt.Errorf("表达式第%d位存在不支持的比较符[%s]", start+1, op)
			}
			tokens = append(tokens, conditionToken{Type: tokenOperator, Text: op, Pos: start + 1})
		case '"', '\'':
			quote := r
			start := i
			i += size
			var builder strings.Builder
			closed := false
			for i < len(expression) {
				rr, rs := utf8.DecodeRuneInString(expression[i:])
				if rr == '\\' {
					if i+rs >= len(expression) {
						return nil, fmt.Errorf("表达式第%d位转义字符不完整", i+1)
					}
					nextRune, nextSize := utf8.DecodeRuneInString(expression[i+rs:])
					builder.WriteRune(nextRune)
					i += rs + nextSize
					continue
				}
				if rr == quote {
					i += rs
					closed = true
					break
				}
				builder.WriteRune(rr)
				i += rs
			}
			if !closed {
				return nil, fmt.Errorf("表达式第%d位开始的字符串未闭合", start+1)
			}
			tokens = append(tokens, conditionToken{
				Type: tokenString,
				Text: builder.String(),
				Pos:  start + 1,
			})
		default:
			start := i
			for i < len(expression) {
				rr, rs := utf8.DecodeRuneInString(expression[i:])
				if unicode.IsSpace(rr) || rr == '(' || rr == ')' || rr == '&' || rr == '|' || rr == '>' || rr == '<' || rr == '!' || rr == '=' || rr == '"' || rr == '\'' {
					break
				}
				i += rs
			}
			word := strings.TrimSpace(expression[start:i])
			if word == "" {
				return nil, fmt.Errorf("表达式第%d位附近存在非法内容", start+1)
			}
			upperWord := strings.ToUpper(word)
			switch upperWord {
			case "AND":
				tokens = append(tokens, conditionToken{Type: tokenAnd, Text: "AND", Pos: start + 1})
			case "OR":
				tokens = append(tokens, conditionToken{Type: tokenOr, Text: "OR", Pos: start + 1})
			default:
				tokens = append(tokens, conditionToken{Type: tokenWord, Text: word, Pos: start + 1})
			}
		}
	}

	tokens = append(tokens, conditionToken{
		Type: tokenEOF,
		Text: "",
		Pos:  len(expression) + 1,
	})
	return tokens, nil
}

func isSupportedOperator(op string) bool {
	for _, item := range conditionOperators {
		if item == op {
			return true
		}
	}
	return false
}

func (p *conditionParser) current() conditionToken {
	if p.pos >= len(p.tokens) {
		return conditionToken{Type: tokenEOF, Pos: p.pos + 1}
	}
	return p.tokens[p.pos]
}

func (p *conditionParser) next() conditionToken {
	token := p.current()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return token
}

func (p *conditionParser) expect(tokenType conditionTokenType) (conditionToken, error) {
	token := p.current()
	if token.Type != tokenType {
		return token, fmt.Errorf("表达式第%d位期望[%s]，实际为[%s]", token.Pos, tokenType, token.Text)
	}
	p.pos++
	return token, nil
}

func (p *conditionParser) parseOr() (conditionNode, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.current().Type == tokenOr {
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = logicalNode{
			Operator: "OR",
			Left:     left,
			Right:    right,
		}
	}
	return left, nil
}

func (p *conditionParser) parseAnd() (conditionNode, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for p.current().Type == tokenAnd {
		p.next()
		right, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		left = logicalNode{
			Operator: "AND",
			Left:     left,
			Right:    right,
		}
	}
	return left, nil
}

func (p *conditionParser) parsePrimary() (conditionNode, error) {
	switch p.current().Type {
	case tokenLParen:
		p.next()
		node, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokenRParen); err != nil {
			return nil, err
		}
		return node, nil
	case tokenWord:
		return p.parseComparison()
	default:
		token := p.current()
		return nil, fmt.Errorf("表达式第%d位附近语法错误，非法标记[%s]", token.Pos, token.Text)
	}
}

func (p *conditionParser) parseComparison() (conditionNode, error) {
	leftToken, err := p.expect(tokenWord)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(leftToken.Text) == "" {
		return nil, fmt.Errorf("表达式第%d位字段不能为空", leftToken.Pos)
	}

	operatorToken, err := p.expect(tokenOperator)
	if err != nil {
		return nil, err
	}

	rightToken := p.current()
	switch rightToken.Type {
	case tokenWord, tokenString:
		p.next()
	default:
		return nil, fmt.Errorf("表达式第%d位比较值非法[%s]", rightToken.Pos, rightToken.Text)
	}

	return comparisonNode{
		LeftPath:      leftToken.Text,
		Operator:      operatorToken.Text,
		RightRaw:      rightToken.Text,
		RightIsQuoted: rightToken.Type == tokenString,
	}, nil
}

func parseExpressionRightValue(raw string, quoted bool) interface{} {
	v := strings.TrimSpace(raw)
	if quoted {
		return v
	}
	lower := strings.ToLower(v)
	if lower == "true" {
		return true
	}
	if lower == "false" {
		return false
	}
	if lower == "null" {
		return nil
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		return f
	}
	return v
}

func getValueByPath(data map[string]interface{}, path string) (interface{}, bool) {
	trimmedPath := strings.TrimSpace(path)
	trimmedPath = strings.TrimPrefix(trimmedPath, "attr.")
	if trimmedPath == "" {
		return nil, false
	}

	parts := strings.Split(trimmedPath, ".")
	var current interface{} = data
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, false
		}
		switch node := current.(type) {
		case map[string]interface{}:
			next, ok := node[part]
			if !ok {
				return nil, false
			}
			current = next
		case []interface{}:
			idx, err := strconv.Atoi(part)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, false
			}
			current = node[idx]
		default:
			return nil, false
		}
	}

	return current, true
}

func compareConditionValues(left interface{}, right interface{}, operator string) (bool, error) {
	switch operator {
	case ">", ">=", "<", "<=":
		leftNum, ok := anyToFloat(left)
		if !ok {
			return false, fmt.Errorf("左值[%v]不是数字", left)
		}
		rightNum, ok := anyToFloat(right)
		if !ok {
			return false, fmt.Errorf("右值[%v]不是数字", right)
		}
		switch operator {
		case ">":
			return leftNum > rightNum, nil
		case ">=":
			return leftNum >= rightNum, nil
		case "<":
			return leftNum < rightNum, nil
		case "<=":
			return leftNum <= rightNum, nil
		}
	case "==", "!=":
		if lv, lok := anyToFloat(left); lok {
			if rv, rok := anyToFloat(right); rok {
				if operator == "==" {
					return lv == rv, nil
				}
				return lv != rv, nil
			}
		}
		if lv, lok := anyToBool(left); lok {
			if rv, rok := anyToBool(right); rok {
				if operator == "==" {
					return lv == rv, nil
				}
				return lv != rv, nil
			}
		}
		leftStr := strings.TrimSpace(fmt.Sprint(left))
		rightStr := strings.TrimSpace(fmt.Sprint(right))
		if operator == "==" {
			return leftStr == rightStr, nil
		}
		return leftStr != rightStr, nil
	}
	return false, fmt.Errorf("不支持的比较符[%s]", operator)
}

func anyToFloat(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case int32:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint64:
		return float64(v), true
	case uint32:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		if err != nil {
			return 0, false
		}
		return f, true
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, false
		}
		return f, true
	default:
		return 0, false
	}
}

func anyToBool(value interface{}) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case string:
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "true" || v == "1" {
			return true, true
		}
		if v == "false" || v == "0" {
			return false, true
		}
		return false, false
	default:
		return false, false
	}
}
