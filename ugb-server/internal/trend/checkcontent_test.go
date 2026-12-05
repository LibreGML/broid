package trend

import "testing"

// TestCheckContentSensitive：发布/评论共用同一入口，敏感词必须被拦住。
func TestCheckContentSensitive(t *testing.T) {
	if err := CheckContent("今天天气不错"); err != nil {
		t.Fatalf("normal content rejected: %v", err)
	}
	if err := CheckContent("赌博"); err != errTrendSensitive {
		t.Fatalf("sensitive err=%v want=%v", err, errTrendSensitive)
	}
}
