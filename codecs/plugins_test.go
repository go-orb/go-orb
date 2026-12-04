package codecs

import "testing"

func TestFilterMimeNormalization(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{MimeJSON, MimeJSON},
		{"Application/JSON; charset=utf-8", MimeJSON},
		{"  application/json ; charset=utf-8", MimeJSON},
		{"APPLICATION/X-PROTOBUF", MimeProto},
	}

	for _, tc := range tests {
		if got := filterMime(tc.in); got != tc.want {
			t.Errorf("filterMime(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
