package party

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestRoomDetailReturnsOwnerAndPreview(t *testing.T) {
	tx, listener := seatFixture()
	_ = listener
	detail, err := seatActions(tx).RoomDetail(context.Background(), 9007199254740993)
	if err != nil {
		t.Fatal(err)
	}
	if detail.ID != "9007199254740993" || detail.Owner.ID != "9007199254740994" {
		t.Fatalf("detail = %#v", detail)
	}
	if len(detail.PreviewMembers) != 2 || detail.PreviewMembers[0].ID != "9007199254740994" || detail.PreviewMembers[1].ID != "9007199254740995" {
		t.Fatalf("preview = %#v", detail.PreviewMembers)
	}
	if detail.ListenerCount != 2 {
		t.Fatalf("listener = %d", detail.ListenerCount)
	}

	tx.room.Status = "CLOSED"
	if _, err := seatActions(tx).RoomDetail(context.Background(), 9007199254740993); codeOf(err) != "PARTY_ROOM_NOT_OPEN" {
		t.Fatalf("closed err = %v", err)
	}

	if _, err := seatActions(tx).RoomDetail(context.Background(), 42); codeOf(err) != "PARTY_ROOM_NOT_FOUND" {
		t.Fatalf("missing err = %v", err)
	}
}

func TestUpdateSettingsAppliesFieldsWithRevisionGuard(t *testing.T) {
	tx, listener := seatFixture()
	_ = listener
	service := seatActions(tx)

	updated, err := service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: 7,
		Title:        strPtr("改名后的房间"),
		Announcement: strPtr("新公告"),
		Capacity:     intPtr(30),
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "改名后的房间" || updated.Revision != 8 || updated.Capacity != 30 {
		t.Fatalf("updated = %#v", updated)
	}
	if tx.room.Announcement == nil || *tx.room.Announcement != "新公告" {
		t.Fatalf("announcement = %v", tx.room.Announcement)
	}
	if len(tx.audits) != 1 || tx.audits[0].Action != "ROOM_UPDATED" {
		t.Fatalf("audits = %#v", tx.audits)
	}
	if !strings.Contains(tx.audits[0].MetadataJSON, "title") {
		t.Fatalf("metadata = %s", tx.audits[0].MetadataJSON)
	}

	// Stale revision is rejected before any mutation.
	_, err = service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: 7,
		Title:        strPtr("并发覆盖"),
	})
	if codeOf(err) != "PARTY_ROOM_REVISION_CONFLICT" {
		t.Fatalf("revision err = %v", err)
	}
	if tx.room.Title != "改名后的房间" {
		t.Fatalf("title changed on conflict: %s", tx.room.Title)
	}

	// A no-op patch (no fields) is a validation error.
	_, err = service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{BaseRevision: 8})
	if codeOf(err) != "VALIDATION_FAILED" {
		t.Fatalf("no-op err = %v", err)
	}
}

func TestUpdateSettingsOwnerOnlyAndClosedRoom(t *testing.T) {
	tx, listener := seatFixture()
	_ = listener
	service := seatActions(tx)

	if _, err := service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740995, UpdateSettingsRequest{
		BaseRevision: 7, Title: strPtr("劫持"),
	}); codeOf(err) != "PARTY_ROOM_OWNER_REQUIRED" {
		t.Fatalf("non-owner err = %v", err)
	}

	tx.room.Status = "CLOSED"
	if _, err := service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: 7, Title: strPtr("x"),
	}); codeOf(err) != "PARTY_ROOM_NOT_OPEN" {
		t.Fatalf("closed err = %v", err)
	}
}

func TestUpdateSettingsVisibilityAndPassword(t *testing.T) {
	tx, _ := seatFixture()
	service := seatActions(tx)

	// PUBLIC + password is rejected.
	if _, err := service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: 7, Visibility: strPtr("PUBLIC"), Password: strPtr("pw"),
	}); codeOf(err) != "VALIDATION_FAILED" {
		t.Fatalf("public password err = %v", err)
	}

	// PRIVATE without any password (none stored, none provided) is rejected.
	if _, err := service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: 7, Visibility: strPtr("PRIVATE"),
	}); codeOf(err) != "VALIDATION_FAILED" {
		t.Fatalf("private no-password err = %v", err)
	}

	// PRIVATE with password hashes it and flips visibility.
	updated, err := service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: 7, Visibility: strPtr("PRIVATE"), Password: strPtr("newpw"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Visibility != "PRIVATE" {
		t.Fatalf("visibility = %s", updated.Visibility)
	}
	if tx.room.PasswordHash == nil || bcrypt.CompareHashAndPassword([]byte(*tx.room.PasswordHash), []byte("newpw")) != nil {
		t.Fatal("password hash mismatch")
	}

	// Password-only change while staying PRIVATE.
	if _, err := service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: updated.Revision, Password: strPtr("rotated"),
	}); err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(*tx.room.PasswordHash), []byte("rotated")) != nil {
		t.Fatal("rotated hash mismatch")
	}

	// Back to PUBLIC clears the hash.
	cleared, err := service.UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: updated.Revision + 1, Visibility: strPtr("PUBLIC"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Visibility != "PUBLIC" || tx.room.PasswordHash != nil {
		t.Fatalf("public switch = %#v hash=%v", cleared, tx.room.PasswordHash)
	}
}

func TestUpdateSettingsCapacityGuards(t *testing.T) {
	tx, listener := seatFixture()
	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, listener.UserID, 1); err != nil {
		t.Fatal(err)
	}
	// Two ACTIVE members (owner + listener); capacity below that is rejected.
	if _, err := seatActions(tx).UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: 8, Capacity: intPtr(1),
	}); codeOf(err) != "VALIDATION_FAILED" {
		t.Fatalf("capacity err = %v", err)
	}
	if _, err := seatActions(tx).UpdateSettings(context.Background(), 9007199254740993, 9007199254740994, UpdateSettingsRequest{
		BaseRevision: 8, Capacity: intPtr(10),
	}); err != nil {
		t.Fatal(err)
	}
	if tx.room.Capacity != 10 {
		t.Fatalf("capacity = %d", tx.room.Capacity)
	}
}

func TestSettingsRoutesWireContract(t *testing.T) {
	tx, _ := seatFixture()
	router := newMembershipRouter(t, seatActions(tx), 9007199254740994)

	recorder := doJSON(router, http.MethodGet, "/api/party/rooms/9007199254740993", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = doJSON(router, http.MethodPatch, "/api/party/rooms/9007199254740993/settings",
		`{"baseRevision":7,"title":"新标题","unknown":1}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status=%d", recorder.Code)
	}

	recorder = doJSON(router, http.MethodPatch, "/api/party/rooms/9007199254740993/settings",
		`{"title":"新标题"}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("missing baseRevision status=%d", recorder.Code)
	}

	recorder = doJSON(router, http.MethodPatch, "/api/party/rooms/9007199254740993/settings",
		`{"baseRevision":7,"title":"新标题"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "新标题") {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func strPtr(value string) *string { return &value }

func intPtr(value int) *int { return &value }
