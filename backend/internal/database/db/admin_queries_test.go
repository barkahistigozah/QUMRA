package db

import (
	"strings"
	"testing"
)

func TestDeleteExpenseUsesSoftDelete(t *testing.T) {
	normalized := strings.ToLower(deleteExpense)

	if strings.Contains(normalized, "delete from expenses") {
		t.Fatalf("expense delete must be a soft delete, got query: %s", deleteExpense)
	}
	if !strings.Contains(normalized, "deleted_at = now()") {
		t.Fatalf("expense delete should set deleted_at, got query: %s", deleteExpense)
	}
}
