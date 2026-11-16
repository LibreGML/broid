package upload

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 文件 ugb-server/internal/upload/stream_video.go — 本文件职责：stream_video（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/upload/stream_video.go
// 搜: 上传 媒体 审核 看图 403 转码 Media GatedImageKind 转码超时 ffprobe HDR needsMobileEncode 草稿预览 已焚毁 Write
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// streamVideoCache 结构体：streamVideoCache（见实现）。
type streamVideoCache struct {
	mu         sync.Mutex
	dir        string
	files      []string
	busy       chan struct{}
	activeKey  string
	activeDone chan struct{}
}

var publicVideoStreams = &streamVideoCache{busy: make(chan struct{}, 1)}

// videoStreamMetadata 结构体：videoStreamMetadata（见实现）。
type videoStreamMetadata struct {
	Streams []struct {
		Codec    string `json:"codec_name"`
		Pixel    string `json:"pix_fmt"`
		Transfer string `json:"color_transfer"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// needsMobileEncode 只转短小非 HDR 视频；长视频/HDR 保持原片。
func needsMobileEncode(meta videoStreamMetadata, size int64) bool {
	if len(meta.Streams) != 1 {
		return false
	}
	v := meta.Streams[0]
	hdr := v.Transfer == "smpte2084" || v.Transfer == "arib-std-b67" ||
		strings.Contains(v.Pixel, "10") || strings.Contains(v.Pixel, "12") || strings.Contains(v.Pixel, "16")
	seconds, err := strconv.ParseFloat(meta.Format.Duration, 64)
	// Already-streamable H264 and long material must not acquire a slow encode
	// step. Keep HDR colors and original high-depth packets intact as well.
	return !hdr && err == nil && seconds > 0 && seconds <= 30 && size <= 32<<20 &&
		(v.Codec != "h264" || float64(size)*8/seconds > 2_500_000)
}

// streamProbeOutput 结构体：streamProbeOutput（见实现）。
type streamProbeOutput struct{ buffer bytes.Buffer }

// Write：写入。
func (b *streamProbeOutput) Write(p []byte) (int, error) {
	if b.buffer.Len()+len(p) > 4096 {
		return 0, fmt.Errorf("video metadata too large")
	}
	return b.buffer.Write(p)
}

// open 取或生成移动端兼容转码文件。
func (s *streamVideoCache) open(ctx context.Context, source *os.File, rel string, info os.FileInfo) (*os.File, error) {
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxTrendVideoBytes {
		return nil, fmt.Errorf("video size rejected")
	}
	key := fmt.Sprintf("%x.mp4", sha256.Sum256([]byte(fmt.Sprintf("mobile-v2:%s:%d:%d", rel, info.Size(), info.ModTime().UnixNano()))))
	s.mu.Lock()
	if s.dir == "" {
		dir := filepath.Join(os.TempDir(), "ugb-video-stream-cache-v2")
		if err := os.Mkdir(dir, 0o700); err != nil && !os.IsExist(err) {
			s.mu.Unlock()
			return nil, err
		}
		st, err := os.Lstat(dir)
		if err != nil || !st.IsDir() || st.Mode().Perm()&0o077 != 0 {
			s.mu.Unlock()
			return nil, fmt.Errorf("unsafe video cache")
		}
		// This private directory belongs only to this single-process container.
		// Clear previous-process artifacts so restarts cannot accumulate caches.
		entries, err := os.ReadDir(dir)
		if err != nil {
			s.mu.Unlock()
			return nil, err
		}
		for _, entry := range entries {
			if err = os.RemoveAll(filepath.Join(dir, entry.Name())); err != nil {
				s.mu.Unlock()
				return nil, err
			}
		}
		s.dir = dir
	}
	dir := s.dir
	cached, err := os.Open(filepath.Join(dir, key))
	s.mu.Unlock()
	if err == nil {
		return cached, nil
	}
	wait := time.NewTimer(2 * time.Second)
	defer wait.Stop()
	select {
	case s.busy <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-wait.C:
		s.mu.Lock()
		var done chan struct{}
		if s.activeKey == key {
			done = s.activeDone
		}
		s.mu.Unlock()
		if done != nil {
			deadline := time.NewTimer(13 * time.Second)
			defer deadline.Stop()
			select {
			case <-done:
				s.mu.Lock()
				f, e := os.Open(filepath.Join(dir, key))
				s.mu.Unlock()
				return f, e
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-deadline.C:
				return nil, fmt.Errorf("video optimizer pending")
			}
		}
		return nil, fmt.Errorf("video optimizer busy")
	}
	s.mu.Lock()
	s.activeKey = key
	s.activeDone = make(chan struct{})
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		close(s.activeDone)
		s.activeDone = nil
		s.activeKey = ""
		s.mu.Unlock()
		<-s.busy
	}()
	// Another request may have completed this key before the lease was acquired.
	if cached, err = os.Open(filepath.Join(dir, key)); err == nil {
		return cached, nil
	}
	work, err := os.MkdirTemp(dir, "work-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	input := filepath.Join(work, "input.mp4")
	out := filepath.Join(work, "output.mp4")
	f, err := os.OpenFile(input, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	n, copyErr := io.Copy(f, io.NewSectionReader(source, 0, info.Size()))
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil || n != info.Size() {
		return nil, fmt.Errorf("video copy failed")
	}
	job, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	probe := exec.CommandContext(job, "ffprobe", "-v", "error", "-max_alloc", "67108864",
		"-protocol_whitelist", "file", "-format_whitelist", "mov", "-enable_drefs", "0", "-use_absolute_path", "0",
		"-f", "mov", "-select_streams", "v:0", "-show_entries", "stream=codec_name,color_transfer,pix_fmt:stream_tags=:stream_disposition=:stream_side_data=:format=duration:format_tags=", "-of", "json", input)
	var result streamProbeOutput
	probe.Stdout = &result
	var meta videoStreamMetadata
	if probe.Run() != nil || json.Unmarshal(result.buffer.Bytes(), &meta) != nil {
		return nil, fmt.Errorf("video probe failed")
	}
	videoArgs := []string{"-c:v", "copy"}
	if needsMobileEncode(meta, info.Size()) {
		videoArgs = []string{"-vf", "fps=30,scale=w='min(1280,iw)':h='min(1280,ih)':force_original_aspect_ratio=decrease:force_divisible_by=2",
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "24", "-maxrate", "1800k", "-bufsize", "3600k",
			"-pix_fmt", "yuv420p", "-profile:v", "main", "-level:v", "4.0", "-threads:v", "1"}
	}
	// No shell, URL, credential or caller-supplied option. Disable MOV external
	// data references, whitelist the local MOV demuxer and file protocol only.
	args := []string{"-nostdin", "-v", "error", "-max_alloc", "67108864", "-filter_threads", "1",
		"-threads", "1", "-max_pixels", "9000000", "-protocol_whitelist", "file", "-format_whitelist", "mov",
		"-enable_drefs", "0", "-use_absolute_path", "0", "-f", "mov", "-i", input,
		"-map", "0:v:0", "-map", "0:a?", "-map_metadata", "0", "-c:a", "copy"}
	args = append(args, videoArgs...)
	args = append(args, "-max_interleave_delta", "100000", "-movflags", "+faststart", "-f", "mp4", out)
	cmd := exec.CommandContext(job, "ffmpeg", args...)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-job.Done():
				return
			case <-tick.C:
				if st, e := os.Stat(out); e == nil && st.Size() > 72<<20 {
					cancel()
					return
				}
			}
		}
	}()
	err = cmd.Run()
	cancel()
	<-done
	if err != nil {
		return nil, fmt.Errorf("video optimization failed")
	}
	st, err := os.Stat(out)
	if err != nil || st.Size() <= 0 || st.Size() > 72<<20 {
		return nil, fmt.Errorf("video output rejected")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err = os.Rename(out, filepath.Join(dir, key)); err != nil {
		return nil, err
	}
	s.files = append(s.files, key)
	var total int64
	for _, name := range s.files {
		if st, e := os.Stat(filepath.Join(dir, name)); e == nil {
			total += st.Size()
		}
	}
	for len(s.files) > 4 || (total > 96<<20 && len(s.files) > 1) {
		if st, e := os.Stat(filepath.Join(dir, s.files[0])); e == nil {
			total -= st.Size()
		}
		_ = os.Remove(filepath.Join(dir, s.files[0]))
		s.files = s.files[1:]
	}
	return os.Open(filepath.Join(dir, key))
}
