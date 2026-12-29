package store

import "testing"

func TestAdjustQueryMySQLUpsertUsesValuesFunc(t *testing.T) {
	in := "INSERT INTO configs(key,value,updated_at) VALUES(?,?,CURRENT_TIMESTAMP) ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=CURRENT_TIMESTAMP"
	want := "INSERT INTO configs(`key`,value,updated_at) VALUES(?,?,CURRENT_TIMESTAMP) ON DUPLICATE KEY UPDATE value=VALUES(value), updated_at=CURRENT_TIMESTAMP"
	if got := adjustQuery("mysql", in); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := adjustQuery("sqlite", in); got != in {
		t.Fatalf("sqlite query must be unchanged, got %q", got)
	}
}
