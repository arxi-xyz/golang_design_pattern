package database_instance

import "testing"

func TestGetInstance(t *testing.T) {
	db := GetInstance()
	if db == nil {
		t.Error("db is nil")
	}

	secondDb := GetInstance()
	if secondDb.id != db.id {
		t.Error("db instance is not the same")
	}
}
