package service

import (
	"reflect"
	"testing"
)

func TestValidateReadOnlySQLAllowsSelectAndExtractsParameters(t *testing.T) {
	tests := []struct {
		name       string
		sql        string
		parameters []string
	}{
		{
			name:       "select",
			sql:        "SELECT id, name FROM users WHERE id = :user_id AND created_at >= :start_date",
			parameters: []string{"user_id", "start_date"},
		},
		{
			name:       "cte",
			sql:        "WITH totals AS (SELECT department_id, COUNT(*) total FROM orders GROUP BY department_id) SELECT * FROM totals WHERE total >= :minimum",
			parameters: []string{"minimum"},
		},
		{
			name:       "postgres cast is not a parameter",
			sql:        "SELECT created_at::date AS day FROM orders WHERE status = :status OR backup_status = :status",
			parameters: []string{"status"},
		},
		{
			name:       "keywords in values and comments",
			sql:        "SELECT 'delete from users' AS example /* UPDATE users */ FROM audit_log -- DROP TABLE audit_log\nWHERE id = :id",
			parameters: []string{"id"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parameters, err := ValidateReadOnlySQL(tt.sql)
			if err != nil {
				t.Fatalf("ValidateReadOnlySQL() error = %v", err)
			}
			if !reflect.DeepEqual(parameters, tt.parameters) {
				t.Fatalf("parameters = %#v, want %#v", parameters, tt.parameters)
			}
		})
	}
}

func TestValidateReadOnlySQLRejectsUnsafeStatements(t *testing.T) {
	unsafe := []string{
		"",
		"UPDATE users SET status = 0",
		"DELETE FROM users",
		"INSERT INTO users(name) VALUES ('x')",
		"DROP TABLE users",
		"ALTER TABLE users ADD COLUMN x INT",
		"TRUNCATE TABLE users",
		"CREATE TABLE copied AS SELECT * FROM users",
		"GRANT SELECT ON users TO public",
		"REVOKE SELECT ON users FROM public",
		"SELECT * FROM users; DELETE FROM users",
		"SELECT * INTO copied_users FROM users",
		"SELECT * FROM users INTO OUTFILE '/tmp/users.csv'",
		"SELECT * FROM users FOR UPDATE",
		"WITH removed AS (DELETE FROM users RETURNING id) SELECT * FROM removed",
	}

	for _, sql := range unsafe {
		t.Run(sql, func(t *testing.T) {
			if _, err := ValidateReadOnlySQL(sql); err == nil {
				t.Fatalf("ValidateReadOnlySQL(%q) expected an error", sql)
			}
		})
	}
}

func TestValidateReadOnlySQLRejectsInvalidParameters(t *testing.T) {
	invalid := []string{
		"SELECT * FROM users WHERE id = :1bad",
		"SELECT * FROM users WHERE id = :user-id",
		"SELECT * FROM users WHERE id = :",
	}

	for _, sql := range invalid {
		t.Run(sql, func(t *testing.T) {
			if _, err := ValidateReadOnlySQL(sql); err == nil {
				t.Fatalf("ValidateReadOnlySQL(%q) expected an error", sql)
			}
		})
	}
}
