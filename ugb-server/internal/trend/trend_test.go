package trend

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/yougeban/ugb-server/internal/geo"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type fakeStore struct {
	trends        map[int64]*ugb.Trend
	likes         map[int64]map[int64]bool
	comments      map[int64][]ugb.TrendComment
	profileCities map[int64]string
	nextID        int64
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		trends: map[int64]*ugb.Trend{}, likes: map[int64]map[int64]bool{},
		comments: map[int64][]ugb.TrendComment{}, profileCities: map[int64]string{}, nextID: 100,
	}
}

func (f *fakeStore) Feed(ctx context.Context, beforeID int64, limit int) ([]FeedRow, error) {
	rows := make([]FeedRow, 0)
	for _, t := range f.trends {
		if beforeID == 0 || t.ID < beforeID {
			rows = append(rows, FeedRow{Trend: *t, Nickname: "测试用户"})
		}
	}
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (f *fakeStore) TrendByID(_ context.Context, id int64) (*ugb.Trend, error) {
	if t, ok := f.trends[id]; ok && t.Status == "NORMAL" {
		cp := *t
		return &cp, nil
	}
	return nil, nil
}

func (f *fakeStore) Insert(_ context.Context, trend *ugb.Trend) error {
	f.nextID++
	trend.ID = f.nextID
	cp := *trend
	f.trends[trend.ID] = &cp
	return nil
}

func (f *fakeStore) CountActiveByUser(_ context.Context, userID int64) (int64, error) {
	var n int64
	for _, t := range f.trends {
		if t.UserID == userID && t.Status == "NORMAL" {
			n++
		}
	}
	return n, nil
}

func (f *fakeStore) AuthorProfileCity(_ context.Context, userID int64) (string, error) {
	if f.profileCities == nil {
		return "", nil
	}
	return f.profileCities[userID], nil
}

func (f *fakeStore) PurgeOwn(_ context.Context, trendID, userID int64, _ string) error {
	t, ok := f.trends[trendID]
	if !ok || t.Status != "NORMAL" {
		return errTrendAbsent
	}
	if t.UserID != userID {
		return errForbidden
	}
	delete(f.trends, trendID)
	delete(f.likes, trendID)
	delete(f.comments, trendID)
	return nil
}

func (f *fakeStore) Liked(_ context.Context, trendID, userID int64) (bool, error) {
	return f.likes[trendID][userID], nil
}

func (f *fakeStore) LikedBatch(_ context.Context, trendIDs []int64, userID int64) (map[int64]bool, error) {
	out := map[int64]bool{}
	for _, id := range trendIDs {
		if f.likes[id][userID] {
			out[id] = true
		}
	}
	return out, nil
}

func (f *fakeStore) FollowingBatch(_ context.Context, authorIDs []int64, viewerID int64) (map[int64]bool, error) {
	return map[int64]bool{}, nil
}

func (f *fakeStore) ReconcileLikesCount(_ context.Context, trendID int64) error {
	if t, ok := f.trends[trendID]; ok {
		t.LikesCount = len(f.likes[trendID])
	}
	return nil
}

func (f *fakeStore) Like(_ context.Context, trendID, userID int64) (bool, error) {
	if f.likes[trendID] == nil {
		f.likes[trendID] = map[int64]bool{}
	}
	if f.likes[trendID][userID] {
		return false, nil
	}
	f.likes[trendID][userID] = true
	if t, ok := f.trends[trendID]; ok {
		t.LikesCount++
	}
	return true, nil
}

func (f *fakeStore) Unlike(_ context.Context, trendID, userID int64) (bool, error) {
	if !f.likes[trendID][userID] {
		return false, nil
	}
	delete(f.likes[trendID], userID)
	if t, ok := f.trends[trendID]; ok && t.LikesCount > 0 {
		t.LikesCount--
	}
	return true, nil
}

func (f *fakeStore) CountLikes(_ context.Context, trendID int64) (int, error) {
	return len(f.likes[trendID]), nil
}

func (f *fakeStore) Likers(_ context.Context, trendID int64, limit int) ([]LikerRow, error) {
	rows := make([]LikerRow, 0)
	for uid := range f.likes[trendID] {
		rows = append(rows, LikerRow{UserID: uid, Nickname: "测试用户"})
		if len(rows) >= limit {
			break
		}
	}
	return rows, nil
}

func (f *fakeStore) Comments(_ context.Context, trendID int64, _ int) ([]CommentRow, error) {
	rows := make([]CommentRow, 0)
	for _, c := range f.comments[trendID] {
		rows = append(rows, CommentRow{TrendComment: c, Nickname: "测试用户"})
	}
	return rows, nil
}

func (f *fakeStore) CommentByID(_ context.Context, id int64) (*ugb.TrendComment, error) {
	for _, list := range f.comments {
		for i := range list {
			if list[i].ID == id && list[i].Status == "NORMAL" {
				cp := list[i]
				return &cp, nil
			}
		}
	}
	return nil, nil
}

func (f *fakeStore) InsertComment(_ context.Context, comment *ugb.TrendComment) error {
	f.nextID++
	comment.ID = f.nextID
	if comment.Status == "" {
		comment.Status = "NORMAL"
	}
	f.comments[comment.TrendID] = append(f.comments[comment.TrendID], *comment)
	return nil
}

func (f *fakeStore) BumpCounters(_ context.Context, trendID int64, _, comments int) error {
	if t, ok := f.trends[trendID]; ok {
		t.CommentsCount += comments
	}
	return nil
}

func (f *fakeStore) feed(ctx context.Context, beforeID int64, limit int, filter feedFilter) ([]FeedRow, error) {
	rows, _ := f.Feed(ctx, beforeID, limit)
	filtered := make([]FeedRow, 0, len(rows))
	for _, r := range rows {
		if filter.AuthorID > 0 && r.UserID != filter.AuthorID {
			continue
		}
		if filter.Topic != "" && !strings.Contains(r.Content, "#"+filter.Topic+"#") {
			continue
		}
		if filter.City != "" && filter.AuthorID == 0 {
			if !geo.FeedCityMatch(deref(r.City), filter.City) {
				continue
			}
		}
		filtered = append(filtered, r)
	}
	return filtered, nil
}

func (f *fakeStore) TopicInfo(_ context.Context, _ string) (int64, string, error) {
	return 0, "", nil
}

func (f *fakeStore) Topics(_ context.Context, _ int) ([]TopicRow, error) {
	rows := make([]TopicRow, 0)
	for _, t := range f.trends {
		rows = append(rows, TopicRow{TrendID: t.ID, Content: t.Content, CreatedAt: t.CreatedAt})
	}
	return rows, nil
}

func (f *fakeStore) Transact(_ context.Context, fn func(Store) error) error { return fn(f) }

func TestTrendPublishLikeCommentLifecycle(t *testing.T) {
	store := newFakeStore()
	service := NewService(store)

	item, err := service.Publish(context.Background(), 22, "第一条动态", "", "上海")
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	trendID, _ := strconv.ParseInt(item.ID, 10, 64)

	if _, err := service.Publish(context.Background(), 22, string(make([]rune, 2001)), "", ""); err != errTrendText {
		t.Fatalf("oversize error = %v", err)
	}

	count, err := service.Like(context.Background(), 22, trendID)
	if err != nil || count != 1 {
		t.Fatalf("like count=%d err=%v", count, err)
	}
	if count2, _ := service.Like(context.Background(), 22, trendID); count2 != 1 {
		t.Fatalf("double like should be idempotent, got %d", count2)
	}

	comment, err := service.Comment(context.Background(), 22, trendID, "赞一个", 0)
	if err != nil {
		t.Fatalf("comment: %v", err)
	}
	if comment.Content != "赞一个" {
		t.Fatalf("comment content = %q", comment.Content)
	}
	parentID, _ := strconv.ParseInt(comment.ID, 10, 64)
	reply, err := service.Comment(context.Background(), 33, trendID, "回复你", parentID)
	if err != nil {
		t.Fatalf("reply: %v", err)
	}
	if reply.ParentID != comment.ID || reply.ReplyToUserID != "22" {
		t.Fatalf("reply parent=%q replyTo=%q", reply.ParentID, reply.ReplyToUserID)
	}
	replyID, _ := strconv.ParseInt(reply.ID, 10, 64)
	nested, err := service.Comment(context.Background(), 22, trendID, "再回你", replyID)
	if err != nil {
		t.Fatalf("nested reply: %v", err)
	}
	if nested.ParentID != comment.ID || nested.ReplyToUserID != "33" {
		t.Fatalf("nested should hang on root: parent=%q replyTo=%q", nested.ParentID, nested.ReplyToUserID)
	}

	comments, err := service.Comments(context.Background(), trendID)
	if err != nil || len(comments) != 3 || comments[0].Nickname != "测试用户" {
		t.Fatalf("comments = %v err=%v", comments, err)
	}

	detail, detailComments, err := service.Detail(context.Background(), 22, trendID)
	if err != nil || detail.LikesCount != 1 || detail.CommentsCount != 3 || len(detailComments) != 3 {
		t.Fatalf("detail = %+v comments=%v err=%v", detail, detailComments, err)
	}

	if err := service.Delete(context.Background(), 10, trendID); err != errForbidden {
		t.Fatalf("foreign delete err = %v", err)
	}
	if err := service.Delete(context.Background(), 22, trendID); err != nil {
		t.Fatalf("own delete: %v", err)
	}
	if _, _, err := service.Detail(context.Background(), 22, trendID); err != errTrendAbsent {
		t.Fatalf("deleted detail err = %v", err)
	}
	if _, err := service.Comments(context.Background(), trendID); err != errTrendAbsent {
		t.Fatalf("deleted comments err = %v", err)
	}
	if err := service.Delete(context.Background(), 22, trendID); err != errTrendAbsent {
		t.Fatalf("second delete err = %v", err)
	}
	if store.likes[trendID] != nil || len(store.comments[trendID]) != 0 {
		t.Fatalf("cascade leftovers likes=%v comments=%v", store.likes[trendID], store.comments[trendID])
	}
}

func TestTrendCommentValidation(t *testing.T) {
	store := newFakeStore()
	service := NewService(store)
	item, _ := service.Publish(context.Background(), 22, "内容", "", "")
	trendID, _ := strconv.ParseInt(item.ID, 10, 64)
	if _, err := service.Comment(context.Background(), 22, trendID, "", 0); err != errComment {
		t.Fatalf("blank comment err = %v", err)
	}
	if _, err := service.Comment(context.Background(), 22, trendID, string(make([]rune, 201)), 0); err != errComment {
		t.Fatalf("oversize comment err = %v", err)
	}
}

func TestFeedCityFilterAndPublishNormalize(t *testing.T) {
	store := newFakeStore()
	service := NewService(store)
	hangzhou, err := service.Publish(context.Background(), 1, "杭州动态", "", "杭州市")
	if err != nil {
		t.Fatalf("publish hangzhou: %v", err)
	}
	if hangzhou.City != "杭州" {
		t.Fatalf("normalized city = %q", hangzhou.City)
	}
	if _, err := service.Publish(context.Background(), 2, "上海动态", "", "上海"); err != nil {
		t.Fatalf("publish shanghai: %v", err)
	}
	items, err := service.Feed(context.Background(), 1, 0, 20, 0, "杭州")
	if err != nil {
		t.Fatalf("feed city: %v", err)
	}
	if len(items) != 1 || items[0].City != "杭州" {
		t.Fatalf("city feed = %+v", items)
	}
	all, err := service.Feed(context.Background(), 1, 0, 20, 0, "")
	if err != nil || len(all) != 2 {
		t.Fatalf("global feed len=%d err=%v", len(all), err)
	}
	poison, err := service.Publish(context.Background(), 3, "脏城市", "", "<script>x</script>")
	if err != nil {
		t.Fatalf("publish poison: %v", err)
	}
	if poison.City != "" {
		t.Fatalf("forged city must be rejected, got %q", poison.City)
	}
	junkFeed, err := service.Feed(context.Background(), 1, 0, 20, 0, "<script>")
	if err != nil || len(junkFeed) != 0 {
		t.Fatalf("junk city filter must yield empty feed: %+v err=%v", junkFeed, err)
	}
}

func TestPublishFallsBackToProfileCity(t *testing.T) {
	store := newFakeStore()
	store.profileCities[9] = "徐州市"
	service := NewService(store)
	item, err := service.Publish(context.Background(), 9, "无GPS动态", "", "")
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if item.City != "徐州" {
		t.Fatalf("profile fallback city = %q", item.City)
	}
	items, err := service.Feed(context.Background(), 1, 0, 20, 0, "徐州")
	if err != nil || len(items) != 1 || items[0].City != "徐州" {
		t.Fatalf("city feed after profile fallback = %+v err=%v", items, err)
	}
	// GPS city wins over profile.
	store.profileCities[10] = "上海"
	gps, err := service.Publish(context.Background(), 10, "有GPS", "", "南京市")
	if err != nil || gps.City != "南京" {
		t.Fatalf("gps should win: %+v err=%v", gps, err)
	}
	// Junk profile must not stamp a city.
	store.profileCities[11] = "<script>x</script>"
	junk, err := service.Publish(context.Background(), 11, "脏资料城", "", "")
	if err != nil || junk.City != "" {
		t.Fatalf("junk profile must yield empty city: %+v err=%v", junk, err)
	}
	// authorID feed ignores city filter.
	mine, err := service.Feed(context.Background(), 1, 0, 20, 9, "上海")
	if err != nil || len(mine) != 1 || mine[0].UserID != "9" {
		t.Fatalf("author feed should ignore city: %+v err=%v", mine, err)
	}
}

func TestResolveAuthorAvatarURLPrefersUpload(t *testing.T) {
	platform := "avatar-02.png"
	upload := "avatar/2026/09/28/ee91b1904a42145bee4044bb80cdf401.jpg"
	got := resolveAuthorAvatarURL(&platform, &upload)
	if !strings.Contains(got, upload) {
		t.Fatalf("upload should win: %q", got)
	}
	if strings.Contains(got, "platform-avatars") {
		t.Fatalf("must not fall back to preset when upload exists: %q", got)
	}
	presetOnly := resolveAuthorAvatarURL(&platform, nil)
	if !strings.Contains(presetOnly, "platform-avatars/avatar-02.png") {
		t.Fatalf("preset path expected: %q", presetOnly)
	}
}

func (f *fakeStore) DeleteComment(_ context.Context, actor, trendID, commentID int64) error {
	for i, c := range f.comments[trendID] {
		if c.ID == commentID && c.UserID == actor {
			if c.Status == "NORMAL" {
				f.comments[trendID][i].Status = "DELETED"
				f.trends[trendID].CommentsCount--
			}
			return nil
		}
	}
	return errCommentAbsent
}
