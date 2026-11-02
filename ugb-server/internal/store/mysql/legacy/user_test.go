package legacy

import (
	"testing"
	"time"
)

func TestUserTableNameIsExactPrismaName(t *testing.T) {
	if got := (User{}).TableName(); got != "User" {
		t.Fatalf("table name = %q", got)
	}
}

func TestProfileValuesOnlyIncludesApprovedColumns(t *testing.T) {
	nickname := "游个伴"
	values, err := profileValues(UserProfileUpdate{Nickname: &nickname}, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 2 || values["nickname"] != nickname {
		t.Fatalf("values = %#v", values)
	}
	if _, forbidden := values["status"]; forbidden {
		t.Fatal("status must never be writable")
	}
}

func TestProfileValuesRejectsNonArrayJSON(t *testing.T) {
	invalid := "{}"
	if _, err := profileValues(UserProfileUpdate{InterestsJSON: &invalid}, time.Now()); err == nil {
		t.Fatal("expected JSON-array validation error")
	}
}
