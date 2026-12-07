package service

import (
	"reflect"
	"strings"
	"testing"

	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model/request"
)

const dynamicFilterSQL = `SELECT id, username, status
FROM sys_users
/* @filter username */
username = :username
/* @end */
/* @filter status */
status = :status
/* @end */
ORDER BY id`

func TestAnalyzeDatasetSQLFindsDynamicParameters(t *testing.T) {
	parameters, optional, err := analyzeDatasetSQL(dynamicFilterSQL)
	if err != nil {
		t.Fatalf("analyzeDatasetSQL() error = %v", err)
	}
	if !reflect.DeepEqual(parameters, []string{"username", "status"}) {
		t.Fatalf("parameters = %#v", parameters)
	}
	if !reflect.DeepEqual(optional, []string{"username", "status"}) {
		t.Fatalf("optional = %#v", optional)
	}
}

func TestAnalyzeDatasetSQLIgnoresDirectiveTextInStringsAndComments(t *testing.T) {
	query := `SELECT '/* @filter fake */' AS example
-- /* @filter ignored */
FROM sys_users /* ordinary comment */`
	parameters, optional, err := analyzeDatasetSQL(query)
	if err != nil {
		t.Fatalf("analyzeDatasetSQL() error = %v", err)
	}
	if len(parameters) != 0 || len(optional) != 0 {
		t.Fatalf("unexpected parameters = %#v, optional = %#v", parameters, optional)
	}
}

func TestRenderDatasetSQLSkipsEmptyDynamicFilters(t *testing.T) {
	rendered, err := renderDatasetSQL(dynamicFilterSQL, map[string]any{
		"username": " ",
		"status":   nil,
	})
	if err != nil {
		t.Fatalf("renderDatasetSQL() error = %v", err)
	}
	if strings.Contains(strings.ToUpper(rendered), "WHERE") {
		t.Fatalf("rendered SQL should not contain WHERE: %s", rendered)
	}
	if strings.Contains(rendered, "@filter") || strings.Contains(rendered, ":username") {
		t.Fatalf("rendered SQL should remove inactive blocks: %s", rendered)
	}
	if !strings.Contains(rendered, "FROM sys_users") || !strings.Contains(rendered, "ORDER BY id") {
		t.Fatalf("rendered SQL lost static clauses: %s", rendered)
	}
}

func TestRenderDatasetSQLCombinesActiveDynamicFilters(t *testing.T) {
	rendered, err := renderDatasetSQL(dynamicFilterSQL, map[string]any{
		"username": "admin",
		"status":   1,
	})
	if err != nil {
		t.Fatalf("renderDatasetSQL() error = %v", err)
	}
	if !strings.Contains(rendered, "WHERE (username = :username) AND (status = :status)") {
		t.Fatalf("rendered SQL does not combine active filters: %s", rendered)
	}
}

func TestRenderDatasetSQLAppendsToStaticWhere(t *testing.T) {
	query := `SELECT id FROM sys_users
WHERE deleted_at IS NULL
/* @filter username */
username = :username
/* @end */`
	rendered, err := renderDatasetSQL(query, map[string]any{"username": "admin"})
	if err != nil {
		t.Fatalf("renderDatasetSQL() error = %v", err)
	}
	if !strings.Contains(rendered, "WHERE deleted_at IS NULL") || !strings.Contains(rendered, "AND (username = :username)") {
		t.Fatalf("rendered SQL should append to static WHERE: %s", rendered)
	}
}

func TestRenderDatasetSQLReturnsTemplateErrors(t *testing.T) {
	if _, err := renderDatasetSQL("SELECT * FROM users /* @filter username */ username = :username", nil); err == nil {
		t.Fatal("renderDatasetSQL() expected template error")
	}
}

func TestAnalyzeDatasetSQLSupportsCommonOuterQueryShapes(t *testing.T) {
	queries := []string{
		`SELECT users.id FROM (SELECT id FROM users) users
/* @filter id */ users.id = :id /* @end */
ORDER BY (SELECT 1)`,
		`SELECT users.id FROM users
JOIN profiles ON profiles.user_id = users.id
/* @filter id */ users.id = :id /* @end */`,
		`SELECT id FROM admins
UNION ALL
SELECT id FROM users
/* @filter id */ id = :id /* @end */`,
	}
	for _, query := range queries {
		if _, _, err := analyzeDatasetSQL(query); err != nil {
			t.Fatalf("analyzeDatasetSQL(%q) error = %v", query, err)
		}
	}
}

func TestAnalyzeDatasetSQLRejectsInvalidDynamicFilters(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "missing end",
			query: "SELECT * FROM users /* @filter username */ username = :username",
		},
		{
			name:  "malformed filter marker",
			query: "SELECT * FROM users /* @filter */ username = :username /* @end */",
		},
		{
			name:  "malformed end marker",
			query: "SELECT * FROM users /* @filter username */ username = :username /* @end extra */",
		},
		{
			name:  "orphan end",
			query: "SELECT * FROM users /* @end */",
		},
		{
			name:  "nested filter",
			query: "SELECT * FROM users /* @filter username */ username = :username /* @filter status */ status = :status /* @end */ /* @end */",
		},
		{
			name:  "empty predicate",
			query: "SELECT * FROM users /* @filter username */ /* @end */",
		},
		{
			name:  "controller not used",
			query: "SELECT * FROM users /* @filter username */ status = :status /* @end */",
		},
		{
			name:  "missing controller placeholder",
			query: "SELECT * FROM users /* @filter username */ username IS NOT NULL /* @end */",
		},
		{
			name:  "separated groups",
			query: "SELECT * FROM users /* @filter username */ username = :username /* @end */ ORDER BY id /* @filter status */ status = :status /* @end */",
		},
		{
			name:  "filter after order by",
			query: "SELECT * FROM users ORDER BY id /* @filter username */ username = :username /* @end */",
		},
		{
			name:  "filter before from",
			query: "SELECT id /* @filter username */ username = :username /* @end */ FROM users",
		},
		{
			name:  "filter before join",
			query: "SELECT users.id FROM users /* @filter username */ users.username = :username /* @end */ JOIN profiles ON profiles.user_id = users.id",
		},
		{
			name:  "filter before fixed where",
			query: "SELECT id FROM users /* @filter username */ username = :username /* @end */ WHERE deleted_at IS NULL",
		},
		{
			name:  "filter inside subquery",
			query: "SELECT * FROM (SELECT id FROM users /* @filter id */ id = :id /* @end */) users",
		},
		{
			name:  "unsafe statement inside filter",
			query: "SELECT * FROM users /* @filter username */ EXISTS (UPDATE users SET name = :username) /* @end */",
		},
		{
			name:  "unterminated block comment",
			query: "SELECT * FROM users /*",
		},
		{
			name:  "unterminated quote",
			query: "SELECT 'broken FROM users",
		},
		{
			name:  "unterminated bracket identifier",
			query: "SELECT [broken FROM users",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := analyzeDatasetSQL(tt.query); err == nil {
				t.Fatalf("analyzeDatasetSQL(%q) expected error", tt.query)
			}
		})
	}
}

func TestValidateSQLParameterSetRequiresDynamicParametersToBeOptional(t *testing.T) {
	err := validateSQLParameterSet(
		"SELECT * FROM users /* @filter username */ username = :username /* @end */",
		[]datasetReq.ParameterConfig{{Name: "username", Type: "string", Required: true}},
	)
	if err == nil || !strings.Contains(err.Error(), "必须设为非必填") {
		t.Fatalf("validateSQLParameterSet() error = %v", err)
	}
}
