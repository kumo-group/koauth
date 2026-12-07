package service

import (
	"context"
	"strings"
	"testing"
)

func TestInspectSQLReturnsResultColumns(t *testing.T) {
	newDatasetServiceTestDB(t)

	columns, err := (DatasetService{}).InspectSQL(
		context.Background(),
		"system",
		"SELECT id, department, amount FROM dataset_test_orders ORDER BY id",
	)
	if err != nil {
		t.Fatalf("InspectSQL() error = %v", err)
	}
	if len(columns) != 3 {
		t.Fatalf("InspectSQL() columns = %#v", columns)
	}
	for index, name := range []string{"id", "department", "amount"} {
		if columns[index].Name != name {
			t.Fatalf("column %d name = %q, want %q", index, columns[index].Name, name)
		}
	}
}

func TestInspectSQLValidatesDatabaseObjects(t *testing.T) {
	newDatasetServiceTestDB(t)

	_, err := (DatasetService{}).InspectSQL(
		context.Background(),
		"system",
		"SELECT missing_column FROM dataset_test_orders",
	)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "missing_column") {
		t.Fatalf("InspectSQL() error = %v, want unknown-column error", err)
	}
}

func TestInspectSQLValidatesDynamicFilterPredicates(t *testing.T) {
	newDatasetServiceTestDB(t)
	query := `SELECT id FROM dataset_test_orders
/* @filter department */
missing_column = :department
/* @end */`

	_, err := (DatasetService{}).InspectSQL(context.Background(), "system", query)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "missing_column") {
		t.Fatalf("InspectSQL() error = %v, want dynamic-filter column error", err)
	}
}

func TestInspectSQLRejectsWriteStatements(t *testing.T) {
	newDatasetServiceTestDB(t)

	_, err := (DatasetService{}).InspectSQL(
		context.Background(),
		"system",
		"UPDATE dataset_test_orders SET amount = 0",
	)
	if err == nil {
		t.Fatal("InspectSQL() accepted a write statement")
	}
}
