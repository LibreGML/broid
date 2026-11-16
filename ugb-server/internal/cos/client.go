// Package cos uploads public images to Tencent COS and submits CI image audits.
package cos

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	tencentcos "github.com/tencentyun/cos-go-sdk-v5"
)

// 文件 ugb-server/internal/cos/client.go — 本文件职责：client（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cos/client.go
// 搜: COS CI 图片审核 回调 ParseReviewImageCallback 桶 地域 不一致 IMAGE_AUDIT_CALLBACK_SECRET COS_IMAGE_AUDIT_CALLBACK_URL BizFromObjectKey Bucket CDNBaseURL Client Config DeleteObject ExtFromMime ManagedPrefix New ObjectKey PublicURL...
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Config 结构体：配置。
type Config struct {
	SecretID     string
	SecretKey    string
	Region       string
	Bucket       string
	CDNBaseURL   string
	Enabled      bool
	SubmitAudit  bool
	CallbackURL  string // full public CI callback URL including secret path segment
}

// Client 结构体：Client（见实现）。
type Client struct {
	cfg    Config
	client *tencentcos.Client
}

// New 构造本包服务实例（类似构造方法）。
func New(cfg Config) (*Client, error) {
	cfg.SecretID = strings.TrimSpace(cfg.SecretID)
	cfg.SecretKey = strings.TrimSpace(cfg.SecretKey)
	cfg.Region = valueOr(strings.TrimSpace(cfg.Region), "ap-shanghai")
	cfg.Bucket = strings.TrimSpace(cfg.Bucket)
	if cfg.Bucket == "" {
		cfg.Bucket = "yougeban-1474147434"
	}
	cfg.CDNBaseURL = strings.TrimRight(strings.TrimSpace(cfg.CDNBaseURL), "/")
	if cfg.CDNBaseURL == "" {
		cfg.CDNBaseURL = "https://pic.jsxzygb.com"
	}
	if !cfg.Enabled || cfg.SecretID == "" || cfg.SecretKey == "" {
		return &Client{cfg: cfg}, nil
	}
	bucketURL, err := url.Parse(fmt.Sprintf("https://%s.cos.%s.myqcloud.com", cfg.Bucket, cfg.Region))
	if err != nil {
		return nil, err
	}
	ciURL, err := url.Parse(fmt.Sprintf("https://%s.ci.%s.myqcloud.com", cfg.Bucket, cfg.Region))
	if err != nil {
		return nil, err
	}
	base := &tencentcos.BaseURL{BucketURL: bucketURL, CIURL: ciURL}
	httpClient := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &tencentcos.AuthorizationTransport{
			SecretID:  cfg.SecretID,
			SecretKey: cfg.SecretKey,
		},
	}
	return &Client{cfg: cfg, client: tencentcos.NewClient(base, httpClient)}, nil
}

// Ready：就绪。
func (c *Client) Ready() bool {
	return c != nil && c.client != nil && c.cfg.Enabled
}

// Bucket：Bucket（见实现）。
func (c *Client) Bucket() string {
	if c == nil {
		return ""
	}
	return c.cfg.Bucket
}
// Region：Region（见实现）。
func (c *Client) Region() string {
	if c == nil {
		return ""
	}
	return c.cfg.Region
}
// CDNBaseURL：CDNBaseURL（见实现）。
func (c *Client) CDNBaseURL() string {
	if c == nil {
		return ""
	}
	return c.cfg.CDNBaseURL
}

// ObjectKey：ObjectKey（见实现）。
func ObjectKey(kind, ext string) string {
	ext = strings.ToLower(ext)
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	name := RandHex(16) + ext
	switch kind {
	case "trend":
		return "posts/images/" + name
	case "avatar":
		return "users/platform-avatars/" + name
	case "photo":
		return "users/photos/" + name
	case "background":
		return "users/backgrounds/" + name
	case "room_cover":
		return "rooms/covers/" + name
	case "chat_image":
		return "im/images/" + name
	case "mall_cover", "mall_logo":
		return "mall/images/" + name
	default:
		return "ugb/images/" + kind + "/" + name
	}
}

// BizFromObjectKey：BizFromObjectKey（见实现）。
func BizFromObjectKey(objectKey string) string {
	key := strings.TrimPrefix(objectKey, "/")
	switch {
	case strings.HasPrefix(key, "posts/images/"):
		return "trend"
	case strings.HasPrefix(key, "circles/images/"):
		return "circle"
	case strings.HasPrefix(key, "users/platform-avatars/"):
		return "avatar"
	case strings.HasPrefix(key, "users/photos/"):
		return "photo"
	case strings.HasPrefix(key, "users/backgrounds/"):
		return "background"
	case strings.HasPrefix(key, "rooms/covers/"):
		return "room_cover"
	case strings.HasPrefix(key, "im/images/"), strings.HasPrefix(key, "im/thumbnails/"):
		return "chat_image"
	case strings.HasPrefix(key, "mall/images/"):
		return "mall"
	default:
		return ""
	}
}

// ManagedPrefix：ManagedPrefix（见实现）。
func ManagedPrefix(objectKey string) bool {
	return BizFromObjectKey(objectKey) != ""
}

// PublicURL：PublicURL（见实现）。
func (c *Client) PublicURL(objectKey string) string {
	key := strings.TrimPrefix(objectKey, "/")
	base := "https://pic.jsxzygb.com"
	if c != nil && c.cfg.CDNBaseURL != "" {
		base = c.cfg.CDNBaseURL
	}
	return base + "/" + key
}

// PutObject：写入Object。
func (c *Client) PutObject(ctx context.Context, objectKey string, data []byte, contentType string) error {
	if !c.Ready() {
		return fmt.Errorf("cos client not ready")
	}
	key := strings.TrimPrefix(objectKey, "/")
	opt := &tencentcos.ObjectPutOptions{
		ObjectPutHeaderOptions: &tencentcos.ObjectPutHeaderOptions{
			ContentType:  contentType,
			CacheControl: "public, max-age=31536000",
		},
	}
	_, err := c.client.Object.Put(ctx, key, bytes.NewReader(data), opt)
	return err
}

// DeleteObject：删除Object。
func (c *Client) DeleteObject(ctx context.Context, objectKey string) error {
	if !c.Ready() {
		return fmt.Errorf("cos client not ready")
	}
	key := strings.TrimPrefix(objectKey, "/")
	if key == "" {
		return nil
	}
	_, err := c.client.Object.Delete(ctx, key, nil)
	return err
}

// SubmitImageAudit：SubmitImage审核。
func (c *Client) SubmitImageAudit(ctx context.Context, objectKey string) (jobID string, err error) {
	if !c.Ready() {
		return "", fmt.Errorf("cos client not ready")
	}
	if !c.cfg.SubmitAudit {
		return "", nil
	}
	key := strings.TrimPrefix(objectKey, "/")
	conf := &tencentcos.ImageAuditingJobConf{
		DetectType: "Porn,Terrorism,Politics,Ads",
		Async:      1,
	}
	if cb := strings.TrimSpace(c.cfg.CallbackURL); cb != "" {
		conf.Callback = cb
	}
	opt := &tencentcos.BatchImageAuditingOptions{
		Input: []tencentcos.ImageAuditingInputOptions{{Object: key}},
		Conf:  conf,
	}
	res, _, err := c.client.CI.BatchImageAuditing(ctx, opt)
	if err != nil {
		return "", err
	}
	if res != nil && len(res.JobsDetail) > 0 {
		return res.JobsDetail[0].JobId, nil
	}
	return "", nil
}

// ExtFromMime：扩展FromMime。
func ExtFromMime(mime string) string {
	switch strings.ToLower(mime) {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return path.Ext(mime)
	}
}

// valueOr：valueOr（见实现）。
func valueOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
