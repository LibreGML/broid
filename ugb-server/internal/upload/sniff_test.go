package upload

import "testing"

func ftypBytes(brand string, compatible ...string) []byte {
	data := make([]byte, 16+4*len(compatible))
	copy(data[0:4], []byte{0, 0, 0, byte(len(data))})
	copy(data[4:8], "ftyp")
	copy(data[8:12], brand)
	for i, b := range compatible {
		copy(data[12+4*i:16+4*i], b)
	}
	return data
}

// HEIC/HEIF 必须识别成图片而不是 audio/mp4（服务端兜底，客户端已转码）。
func TestSniffMediaRecognizesHeifBrands(t *testing.T) {
	for _, brand := range []string{"heic", "heix", "mif1", "msf1"} {
		if got := sniffMedia(ftypBytes(brand)); got != "image/heic" {
			t.Fatalf("brand %s: got %q, want image/heic", brand, got)
		}
	}
	// major brand 是 mp42、compatible brand 里带 heic 的也要识别。
	if got := sniffMedia(ftypBytes("mp42", "heic")); got != "image/heic" {
		t.Fatalf("compatible heic: got %q", got)
	}
}

// 既有路径不能被 HEIC 识别改坏：JPEG 仍是图片，M4A 仍是音频。
func TestSniffMediaKeepsExistingMediaPaths(t *testing.T) {
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0x00, 0, 0, 0, 0, 0, 0, 0, 0}
	if got := sniffMedia(jpeg); got != "image/jpeg" {
		t.Fatalf("jpeg: got %q", got)
	}
	if got := sniffMedia(ftypBytes("M4A ")); got != "audio/mp4" {
		t.Fatalf("m4a: got %q", got)
	}
}
