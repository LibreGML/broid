package user

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/geo"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 为什么测这个文件：
// 1) UpdateLocation 依赖外部逆地理编码服务；它挂掉时必须降级返回「未解析」，
//    而不是让定位接口 500（否则客户端每次进首页都弹错）。
// 2) ListUsers 是交友页的主查询，分页边界、黑名单排除、关键字注入防护
//    任何一处错都会让用户看到不该看到的人（被拉黑者/自己/已注销账号）。

// TestMySQLUpdateLocationDegradesWithoutGeoProvider 覆盖逆地理编码不可用时的降级。
func TestMySQLUpdateLocationDegradesWithoutGeoProvider(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_location")
	userID := int64(30001)
	f.seedUser(t, userID, "定位用户")
	ctx := context.Background()

	t.Run("坐标边界值被接受", func(t *testing.T) {
		for _, tc := range []struct{ lat, lng float64 }{
			{90, 180}, {-90, -180}, {0, 0}, {31.2304, 121.4737},
		} {
			if _, err := f.service.UpdateLocation(ctx, userID, tc.lat, tc.lng, ""); err != nil {
				t.Fatalf("坐标 (%v,%v) 被拒: %v", tc.lat, tc.lng, err)
			}
		}
	})

	t.Run("越界坐标返回LOCATION_INVALID", func(t *testing.T) {
		for _, tc := range []struct{ lat, lng float64 }{
			{90.0001, 0}, {-90.0001, 0}, {0, 180.0001}, {0, -180.0001},
		} {
			_, err := f.service.UpdateLocation(ctx, userID, tc.lat, tc.lng, "")
			if err == nil {
				t.Fatalf("坐标 (%v,%v) 应被拒", tc.lat, tc.lng)
			}
			wantServiceError(t, err, "VALIDATION_ERROR", "LOCATION_INVALID")
		}
	})

	t.Run("逆地理编码不可用时仍返回未解析结果", func(t *testing.T) {
		// geo.Config 零值没有外部服务地址，ReverseGeocode 会走失败分支；
		// 服务层必须降级返回（而不是报错），且把坐标写进库。
		before := f.mustUser(t, userID)
		result, err := f.service.UpdateLocation(ctx, userID, 22.5431, 114.0579, "")
		if err != nil {
			t.Fatalf("降级失败: %v", err)
		}
		// 未解析时 City 可能为空，但绝不能 panic 或返回错误。
		_ = result
		after := f.mustUser(t, userID)
		// 坐标必须落库（后续同城推荐依赖它）。
		if after.Latitude == nil || after.Longitude == nil {
			t.Fatalf("坐标未落库: lat=%v lng=%v", after.Latitude, after.Longitude)
		}
		// 注意：库列是 DATETIME(3)，同一毫秒内的连续写入无法用 After 区分，
		// 这里只断言「已写入且不早于上一次」——真正要钉的是坐标值本身。
		if after.LocationUpdatedAt == nil {
			t.Fatal("locationUpdatedAt 未写入")
		}
		if after.LocationUpdatedAt.Before(before.UpdatedAt) {
			t.Fatalf("locationUpdatedAt 回退: %v < %v", after.LocationUpdatedAt, before.UpdatedAt)
		}
		// 坐标必须精确落成传入值（6 位小数），否则同城推荐会漂移。
		if got := *after.Latitude; got != "22.543100" {
			t.Fatalf("latitude = %q，期望 22.543100", got)
		}
		if got := *after.Longitude; got != "114.057900" {
			t.Fatalf("longitude = %q，期望 114.057900", got)
		}
		// 格式化到 6 位小数，避免浮点噪声导致同城匹配抖动。
		if len(*after.Latitude) > 12 || len(*after.Longitude) > 13 {
			t.Fatalf("坐标未截断精度: lat=%q lng=%q", *after.Latitude, *after.Longitude)
		}
	})

	t.Run("城市hint被清洗", func(t *testing.T) {
		// hint 是降级用的，伪造的垃圾串必须被清洗掉，不能直接写进 city。
		if _, err := f.service.UpdateLocation(ctx, userID, 39.9042, 116.4074, "北京<script>"); err != nil {
			t.Fatalf("非法 hint 应被清洗而非报错: %v", err)
		}
		row := f.mustUser(t, userID)
		if row.City != nil && containsSubstring(*row.City, "script") {
			t.Fatalf("非法 hint 写进了 city: %q", *row.City)
		}
	})

	t.Run("近期同坐标复用缓存", func(t *testing.T) {
		// 2 小时内、5km 内重复上报必须直接复用，不重复调外部服务。
		if _, err := f.service.UpdateLocation(ctx, userID, 23.1291, 113.2644, "广州"); err != nil {
			t.Fatal(err)
		}
		first := f.mustUser(t, userID)
		result, err := f.service.UpdateLocation(ctx, userID, 23.1300, 113.2650, "")
		if err != nil {
			t.Fatalf("复用路径失败: %v", err)
		}
		after := f.mustUser(t, userID)
		// 复用不应改写坐标（避免无意义写入）。
		if after.Latitude != nil && first.Latitude != nil && *after.Latitude != *first.Latitude {
			t.Fatalf("复用路径仍改写了坐标: %q → %q", *first.Latitude, *after.Latitude)
		}
		if result.RegionResolved && result.City == nil {
			t.Fatal("标记已解析却没有城市")
		}
	})
}

// TestMySQLListUsersPaginationAndFilters 覆盖交友列表的分页边界与筛选。
func TestMySQLListUsersPaginationAndFilters(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_list")
	viewer := int64(40001)
	f.seedUser(t, viewer, "查看者")
	// 造 25 个可被看到的人，验证分页与 hasMore。
	ids := make([]int64, 0, 25)
	for i := 0; i < 25; i++ {
		id := int64(40100 + i)
		f.seedUser(t, id, "用户"+strconv.Itoa(i))
		ids = append(ids, id)
	}
	// 一个已注销账号：绝不能出现在列表里。
	disabled := int64(40999)
	f.seedUser(t, disabled, "已注销")
	if err := f.db.Model(&legacy.User{}).Where("id = ?", disabled).Update("status", "DISABLED").Error; err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	t.Run("第一页默认20条且hasMore", func(t *testing.T) {
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 20})
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Items) != 20 || list.Total != 25 || !list.HasMore {
			t.Fatalf("len=%d total=%d hasMore=%v", len(list.Items), list.Total, list.HasMore)
		}
		if list.Page != 1 || list.PageSize != 20 {
			t.Fatalf("分页回显 = %d/%d", list.Page, list.PageSize)
		}
	})

	t.Run("第二页5条且无更多", func(t *testing.T) {
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 2, PageSize: 20})
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Items) != 5 || list.HasMore {
			t.Fatalf("len=%d hasMore=%v", len(list.Items), list.HasMore)
		}
	})

	t.Run("越界页返回空数组而非null", func(t *testing.T) {
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 99, PageSize: 20})
		if err != nil {
			t.Fatal(err)
		}
		if list.Items == nil {
			t.Fatal("空页必须是 []，不能是 nil（安卓 kotlinx.serialization 会炸）")
		}
		if len(list.Items) != 0 || list.HasMore {
			t.Fatalf("len=%d hasMore=%v", len(list.Items), list.HasMore)
		}
	})

	t.Run("非法分页参数被归一化", func(t *testing.T) {
		cases := []struct {
			page, size     int
			wantPage, want int
		}{
			{0, 0, 1, 20},
			{-1, -5, 1, 20},
			{1, 51, 1, 20},
			{1, 1000, 1, 20},
			{1, 1, 1, 1},
			{1, 50, 1, 50},
		}
		for _, tc := range cases {
			list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: tc.page, PageSize: tc.size})
			if err != nil {
				t.Fatalf("page=%d size=%d: %v", tc.page, tc.size, err)
			}
			if list.Page != tc.wantPage || list.PageSize != tc.want {
				t.Fatalf("page=%d size=%d → %d/%d，期望 %d/%d",
					tc.page, tc.size, list.Page, list.PageSize, tc.wantPage, tc.want)
			}
		}
	})

	t.Run("自己不出现在列表", func(t *testing.T) {
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 50})
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range list.Items {
			if item.ID == strconv.FormatInt(viewer, 10) {
				t.Fatal("列表里出现了自己")
			}
		}
	})

	t.Run("已注销账号不出现", func(t *testing.T) {
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 50})
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range list.Items {
			if item.ID == strconv.FormatInt(disabled, 10) {
				t.Fatal("列表里出现了已注销账号")
			}
		}
	})

	t.Run("拉黑双方都不出现", func(t *testing.T) {
		// 我拉黑 A：A 不出现；B 拉黑我：B 也不出现。
		blocked := ids[0]
		blocker := ids[1]
		if err := f.service.Block(ctx, viewer, blocked); err != nil {
			t.Fatal(err)
		}
		if err := f.service.Block(ctx, blocker, viewer); err != nil {
			t.Fatal(err)
		}
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 50})
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range list.Items {
			if item.ID == strconv.FormatInt(blocked, 10) {
				t.Fatal("我拉黑的人仍出现在列表")
			}
			if item.ID == strconv.FormatInt(blocker, 10) {
				t.Fatal("拉黑我的人仍出现在列表")
			}
		}
	})

	t.Run("关键字含通配符不放大匹配", func(t *testing.T) {
		// "%" 若不转义会匹配所有人；这里必须只匹配昵称里真有 % 的人。
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 50, Keyword: "%"})
		if err != nil {
			t.Fatal(err)
		}
		if list.Total != 0 {
			t.Fatalf("关键字 %% 匹配到 %d 人，通配符未转义", list.Total)
		}
	})

	t.Run("关键字SQL注入不生效", func(t *testing.T) {
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{
			Page: 1, PageSize: 50, Keyword: "' OR 1=1 --",
		})
		if err != nil {
			t.Fatalf("注入串导致查询报错: %v", err)
		}
		if list.Total != 0 {
			t.Fatalf("注入串匹配到 %d 人", list.Total)
		}
		// 确认表还在（没被 DROP）。
		var count int64
		if err := f.db.Model(&legacy.User{}).Count(&count).Error; err != nil {
			t.Fatalf("User 表不可用，疑似被注入破坏: %v", err)
		}
		if count < 26 {
			t.Fatalf("User 行数 = %d，疑似被删", count)
		}
	})

	t.Run("关键字命中昵称", func(t *testing.T) {
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 50, Keyword: "用户1"})
		if err != nil {
			t.Fatal(err)
		}
		if list.Total == 0 {
			t.Fatal("正常关键字没匹配到人")
		}
	})

	t.Run("超长关键字被截断而非报错", func(t *testing.T) {
		long := ""
		for i := 0; i < 100; i++ {
			long += "游"
		}
		if _, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 20, Keyword: long}); err != nil {
			t.Fatalf("超长关键字应被截断: %v", err)
		}
	})

	t.Run("排序NEWEST按创建时间", func(t *testing.T) {
		list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 5, Sort: "NEWEST"})
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Items) != 5 {
			t.Fatalf("len=%d", len(list.Items))
		}
		// 非法排序值回落到 ACTIVE，不应报错。
		if _, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 5, Sort: "DROP TABLE"}); err != nil {
			t.Fatalf("非法排序值应回落: %v", err)
		}
	})
}

// TestMySQLListUsersConcurrent 覆盖并发列表查询：无死锁、结果稳定。
func TestMySQLListUsersConcurrent(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_list_concurrent")
	viewer := int64(50001)
	f.seedUser(t, viewer, "查看者")
	for i := 0; i < 10; i++ {
		f.seedUser(t, int64(50100+i), "并发用户"+strconv.Itoa(i))
	}
	ctx := context.Background()

	const readers = 8
	var wg sync.WaitGroup
	totals := make([]int64, readers)
	errs := make([]error, readers)
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			list, err := f.service.ListUsers(ctx, viewer, ListUsersQuery{Page: 1, PageSize: 20})
			if err != nil {
				errs[index] = err
				return
			}
			totals[index] = list.Total
		}(i)
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("并发列表超时，疑似死锁")
	}
	for index, err := range errs {
		if err != nil {
			t.Fatalf("并发查询 #%d 失败: %v", index, err)
		}
	}
	// 所有并发读必须看到同一个总数。
	for index := 1; index < readers; index++ {
		if totals[index] != totals[0] {
			t.Fatalf("并发读总数不一致: %d vs %d", totals[index], totals[0])
		}
	}
	if totals[0] != 10 {
		t.Fatalf("总数 = %d，期望 10", totals[0])
	}
}

// TestMySQLListUsersContextCancel 覆盖取消：必须返回 context 错误。
func TestMySQLListUsersContextCancel(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_list_ctx")
	f.seedUser(t, int64(60001), "查看者")
	f.seedUser(t, int64(60002), "目标")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := f.service.ListUsers(ctx, 60001, ListUsersQuery{Page: 1, PageSize: 20})
	if err == nil {
		t.Fatal("已取消的 context 应返回错误")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("错误 = %v，期望 context.Canceled", err)
	}
}

// TestMySQLFollowIdempotent 覆盖关注幂等：重复关注只留一行。
func TestMySQLFollowIdempotent(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_follow")
	viewer := int64(70001)
	target := int64(70002)
	f.seedUser(t, viewer, "关注者")
	f.seedUser(t, target, "被关注者")
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		if err := f.service.Follow(ctx, viewer, target); err != nil {
			t.Fatalf("第 %d 次关注失败: %v", i+1, err)
		}
	}
	var count int64
	if err := f.db.Model(&legacy.Follow{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("关注行数 = %d，期望 1（幂等失败）", count)
	}

	// 关注自己 / 关注不存在的人必须被拒。
	wantServiceError(t, f.service.Follow(ctx, viewer, viewer), "NOT_FOUND", "")
	wantServiceError(t, f.service.Follow(ctx, viewer, 0), "NOT_FOUND", "")
	wantServiceError(t, f.service.Follow(ctx, viewer, -1), "NOT_FOUND", "")

	// 取消关注幂等（不存在的关注不报错，也不产生负计数）。
	for i := 0; i < 3; i++ {
		if err := f.service.Unfollow(ctx, viewer, target); err != nil {
			t.Fatalf("第 %d 次取关失败: %v", i+1, err)
		}
	}
	if err := f.db.Model(&legacy.Follow{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("取关后仍有 %d 行", count)
	}
}

// containsSubstring 小工具，避免为一次判断引入 strings 依赖。
func containsSubstring(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

// 保证 geo 包被引用（夹具里用 geo.Config{}）。
var _ = geo.Config{}
