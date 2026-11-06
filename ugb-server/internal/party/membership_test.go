package party

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"golang.org/x/crypto/bcrypt"
)

type fakeMembershipTx struct {
	room          *legacy.PartyRoom
	members       map[int64]*legacy.PartyMember
	seats         map[int64]*legacy.PartySeat
	audits        []legacy.PartyAuditEvent
	nextID        int64
	auditNextID   int64
	failOn        string
	dupOnCreate   bool
	dupWinner     *legacy.PartyMember
	category      *legacy.PartyCategory
	wallpaperURL  *string
}

func newFakeTx(room *legacy.PartyRoom) *fakeMembershipTx {
	return &fakeMembershipTx{room: room, members: map[int64]*legacy.PartyMember{}, seats: map[int64]*legacy.PartySeat{}, nextID: 100}
}

func (f *fakeMembershipTx) addMember(member *legacy.PartyMember) *legacy.PartyMember {
	f.nextID++
	stored := *member
	stored.ID = f.nextID
	f.members[stored.ID] = &stored
	return &stored
}

func (f *fakeMembershipTx) LockRoom(_ context.Context, roomID int64) (*legacy.PartyRoom, error) {
	if f.room == nil || f.room.ID != roomID {
		return nil, errRoomNotFound
	}
	room := *f.room
	return &room, nil
}

func (f *fakeMembershipTx) member(_ context.Context, roomID, userID int64, status string) (*legacy.PartyMember, error) {
	for _, member := range f.members {
		if member.RoomID == roomID && member.UserID == userID && (status == "" || member.Status == status) {
			found := *member
			return &found, nil
		}
	}
	return nil, nil
}

func (f *fakeMembershipTx) ActiveMember(ctx context.Context, roomID, userID int64) (*legacy.PartyMember, error) {
	return f.member(ctx, roomID, userID, "ACTIVE")
}

func (f *fakeMembershipTx) AnyMember(ctx context.Context, roomID, userID int64) (*legacy.PartyMember, error) {
	return f.member(ctx, roomID, userID, "")
}

func (f *fakeMembershipTx) CountActiveMembers(_ context.Context, roomID int64) (int64, error) {
	var count int64
	for _, member := range f.members {
		if member.RoomID == roomID && member.Status == "ACTIVE" {
			count++
		}
	}
	return count, nil
}

func (f *fakeMembershipTx) CreateMember(_ context.Context, member *legacy.PartyMember) error {
	if f.failOn == "CreateMember" {
		return errors.New("db down")
	}
	if f.dupOnCreate {
		if f.dupWinner != nil {
			return errMemberDuplicate
		}
		return errMemberDuplicate
	}
	stored := f.addMember(member)
	member.ID = stored.ID
	return nil
}

func (f *fakeMembershipTx) UpdateMember(_ context.Context, member *legacy.PartyMember) error {
	if f.failOn == "UpdateMember" {
		return errors.New("db down")
	}
	stored, ok := f.members[member.ID]
	if !ok {
		return errors.New("member row vanished")
	}
	*stored = *member
	return nil
}

func (f *fakeMembershipTx) SeatByOccupant(_ context.Context, roomID, memberID int64) (*legacy.PartySeat, error) {
	for _, seat := range f.seats {
		if seat.RoomID == roomID && seat.OccupantMemberID != nil && *seat.OccupantMemberID == memberID {
			found := *seat
			return &found, nil
		}
	}
	return nil, nil
}

func (f *fakeMembershipTx) ReleaseSeat(_ context.Context, seatID int64) error {
	seat, ok := f.seats[seatID]
	if !ok {
		return errors.New("seat vanished")
	}
	seat.OccupantMemberID = nil
	seat.OccupiedAt = nil
	seat.Muted = false
	return nil
}

func (f *fakeMembershipTx) ClearRoomSeats(_ context.Context, roomID int64) error {
	for _, seat := range f.seats {
		if seat.RoomID == roomID {
			seat.OccupantMemberID = nil
			seat.OccupiedAt = nil
			seat.Muted = false
		}
	}
	return nil
}

func (f *fakeMembershipTx) LeaveActiveMembers(_ context.Context, roomID int64, leftAt time.Time) error {
	for _, member := range f.members {
		if member.RoomID == roomID && member.Status == "ACTIVE" {
			member.Status = "LEFT"
			member.HandRaised = false
			member.RoomMuted = false
			member.LeftAt = &leftAt
			member.UpdatedAt = leftAt
		}
	}
	return nil
}

func (f *fakeMembershipTx) BumpRevision(_ context.Context, roomID int64) (int, error) {
	if f.failOn == "BumpRevision" {
		return 0, errors.New("db down")
	}
	f.room.Revision++
	return f.room.Revision, nil
}

func (f *fakeMembershipTx) CloseRoom(_ context.Context, roomID int64, closedAt time.Time) (int, error) {
	if f.failOn == "CloseRoom" {
		return 0, errors.New("db down")
	}
	f.room.Status = "CLOSED"
	f.room.ClosedAt = &closedAt
	f.room.Revision++
	return f.room.Revision, nil
}

func (f *fakeMembershipTx) AppendAudit(_ context.Context, event legacy.PartyAuditEvent) error {
	if f.failOn == "AppendAudit" {
		return errors.New("db down")
	}
	f.auditNextID++
	event.ID = f.auditNextID
	f.audits = append(f.audits, event)
	return nil
}

func (f *fakeMembershipTx) EventsAfter(_ context.Context, roomID, afterID int64, limit int) ([]EventRow, error) {
	rows := make([]EventRow, 0)
	for _, event := range f.audits {
		if event.RoomID != roomID || event.ID <= afterID {
			continue
		}
		row := EventRow{PartyAuditEvent: event}
		if event.OperatorMemberID != nil {
			if member, ok := f.members[*event.OperatorMemberID]; ok {
				row.ActorNickname = fmt.Sprintf("用户%d", member.UserID%100)
			}
		}
		if event.TargetMemberID != nil {
			if member, ok := f.members[*event.TargetMemberID]; ok {
				row.TargetNickname = fmt.Sprintf("用户%d", member.UserID%100)
			}
		}
		if event.TargetSeatID != nil {
			if seat, ok := f.seats[*event.TargetSeatID]; ok {
				row.SeatNo = &seat.SeatNo
			}
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	if afterID <= 0 && len(rows) > limit {
		rows = rows[len(rows)-limit:]
	}
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (f *fakeMembershipTx) SeatByNumber(_ context.Context, roomID int64, seatNo int) (*legacy.PartySeat, error) {
	for _, seat := range f.seats {
		if seat.RoomID == roomID && seat.SeatNo == seatNo {
			found := *seat
			return &found, nil
		}
	}
	return nil, nil
}

func (f *fakeMembershipTx) MemberByID(_ context.Context, roomID, memberID int64) (*legacy.PartyMember, error) {
	if member, ok := f.members[memberID]; ok && member.RoomID == roomID {
		found := *member
		return &found, nil
	}
	return nil, nil
}

func (f *fakeMembershipTx) ClaimSeat(_ context.Context, seatID, memberID int64, now time.Time) (bool, error) {
	if f.failOn == "ClaimSeat" {
		return false, errors.New("db down")
	}
	seat, ok := f.seats[seatID]
	if !ok || seat.Status != "OPEN" || seat.OccupantMemberID != nil {
		return false, nil
	}
	seat.OccupantMemberID = &memberID
	seat.OccupiedAt = &now
	seat.Muted = false
	return true, nil
}

func (f *fakeMembershipTx) OccupySeat(_ context.Context, seatID, memberID int64, now time.Time) error {
	seat, ok := f.seats[seatID]
	if !ok {
		return errors.New("seat vanished")
	}
	seat.OccupantMemberID = &memberID
	seat.OccupiedAt = &now
	seat.Muted = false
	return nil
}

func (f *fakeMembershipTx) UpdateSeatStatus(_ context.Context, seatID int64, status string, _ time.Time) error {
	seat, ok := f.seats[seatID]
	if !ok {
		return errors.New("seat vanished")
	}
	seat.Status = status
	return nil
}

func (f *fakeMembershipTx) UpdateSeatMuted(_ context.Context, seatID int64, muted bool, _ time.Time) error {
	seat, ok := f.seats[seatID]
	if !ok {
		return errors.New("seat vanished")
	}
	seat.Muted = muted
	return nil
}

func (f *fakeMembershipTx) SetMemberHandRaised(_ context.Context, memberID int64, raised bool, _ time.Time) error {
	member, ok := f.members[memberID]
	if !ok {
		return errors.New("member vanished")
	}
	member.HandRaised = raised
	return nil
}

func (f *fakeMembershipTx) SetMemberRoomMuted(_ context.Context, memberID int64, muted bool, _ time.Time) error {
	member, ok := f.members[memberID]
	if !ok {
		return errors.New("member vanished")
	}
	member.RoomMuted = muted
	return nil
}

func (f *fakeMembershipTx) RoomByID(_ context.Context, roomID int64) (*legacy.PartyRoom, error) {
	if f.room == nil || f.room.ID != roomID {
		return nil, nil
	}
	room := *f.room
	return &room, nil
}

func (f *fakeMembershipTx) SeatsByRoom(_ context.Context, roomID int64) ([]SeatRow, error) {
	rows := make([]SeatRow, 0)
	for _, seat := range f.seats {
		if seat.RoomID != roomID {
			continue
		}
		row := SeatRow{PartySeat: *seat}
		if seat.OccupantMemberID != nil {
			if member, ok := f.members[*seat.OccupantMemberID]; ok {
				row.OccupantUserID = member.UserID
				row.OccupantNickname = fmt.Sprintf("用户%d", member.UserID%100)
			}
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].SeatNo < rows[j].SeatNo })
	return rows, nil
}

func (f *fakeMembershipTx) RaisedHands(_ context.Context, roomID int64) ([]HandRow, error) {
	rows := make([]HandRow, 0)
	for _, member := range f.members {
		if member.RoomID == roomID && member.Status == "ACTIVE" && member.HandRaised {
			rows = append(rows, HandRow{
				MemberID: member.ID, UserID: member.UserID,
				Nickname: fmt.Sprintf("用户%d", member.UserID%100),
			})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].MemberID < rows[j].MemberID })
	return rows, nil
}

func (f *fakeMembershipTx) CategoryByID(_ context.Context, categoryID string) (*legacy.PartyCategory, error) {
	if f.category == nil || f.category.ID != categoryID {
		return nil, nil
	}
	category := *f.category
	return &category, nil
}

func (f *fakeMembershipTx) CreateRoom(_ context.Context, room *legacy.PartyRoom) error {
	if f.failOn == "CreateRoom" {
		return errors.New("db down")
	}
	room.ID = 9007199254740000
	f.room = room
	return nil
}

func (f *fakeMembershipTx) OpenRoomsByOwner(_ context.Context, ownerUserID int64) ([]legacy.PartyRoom, error) {
	if f.room == nil || f.room.OwnerUserID != ownerUserID || f.room.Status != "OPEN" {
		return nil, nil
	}
	return []legacy.PartyRoom{*f.room}, nil
}

func (f *fakeMembershipTx) CreateSeats(_ context.Context, roomID int64, count int, now time.Time) error {
	if f.failOn == "CreateSeats" {
		return errors.New("db down")
	}
	nextSeatID := int64(1)
	for _, seat := range f.seats {
		if seat.ID >= nextSeatID {
			nextSeatID = seat.ID + 1
		}
	}
	for index := 0; index < count; index++ {
		f.seats[nextSeatID] = &legacy.PartySeat{
			ID: nextSeatID, RoomID: roomID, SeatNo: index + 1, Status: "OPEN", UpdatedAt: now,
		}
		nextSeatID++
	}
	return nil
}

func (f *fakeMembershipTx) EnsureDefaultSeats(ctx context.Context, roomID int64, now time.Time) error {
	have := map[int]struct{}{}
	for _, seat := range f.seats {
		if seat.RoomID == roomID {
			have[seat.SeatNo] = struct{}{}
		}
	}
	missing := 0
	for seatNo := 1; seatNo <= 8; seatNo++ {
		if _, ok := have[seatNo]; !ok {
			missing++
		}
	}
	if missing == 0 {
		return nil
	}
	// CreateSeats always writes 1..count; for sparse holes fill one-by-one.
	nextSeatID := int64(1)
	for _, seat := range f.seats {
		if seat.ID >= nextSeatID {
			nextSeatID = seat.ID + 1
		}
	}
	for seatNo := 1; seatNo <= 8; seatNo++ {
		if _, ok := have[seatNo]; ok {
			continue
		}
		f.seats[nextSeatID] = &legacy.PartySeat{
			ID: nextSeatID, RoomID: roomID, SeatNo: seatNo, Status: "OPEN", UpdatedAt: now,
		}
		nextSeatID++
	}
	return nil
}

func (f *fakeMembershipTx) UserProfile(_ context.Context, userID int64) (*UserProfileSummary, error) {
	for _, member := range f.members {
		if member.UserID == userID {
			return &UserProfileSummary{
				UserID: userID, Nickname: fmt.Sprintf("用户%d", userID%100),
			}, nil
		}
	}
	return &UserProfileSummary{UserID: userID, Nickname: fmt.Sprintf("用户%d", userID%100)}, nil
}

func (f *fakeMembershipTx) UpdateRoomFields(_ context.Context, roomID int64, fields map[string]any) error {
	if f.failOn == "UpdateRoomFields" {
		return errors.New("db down")
	}
	if f.room == nil || f.room.ID != roomID {
		return errors.New("room vanished")
	}
	if v, ok := fields["title"]; ok {
		f.room.Title = v.(string)
	}
	if v, ok := fields["announcement"]; ok {
		if v == nil {
			f.room.Announcement = nil
		} else {
			value := v.(string)
			f.room.Announcement = &value
		}
	}
	if v, ok := fields["visibility"]; ok {
		f.room.Visibility = v.(string)
	}
	if v, ok := fields["passwordHash"]; ok {
		if v == nil {
			f.room.PasswordHash = nil
		} else {
			value := v.(string)
			f.room.PasswordHash = &value
		}
	}
	if v, ok := fields["capacity"]; ok {
		f.room.Capacity = v.(int)
	}
	if v, ok := fields["coverUrl"]; ok {
		if v == nil {
			f.room.CoverURL = nil
		} else {
			value := v.(string)
			f.room.CoverURL = &value
		}
	}
	return nil
}

func (f *fakeMembershipTx) PreviewMembers(_ context.Context, roomID int64, limit int) ([]previewUserRow, error) {
	rows := make([]previewUserRow, 0)
	for _, member := range f.members {
		if member.RoomID == roomID && member.Status == "ACTIVE" {
			rows = append(rows, previewUserRow{
				UserID: member.UserID, Nickname: fmt.Sprintf("用户%d", member.UserID%100),
			})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].UserID < rows[j].UserID })
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (f *fakeMembershipTx) RoomExtra(_ context.Context, _ int64) (*roomExtraRow, error) {
	if f.wallpaperURL == nil {
		return nil, nil
	}
	url := *f.wallpaperURL
	return &roomExtraRow{RoomID: f.room.ID, WallpaperURL: &url}, nil
}

func (f *fakeMembershipTx) UpsertRoomExtra(_ context.Context, roomID int64, wallpaperURL *string, _ time.Time) error {
	if f.room == nil || f.room.ID != roomID {
		return errors.New("room vanished")
	}
	if wallpaperURL == nil {
		f.wallpaperURL = nil
		return nil
	}
	v := *wallpaperURL
	f.wallpaperURL = &v
	return nil
}

type fakeMembershipStore struct{ tx *fakeMembershipTx }

func (f fakeMembershipStore) Transact(_ context.Context, fn func(tx membershipTx) error) error {
	return fn(f.tx)
}

func openRoom() *legacy.PartyRoom {
	return &legacy.PartyRoom{
		ID: 9007199254740993, OwnerUserID: 9007199254740994, Title: "测试房", Category: "MUSIC",
		Status: "OPEN", Visibility: "PUBLIC", Capacity: 20, SeatCount: 8,
		RTCRoomKey: "rtc-9007199254740993", Revision: 7,
	}
}

func joinService(tx *fakeMembershipTx) *Service {
	return &Service{store: &fakeStore{}, membership: fakeMembershipStore{tx: tx}}
}

func serviceErrorCode(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	var domain *serviceError
	if !errors.As(err, &domain) {
		t.Fatalf("unexpected non-service error: %v", err)
	}
	return domain.errorCode
}

func TestJoinCreatesMemberWithBigIDsAndAudit(t *testing.T) {
	tx := newFakeTx(openRoom())
	snapshot, err := joinService(tx).Join(context.Background(), 9007199254740993, 9007199254740995, "")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.RoomID != "9007199254740993" || snapshot.MemberID == "" || snapshot.RTCRoomKey != "rtc-9007199254740993" {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	if snapshot.Role != "MEMBER" || snapshot.MemberStatus != "ACTIVE" || snapshot.RoomStatus != "OPEN" || snapshot.Revision != 8 {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	if snapshot.JoinedAt == nil {
		t.Fatal("joinedAt missing")
	}
	if len(tx.audits) != 1 || tx.audits[0].Action != "MEMBER_JOINED" || tx.audits[0].MetadataJSON != "{}" {
		t.Fatalf("audits = %#v", tx.audits)
	}
}

func TestJoinIdempotentForActiveMember(t *testing.T) {
	tx := newFakeTx(openRoom())
	service := joinService(tx)
	first, err := service.Join(context.Background(), 9007199254740993, 9007199254740995, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Join(context.Background(), 9007199254740993, 9007199254740995, "")
	if err != nil {
		t.Fatal(err)
	}
	if first.MemberID != second.MemberID || second.Revision != first.Revision {
		t.Fatalf("idempotent join changed state: %#v vs %#v", first, second)
	}
	if len(tx.audits) != 1 || tx.room.Revision != 8 {
		t.Fatalf("audits=%d revision=%d", len(tx.audits), tx.room.Revision)
	}
}

func TestJoinRestoresLeftMemberAndForcesOwnerRole(t *testing.T) {
	tx := newFakeTx(openRoom())
	leftAt := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	// A former member with stale flags returns; the room owner rejoining is forced back to OWNER.
	tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740994, Role: "MEMBER",
		Status: "LEFT", HandRaised: true, RoomMuted: true, JoinedAt: leftAt, LeftAt: &leftAt})
	snapshot, err := joinService(tx).Join(context.Background(), 9007199254740993, 9007199254740994, "")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Role != "OWNER" || snapshot.MemberStatus != "ACTIVE" {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	for _, member := range tx.members {
		if member.HandRaised || member.RoomMuted || member.LeftAt != nil || member.Status != "ACTIVE" {
			t.Fatalf("restored member = %#v", member)
		}
	}
	if tx.audits[0].MetadataJSON != `{"rejoined":true}` {
		t.Fatalf("audit metadata = %s", tx.audits[0].MetadataJSON)
	}
}

func TestJoinEnforcesCapacityAndClosedAndMissingRooms(t *testing.T) {
	tx := newFakeTx(openRoom())
	tx.room.Capacity = 1
	tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 42, Role: "MEMBER", Status: "ACTIVE"})
	service := joinService(tx)
	if _, err := service.Join(context.Background(), 9007199254740993, 9007199254740995, ""); serviceErrorCode(t, err) != "PARTY_ROOM_FULL" {
		t.Fatalf("err = %v", err)
	}

	closed := openRoom()
	closed.Status = "CLOSED"
	if _, err := joinService(newFakeTx(closed)).Join(context.Background(), closed.ID, 9007199254740995, ""); serviceErrorCode(t, err) != "PARTY_ROOM_NOT_OPEN" {
		t.Fatalf("err = %v", err)
	}

	if _, err := joinService(newFakeTx(nil)).Join(context.Background(), 1, 2, ""); serviceErrorCode(t, err) != "PARTY_ROOM_NOT_FOUND" {
		t.Fatalf("err = %v", err)
	}
}

func TestJoinVerifiesPrivateRoomPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("party123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	hashed := string(hash)
	private := openRoom()
	private.Visibility = "PRIVATE"
	private.PasswordHash = &hashed
	service := joinService(newFakeTx(private))

	if _, err := service.Join(context.Background(), private.ID, 9007199254740995, ""); serviceErrorCode(t, err) != "PARTY_ROOM_FORBIDDEN" {
		t.Fatalf("empty password err = %v", err)
	}
	if _, err := service.Join(context.Background(), private.ID, 9007199254740995, "wrong"); serviceErrorCode(t, err) != "PARTY_ROOM_FORBIDDEN" {
		t.Fatalf("wrong password err = %v", err)
	}
	if _, err := service.Join(context.Background(), private.ID, 9007199254740995, "party123"); err != nil {
		t.Fatalf("correct password err = %v", err)
	}
}

func TestJoinDuplicateKeyFallsBackToIdempotent(t *testing.T) {
	tx := newFakeTx(openRoom())
	winner := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740995, Role: "MEMBER", Status: "ACTIVE"})
	tx.dupOnCreate = true
	tx.dupWinner = winner
	snapshot, err := joinService(tx).Join(context.Background(), 9007199254740993, 9007199254740995, "")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.MemberID == "" || snapshot.MemberStatus != "ACTIVE" {
		t.Fatalf("snapshot = %#v", snapshot)
	}
}

func TestJoinDatabaseErrorPropagatesAsUnknown(t *testing.T) {
	tx := newFakeTx(openRoom())
	tx.failOn = "CreateMember"
	_, err := joinService(tx).Join(context.Background(), 9007199254740993, 9007199254740995, "")
	var domain *serviceError
	if err == nil || errors.As(err, &domain) {
		t.Fatalf("expected raw store error, got %v", err)
	}
}

func TestLeaveIsIdempotentWithoutMembership(t *testing.T) {
	tx := newFakeTx(openRoom())
	snapshot, err := joinService(tx).Leave(context.Background(), 9007199254740993, 9007199254740995)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.MemberStatus != "LEFT" || snapshot.Revision != 7 || len(tx.audits) != 0 {
		t.Fatalf("snapshot = %#v audits=%d", snapshot, len(tx.audits))
	}
}

func TestLeaveReleasesSeatAndWritesAudits(t *testing.T) {
	tx := newFakeTx(openRoom())
	member := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740995, Role: "MEMBER", Status: "ACTIVE"})
	occupant := member.ID
	occupiedAt := time.Date(2026, 9, 16, 7, 0, 0, 0, time.UTC)
	tx.seats[1] = &legacy.PartySeat{ID: 1, RoomID: 9007199254740993, SeatNo: 2, OccupantMemberID: &occupant, Status: "OPEN", Muted: true, OccupiedAt: &occupiedAt}

	snapshot, err := joinService(tx).Leave(context.Background(), 9007199254740993, 9007199254740995)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.MemberStatus != "LEFT" || snapshot.Revision != 8 {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	seat := tx.seats[1]
	if seat.OccupantMemberID != nil || seat.OccupiedAt != nil || seat.Muted {
		t.Fatalf("seat not released: %#v", seat)
	}
	actions := []string{tx.audits[0].Action, tx.audits[1].Action}
	if actions[0] != "SEAT_RELEASED" || actions[1] != "MEMBER_LEFT" {
		t.Fatalf("audits = %#v", tx.audits)
	}
	stored := tx.members[member.ID]
	if stored.Status != "LEFT" || stored.HandRaised || stored.RoomMuted || stored.LeftAt == nil {
		t.Fatalf("member = %#v", stored)
	}
}

func TestLeaveRejectsOwner(t *testing.T) {
	tx := newFakeTx(openRoom())
	tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740994, Role: "OWNER", Status: "ACTIVE"})
	if _, err := joinService(tx).Leave(context.Background(), 9007199254740993, 9007199254740994); serviceErrorCode(t, err) != "PARTY_MEMBER_STATE_INVALID" {
		t.Fatalf("err = %v", err)
	}
}

func TestCloseRequiresOwnerAndClearsEverything(t *testing.T) {
	tx := newFakeTx(openRoom())
	owner := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740994, Role: "OWNER", Status: "ACTIVE"})
	listener := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740995, Role: "MEMBER", Status: "ACTIVE", HandRaised: true})
	listenerID := listener.ID
	tx.seats[1] = &legacy.PartySeat{ID: 1, RoomID: 9007199254740993, SeatNo: 1, OccupantMemberID: &listenerID, Status: "OPEN", OccupiedAt: &listener.JoinedAt}

	service := joinService(tx)
	if _, err := service.Close(context.Background(), 9007199254740993, 999); serviceErrorCode(t, err) != "PARTY_ROOM_OWNER_REQUIRED" {
		t.Fatalf("non-owner err = %v", err)
	}

	snapshot, err := service.Close(context.Background(), 9007199254740993, 9007199254740994)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.RoomStatus != "CLOSED" || snapshot.Revision != 8 || snapshot.MemberID != "" {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	for _, member := range tx.members {
		if member.Status != "LEFT" || member.HandRaised || member.RoomMuted || member.LeftAt == nil {
			t.Fatalf("member after close = %#v", member)
		}
	}
	for _, seat := range tx.seats {
		if seat.OccupantMemberID != nil || seat.OccupiedAt != nil || seat.Muted {
			t.Fatalf("seat after close = %#v", seat)
		}
	}
	if tx.room.ClosedAt == nil || tx.room.Status != "CLOSED" {
		t.Fatalf("room = %#v", tx.room)
	}
	if len(tx.audits) != 1 || tx.audits[0].Action != "ROOM_CLOSED" || tx.audits[0].OperatorMemberID == nil || *tx.audits[0].OperatorMemberID != owner.ID {
		t.Fatalf("audits = %#v", tx.audits)
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	closedAt := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	closed := openRoom()
	closed.Status = "CLOSED"
	closed.ClosedAt = &closedAt
	tx := newFakeTx(closed)
	snapshot, err := joinService(tx).Close(context.Background(), closed.ID, 9007199254740994)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.RoomStatus != "CLOSED" || snapshot.Revision != 7 || len(tx.audits) != 0 {
		t.Fatalf("snapshot = %#v audits=%d", snapshot, len(tx.audits))
	}
}

func newMembershipRouter(t *testing.T, service *Service, userID int64) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(response.RequestIDKey, "req-membership")
		c.Set("auth.identity", auth.Identity{ID: userID, Role: "USER"})
		c.Next()
	})
	Register(router, service, func(c *gin.Context) { c.Next() })
	return router
}

func doJSON(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	var request *http.Request
	if body == "" {
		request = httptest.NewRequest(method, path, nil)
	} else {
		request = httptest.NewRequest(method, path, bytes.NewBufferString(body))
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestMembershipRoutesWireContract(t *testing.T) {
	tx := newFakeTx(openRoom())
	service := joinService(tx)
	router := newMembershipRouter(t, service, 9007199254740995)

	recorder := doJSON(router, http.MethodPost, "/api/party/rooms/not-a-number/join", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var failure struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &failure); err != nil {
		t.Fatal(err)
	}
	if failure.Error.Code != "PARTY_ROOM_ID_INVALID" {
		t.Fatalf("error body = %s", recorder.Body.String())
	}

	for _, path := range []string{"/api/party/rooms/0/join", "/api/party/rooms/01/join", "/api/party/rooms/-1/join", "/api/party/rooms/9223372036854775808/join"} {
		if recorder = doJSON(router, http.MethodPost, path, ""); recorder.Code != http.StatusBadRequest {
			t.Fatalf("path %s status=%d", path, recorder.Code)
		}
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/join", `{"unknown":1}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/join", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("join status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var success struct {
		Data struct {
			RoomID       string `json:"roomId"`
			MemberID     string `json:"memberId"`
			MemberStatus string `json:"memberStatus"`
		} `json:"data"`
		Meta struct {
			RequestID string `json:"requestId"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &success); err != nil {
		t.Fatal(err)
	}
	if success.Data.RoomID != "9007199254740993" || success.Data.MemberID == "" || success.Data.MemberStatus != "ACTIVE" || success.Meta.RequestID != "req-membership" {
		t.Fatalf("join envelope = %s", recorder.Body.String())
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/leave", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("leave status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	// Repeated leave stays idempotent even without any membership row.
	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/leave", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("second leave status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	// A non-owner close must surface the shared 403 envelope.
	other := newFakeTx(openRoom())
	otherRouter := newMembershipRouter(t, joinService(other), 42)
	recorder = doJSON(otherRouter, http.MethodPost, "/api/party/rooms/9007199254740993/close", "")
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("close status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestBarrageWritesAuditAndValidates(t *testing.T) {
	tx := newFakeTx(openRoom())
	owner := tx.addMember(&legacy.PartyMember{RoomID: tx.room.ID, UserID: 9007199254740994, Role: "OWNER", Status: "ACTIVE"})
	service := joinService(tx)

	created, err := service.Barrage(context.Background(), tx.room.ID, 9007199254740994, "  大家好  ")
	if err != nil {
		t.Fatalf("barrage: %v", err)
	}
	if created.Action != "BARRAGE" {
		t.Fatalf("action = %s", created.Action)
	}
	if len(tx.audits) != 1 || tx.audits[0].Action != "BARRAGE" {
		t.Fatalf("audit rows = %+v", tx.audits)
	}
	if tx.audits[0].OperatorMemberID == nil || *tx.audits[0].OperatorMemberID != owner.ID {
		t.Fatalf("operator member id mismatch: %+v", tx.audits[0])
	}
	var metadata struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(tx.audits[0].MetadataJSON), &metadata); err != nil {
		t.Fatal(err)
	}
	if metadata.Text != "大家好" {
		t.Fatalf("text = %q", metadata.Text)
	}
	// 渲染文案由 eventText 产出（昵称来自 JOIN）。
	row := EventRow{PartyAuditEvent: legacy.PartyAuditEvent{Action: "BARRAGE", MetadataJSON: tx.audits[0].MetadataJSON}, ActorNickname: "用户1234"}
	if got := eventText(row); got != "用户1234：大家好" {
		t.Fatalf("eventText = %q", got)
	}

	if _, err := service.Barrage(context.Background(), tx.room.ID, 9007199254740994, strings.Repeat("长", 61)); serviceErrorCode(t, err) != "VALIDATION_FAILED" {
		t.Fatalf("oversize error = %v", err)
	}
	if _, err := service.Barrage(context.Background(), tx.room.ID, 9007199254740994, "   "); serviceErrorCode(t, err) != "VALIDATION_FAILED" {
		t.Fatalf("blank error = %v", err)
	}
	// 非 ACTIVE 成员禁言。
	if _, err := service.Barrage(context.Background(), tx.room.ID, 42, "hi"); serviceErrorCode(t, err) != "PARTY_MEMBER_REQUIRED" {
		t.Fatalf("stranger error = %v", err)
	}
	// 关房拒发。
	closed := openRoom()
	closed.Status = "CLOSED"
	txClosed := newFakeTx(closed)
	txClosed.addMember(&legacy.PartyMember{RoomID: closed.ID, UserID: 9007199254740994, Role: "OWNER", Status: "ACTIVE"})
	if _, err := joinService(txClosed).Barrage(context.Background(), closed.ID, 9007199254740994, "hi"); serviceErrorCode(t, err) != "PARTY_ROOM_NOT_OPEN" {
		t.Fatalf("closed room error = %v", err)
	}
}
