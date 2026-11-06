package cos

import "testing"

func TestParseReviewImageDetailPass(t *testing.T) {
	body := []byte(`{"EventName":"ReviewImage","JobsDetail":{"State":"Success","Object":"posts/images/abc.jpg","BucketId":"yougeban-1474147434","Region":"ap-shanghai","Result":0,"JobId":"j1","Label":"Normal","Score":5}}`)
	res, err := ParseReviewImageCallback("Detail", body, "yougeban-1474147434", "ap-shanghai", "https://pic.jsxzygb.com")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Accepted || res.Ignored {
		t.Fatalf("unexpected %#v", res)
	}
	if res.Notice.ObjectKey != "posts/images/abc.jpg" || res.Notice.Result != 0 || res.Notice.JobID != "j1" {
		t.Fatalf("notice %#v", res.Notice)
	}
	if StatusFromResult(res.Notice.Result, res.Notice.State) != "PASS" {
		t.Fatal("status")
	}
}

func TestParseTestMessage(t *testing.T) {
	body := []byte(`{"message":"Test request when setting callback url"}`)
	res, err := ParseReviewImageCallback("", body, "yougeban-1474147434", "ap-shanghai", "https://pic.jsxzygb.com")
	if err != nil || !res.Accepted || !res.Ignored || res.Reason != "test_message" {
		t.Fatalf("%#v %v", res, err)
	}
}

func TestBizFromObjectKey(t *testing.T) {
	if BizFromObjectKey("posts/images/x.jpg") != "trend" {
		t.Fatal()
	}
	if BizFromObjectKey("users/platform-avatars/x.jpg") != "avatar" {
		t.Fatal()
	}
	if ManagedPrefix("tmp/x.jpg") {
		t.Fatal()
	}
}
