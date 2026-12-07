package service

import (
	"reflect"
	"testing"
)

func TestCompileNamedSQL(t *testing.T) {
	query := "SELECT ':ignored' note, created_at::date day FROM orders WHERE status = :status OR backup_status = :status /* :comment */"
	compiled, args, err := CompileNamedSQL(query, map[string]any{"status": 1})
	if err != nil {
		t.Fatalf("CompileNamedSQL() error = %v", err)
	}
	wantSQL := "SELECT ':ignored' note, created_at::date day FROM orders WHERE status = ? OR backup_status = ? /* :comment */"
	if compiled != wantSQL {
		t.Fatalf("compiled SQL = %q, want %q", compiled, wantSQL)
	}
	if !reflect.DeepEqual(args, []any{1, 1}) {
		t.Fatalf("args = %#v, want %#v", args, []any{1, 1})
	}
}

func TestCompileNamedSQLRejectsMissingParameter(t *testing.T) {
	if _, _, err := CompileNamedSQL("SELECT * FROM users WHERE id = :id", nil); err == nil {
		t.Fatal("CompileNamedSQL() expected a missing parameter error")
	}
}
