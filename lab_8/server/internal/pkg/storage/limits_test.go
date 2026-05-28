package storage

import "testing"

func TestUploadLimits_MaxBytesForUpload(t *testing.T) {
	l := UploadLimits{MaxImageBytes: 4 << 20, MaxDocumentBytes: 10 << 20}

	cases := []struct {
		prefix, ct string
		want       int64
	}{
		{"users", "image/png", 4 << 20},
		{"equipment/x", "application/pdf", 4 << 20},
		{"docs", "image/jpeg", 10 << 20},
		{"uploads", "image/gif", 4 << 20},
		{"uploads", "application/pdf", 10 << 20},
		{"", "text/plain", 10 << 20},
	}
	for _, tc := range cases {
		got := l.MaxBytesForUpload(tc.prefix, tc.ct)
		if got != tc.want {
			t.Fatalf("prefix=%q ct=%q: got %d want %d", tc.prefix, tc.ct, got, tc.want)
		}
	}
}

func TestUploadLimits_ValidateUpload(t *testing.T) {
	l := UploadLimits{MaxImageBytes: 100, MaxDocumentBytes: 200}
	if err := l.ValidateUpload("users", "image/png", 100); err != nil {
		t.Fatalf("expected ok at limit: %v", err)
	}
	if err := l.ValidateUpload("users", "image/png", 101); err == nil {
		t.Fatal("expected error over image limit")
	}
	if err := l.ValidateUpload("docs", "application/pdf", 201); err == nil {
		t.Fatal("expected error over document limit")
	}
}
