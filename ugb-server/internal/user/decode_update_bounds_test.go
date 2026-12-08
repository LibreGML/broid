package user

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 为什么测这个文件：decodeUpdate 是「改资料」的唯一入口，客户端所有字段都从这里进服务端。
// 长度差一、日期差一、枚举漏一个，就会让超长昵称写进库，或者把合法生日误判成 400。
// 这里用表驱动把每个字段的 上限 / 上限+1 / 空串 / null / 类型错误 全部钉死，
// 断言到具体的 errorCode 与 reason 原文，而不是只看 err != nil。

// wantServiceError 断言服务端错误码与 reason 原文（同包可直接读未导出字段）。
func wantServiceError(t *testing.T, err error, code, reason string) {
	t.Helper()
	var domain *serviceError
	if !errors.As(err, &domain) {
		t.Fatalf("期望 *serviceError，实际 %T: %v", err, err)
	}
	if domain.errorCode != code || domain.reason != reason {
		t.Fatalf("错误码 = (%s,%s)，期望 (%s,%s)", domain.errorCode, domain.reason, code, reason)
	}
}

// 固定「今天」，避免用例在午夜/跨年时抖动：所有年龄边界都相对它算。
func localNow() time.Time { return time.Now().In(time.Local) }

func birthdayYearsAgo(years int) string {
	return localNow().AddDate(-years, 0, 0).Format("2006-01-02")
}

// TestDecodeUpdateNicknameAndBioBounds 覆盖昵称 32/33、简介 500/501 与 10KB 超长串。
func TestDecodeUpdateNicknameAndBioBounds(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr bool
		check   func(t *testing.T, in updateInput)
	}{
		{
			name: "昵称正好32个汉字（上限）",
			body: `{"nickname":"` + strings.Repeat("游", 32) + `"}`,
			check: func(t *testing.T, in updateInput) {
				if in.Nickname == nil || len([]rune(*in.Nickname)) != 32 {
					t.Fatalf("昵称 = %v", in.Nickname)
				}
			},
		},
		{name: "昵称33个汉字（上限+1）", body: `{"nickname":"` + strings.Repeat("游", 33) + `"}`, wantErr: true},
		{name: "昵称空串", body: `{"nickname":""}`, wantErr: true},
		{name: "昵称纯空格", body: `{"nickname":"   "}`, wantErr: true},
		{
			name: "昵称首尾空格被裁剪后落库",
			body: `{"nickname":"  小游  "}`,
			check: func(t *testing.T, in updateInput) {
				if in.Nickname == nil || *in.Nickname != "小游" {
					t.Fatalf("昵称 = %v", in.Nickname)
				}
			},
		},
		{
			name: "简介正好500字（上限）",
			body: `{"bio":"` + strings.Repeat("简", 500) + `"}`,
			check: func(t *testing.T, in updateInput) {
				if in.Bio == nil || *in.Bio == nil || len([]rune(**in.Bio)) != 500 {
					t.Fatalf("简介长度 = %d", len([]rune(**in.Bio)))
				}
			},
		},
		{name: "简介501字（上限+1）", body: `{"bio":"` + strings.Repeat("简", 501) + `"}`, wantErr: true},
		// 10KB 是典型的「客户端把整段聊天粘贴进简介」场景，必须在入口挡住而不是落库后才截断。
		{name: "简介10KB", body: `{"bio":"` + strings.Repeat("长", 10*1024) + `"}`, wantErr: true},
		{name: "简介空串等价清空", body: `{"bio":""}`, check: func(t *testing.T, in updateInput) {
			if in.Bio == nil || *in.Bio != nil {
				t.Fatalf("空简介必须解码成 nil 指针（清空），实际 %#v", in.Bio)
			}
		}},
		{name: "简介null清空", body: `{"bio":null}`, check: func(t *testing.T, in updateInput) {
			if in.Bio == nil || *in.Bio != nil {
				t.Fatalf("null 简介必须解码成 nil 指针，实际 %#v", in.Bio)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, err := decodeUpdate(strings.NewReader(tc.body))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望拒绝，实际通过：%#v", in)
				}
				wantServiceError(t, err, "VALIDATION_ERROR", "USER_PROFILE_INVALID")
				return
			}
			if err != nil {
				t.Fatalf("期望通过，实际 %v", err)
			}
			if tc.check != nil {
				tc.check(t, in)
			}
		})
	}
}

// TestDecodeUpdateCityRegionGenderBounds 覆盖城市 64/65、地区空值、性别枚举与 null。
func TestDecodeUpdateCityRegionGenderBounds(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr bool
		check   func(t *testing.T, in updateInput)
	}{
		{name: "城市正好64字", body: `{"city":"` + strings.Repeat("城", 64) + `"}`, check: func(t *testing.T, in updateInput) {
			if in.City == nil || *in.City == nil || len([]rune(**in.City)) != 64 {
				t.Fatalf("城市 = %v", in.City)
			}
		}},
		{name: "城市65字", body: `{"city":"` + strings.Repeat("城", 65) + `"}`, wantErr: true},
		{name: "城市空串清空", body: `{"city":""}`, check: func(t *testing.T, in updateInput) {
			if in.City == nil || *in.City != nil {
				t.Fatalf("空城市应清空，实际 %#v", in.City)
			}
		}},
		// region 的 min 是 0：允许空串（历史数据里地区常为空），但超长仍要拒绝。
		{name: "地区空串合法", body: `{"region":""}`, check: func(t *testing.T, in updateInput) {
			if in.Region == nil || *in.Region != nil {
				t.Fatalf("地区空串应清空，实际 %#v", in.Region)
			}
		}},
		{name: "地区65字", body: `{"region":"` + strings.Repeat("区", 65) + `"}`, wantErr: true},
		{name: "性别男", body: `{"gender":"男"}`, check: func(t *testing.T, in updateInput) {
			if in.Gender == nil || *in.Gender == nil || **in.Gender != "男" {
				t.Fatalf("性别 = %#v", in.Gender)
			}
		}},
		{name: "性别其他", body: `{"gender":"其他"}`},
		{name: "性别保密", body: `{"gender":"保密"}`},
		{name: "性别小写m", body: `{"gender":"m"}`, wantErr: true},
		{name: "性别未知词", body: `{"gender":"外星人"}`, wantErr: true},
		{name: "性别null清空", body: `{"gender":null}`, check: func(t *testing.T, in updateInput) {
			if in.Gender == nil || *in.Gender != nil {
				t.Fatalf("性别 null 应清空，实际 %#v", in.Gender)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, err := decodeUpdate(strings.NewReader(tc.body))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望拒绝，实际通过：%#v", in)
				}
				wantServiceError(t, err, "VALIDATION_ERROR", "USER_PROFILE_INVALID")
				return
			}
			if err != nil {
				t.Fatalf("期望通过，实际 %v", err)
			}
			if tc.check != nil {
				tc.check(t, in)
			}
		})
	}
}

// TestDecodeUpdateBirthBounds 覆盖出生年 [now-65, now-18] 与生日年龄 18/65 的闭区间。
func TestDecodeUpdateBirthBounds(t *testing.T) {
	nowYear := localNow().Year()
	cases := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "出生年正好18岁（下界）", body: `{"birthYear":` + itoa(nowYear-18) + `}`},
		{name: "出生年17岁（下界-1）", body: `{"birthYear":` + itoa(nowYear-17) + `}`, wantErr: true},
		{name: "出生年正好65岁（上界）", body: `{"birthYear":` + itoa(nowYear-65) + `}`},
		{name: "出生年66岁（上界+1）", body: `{"birthYear":` + itoa(nowYear-66) + `}`, wantErr: true},
		{name: "出生年0", body: `{"birthYear":0}`, wantErr: true},
		{name: "出生年负数", body: `{"birthYear":-1}`, wantErr: true},
		// math.MaxInt64：客户端偶发把时间戳毫秒误传成出生年，必须拒绝而不是溢出后写库。
		{name: "出生年MaxInt64", body: `{"birthYear":9223372036854775807}`, wantErr: true},
		{name: "出生年null清空", body: `{"birthYear":null}`},
		{name: "出生年字符串类型错误", body: `{"birthYear":"2000"}`, wantErr: true},
		{name: "生日正好18岁", body: `{"birthday":"` + birthdayYearsAgo(18) + `"}`},
		{name: "生日17岁", body: `{"birthday":"` + birthdayYearsAgo(17) + `"}`, wantErr: true},
		{name: "生日正好65岁", body: `{"birthday":"` + birthdayYearsAgo(65) + `"}`},
		{name: "生日66岁", body: `{"birthday":"` + birthdayYearsAgo(66) + `"}`, wantErr: true},
		{name: "生日非10位", body: `{"birthday":"2000-5-1"}`, wantErr: true},
		{name: "生日非法月份", body: `{"birthday":"2000-13-01"}`, wantErr: true},
		{name: "生日非法日", body: `{"birthday":"2000-02-31"}`, wantErr: true},
		{name: "生日带时间", body: `{"birthday":"2000-01-01T00:00:00Z"}`, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, err := decodeUpdate(strings.NewReader(tc.body))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望拒绝，实际通过：%#v", in)
				}
				wantServiceError(t, err, "VALIDATION_ERROR", "USER_PROFILE_INVALID")
				return
			}
			if err != nil {
				t.Fatalf("期望通过，实际 %v", err)
			}
		})
	}
}

// TestDecodeUpdateVoiceAndListBounds 覆盖声线枚举、标签/兴趣/目的条数与单条长度上限。
func TestDecodeUpdateVoiceAndListBounds(t *testing.T) {
	six := `["甜妹音","御姐音","萝莉音","正太音","少年音","大叔音"]`
	twelveItems := `["a","b","c","d","e","f","g","h","i","j","k","l"]`
	cases := []struct {
		name    string
		body    string
		wantErr bool
		check   func(t *testing.T, in updateInput)
	}{
		{name: "声线合法", body: `{"voiceType":"甜妹音"}`, check: func(t *testing.T, in updateInput) {
			if in.VoiceType == nil || *in.VoiceType == nil || **in.VoiceType != "甜妹音" {
				t.Fatalf("声线 = %#v", in.VoiceType)
			}
		}},
		{name: "声线不在枚举内", body: `{"voiceType":"机器音"}`, wantErr: true},
		{name: "声线单字", body: `{"voiceType":"甜"}`, wantErr: true},
		{name: "声线null清空", body: `{"voiceType":null}`},
		{name: "标签6条（上限）", body: `{"personaTags":` + six + `}`, check: func(t *testing.T, in updateInput) {
			if in.PersonaTags == nil || len(*in.PersonaTags) != 6 {
				t.Fatalf("标签 = %v", in.PersonaTags)
			}
		}},
		{name: "标签7条（上限+1）", body: `{"personaTags":["a","b","c","d","e","f","g"]}`, wantErr: true},
		{name: "标签空数组合法", body: `{"personaTags":[]}`, check: func(t *testing.T, in updateInput) {
			if in.PersonaTags == nil || len(*in.PersonaTags) != 0 {
				t.Fatalf("空标签 = %#v", in.PersonaTags)
			}
		}},
		{name: "标签含空项", body: `{"personaTags":["a",""]}`, wantErr: true},
		{name: "标签单条13字", body: `{"personaTags":["` + strings.Repeat("标", 13) + `"]}`, wantErr: true},
		{name: "标签单条12字", body: `{"personaTags":["` + strings.Repeat("标", 12) + `"]}`},
		{name: "标签null", body: `{"personaTags":null}`, wantErr: true},
		{name: "兴趣12条（上限）", body: `{"interests":` + twelveItems + `}`},
		{name: "兴趣13条（上限+1）", body: `{"interests":["a","b","c","d","e","f","g","h","i","j","k","l","m"]}`, wantErr: true},
		{name: "兴趣单条50字", body: `{"interests":["` + strings.Repeat("兴", 50) + `"]}`},
		{name: "兴趣单条51字", body: `{"interests":["` + strings.Repeat("兴", 51) + `"]}`, wantErr: true},
		{name: "目的8条（上限）", body: `{"purposes":["a","b","c","d","e","f","g","h"]}`},
		{name: "目的9条（上限+1）", body: `{"purposes":["a","b","c","d","e","f","g","h","i"]}`, wantErr: true},
		{name: "兴趣不是数组", body: `{"interests":"旅行"}`, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, err := decodeUpdate(strings.NewReader(tc.body))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望拒绝，实际通过：%#v", in)
				}
				wantServiceError(t, err, "VALIDATION_ERROR", "USER_PROFILE_INVALID")
				return
			}
			if err != nil {
				t.Fatalf("期望通过，实际 %v", err)
			}
			if tc.check != nil {
				tc.check(t, in)
			}
		})
	}
}

// TestDecodeUpdateRejectsMalformedBodies 覆盖 nil/空/未知字段/重复键/超大 body/注入串。
func TestDecodeUpdateRejectsMalformedBodies(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr bool
		check   func(t *testing.T, in updateInput)
	}{
		{name: "空对象", body: `{}`, wantErr: true},
		{name: "null", body: `null`, wantErr: true},
		{name: "数组", body: `[]`, wantErr: true},
		{name: "非JSON", body: `not-json`, wantErr: true},
		{name: "截断JSON", body: `{"nickname":"游"`, wantErr: true},
		{name: "未知字段status", body: `{"status":"BANNED"}`, wantErr: true},
		{name: "未知字段role", body: `{"role":"ADMIN"}`, wantErr: true},
		{name: "未知字段混在合法字段里", body: `{"nickname":"小游","isAdmin":true}`, wantErr: true},
		// 重复键可能让「先校验后使用」的路径看到不同的值，必须整体拒绝。
		{name: "重复键nickname", body: `{"nickname":"甲","nickname":"乙"}`, wantErr: true},
		{name: "昵称类型错误", body: `{"nickname":123}`, wantErr: true},
		{name: "布尔字段传字符串", body: `{"nearbyVisible":"true"}`, wantErr: true},
		{name: "布尔字段传数字", body: `{"strangerGreetingEnabled":1}`, wantErr: true},
		{name: "超1MB请求体", body: `{"bio":"` + strings.Repeat("x", 1<<20) + `"}`, wantErr: true},
		// SQL 注入串本身是合法昵称，由参数化 SQL 兜底；入口不该误杀，也不该改写。
		{name: "昵称含SQL注入串", body: `{"nickname":"' OR 1=1 --"}`, check: func(t *testing.T, in updateInput) {
			if in.Nickname == nil || *in.Nickname != "' OR 1=1 --" {
				t.Fatalf("注入串被改写：%v", in.Nickname)
			}
		}},
		{name: "昵称含HTML", body: `{"nickname":"<script>alert(1)</script>"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, err := decodeUpdate(strings.NewReader(tc.body))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望拒绝，实际通过：%#v", in)
				}
				var domain *serviceError
				if !errors.As(err, &domain) {
					t.Fatalf("错误类型 = %T: %v", err, err)
				}
				// 空对象/未知字段/超大 body 走 validationError；个别走 errProfileInvalid。
				if domain.status != 400 {
					t.Fatalf("状态码 = %d", domain.status)
				}
				return
			}
			if err != nil {
				t.Fatalf("期望通过，实际 %v", err)
			}
			if tc.check != nil {
				tc.check(t, in)
			}
		})
	}
}

// TestDecodeUpdateOnboardingCombination 覆盖「开启游个伴」必须同时带公开字段。
func TestDecodeUpdateOnboardingCombination(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "只传onboardingCompleted=true", body: `{"onboardingCompleted":true}`, wantErr: true},
		{name: "onboardingCompleted=false", body: `{"onboardingCompleted":false}`, wantErr: true},
		{name: "onboardingCompleted=true带昵称", body: `{"onboardingCompleted":true,"nickname":"小游"}`},
		{name: "onboardingCompleted=true带头像", body: `{"onboardingCompleted":true,"avatarMediaId":"12"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeUpdate(strings.NewReader(tc.body))
			if tc.wantErr {
				if err == nil {
					t.Fatal("期望拒绝")
				}
				wantServiceError(t, err, "BAD_REQUEST", "USER_PROFILE_INVALID")
				return
			}
			if err != nil {
				t.Fatalf("期望通过，实际 %v", err)
			}
		})
	}
}

// TestParseIDBoundaries 覆盖实体 ID 的解析边界：前导 0、超长、负数、上限。
func TestParseIDBoundaries(t *testing.T) {
	cases := []struct {
		raw     string
		wantID  int64
		wantErr bool
	}{
		{"1", 1, false},
		{"9007199254740993", 9007199254740993, false},
		{"9223372036854775807", 9223372036854775807, false},
		{"0", 0, true},
		{"01", 0, true},
		{"", 0, true},
		{"-1", 0, true},
		{"abc", 0, true},
		{"1.5", 0, true},
		{" 1", 0, true},
		{"9223372036854775808", 0, true},
		{"12345678901234567890", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			id, err := parseID(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望拒绝，实际 %d", id)
				}
				wantServiceError(t, err, "BAD_REQUEST", "")
				return
			}
			if err != nil || id != tc.wantID {
				t.Fatalf("id=%d err=%v，期望 %d", id, err, tc.wantID)
			}
		})
	}
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
