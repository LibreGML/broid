package user

import "testing"

func TestResolveProfileAvatarURLUploadDatedPath(t *testing.T) {
	got := resolveProfileAvatarURL("avatar/2026/10/25/5d074d39aa50bf5b1cb8133cdb0cea08.jpg")
	if got == nil {
		t.Fatal("expected non-nil URL for dated upload path")
	}
	want := "/api/ugb/media/file/avatar/2026/10/25/5d074d39aa50bf5b1cb8133cdb0cea08.jpg"
	if *got != want {
		t.Fatalf("got %q want %q", *got, want)
	}
}

func TestResolveProfileAvatarURLPreset(t *testing.T) {
	got := resolveProfileAvatarURL("avatar-07.png")
	if got == nil {
		t.Fatal("expected non-nil URL for preset")
	}
	if *got != "/api/users/media/platform-avatars/avatar-07.png" {
		t.Fatalf("got %q", *got)
	}
}
