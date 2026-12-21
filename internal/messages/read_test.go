package messages

import (
	"testing"
)

func TestNormalizePhoneMatchesClawdexShape(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"+1 (415) 734-7847", "14157347847"},
		{"0043 664 104 2436", "436641042436"},
		{"opaque", ""},
	} {
		if got := normalizePhone(tc.in); got != tc.want {
			t.Fatalf("NormalizePhone(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLooksPhoneLikeAllowsShortCodesButRejectsOpaqueIDs(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"42777", true},
		{"+1 (415) 734-7847", true},
		{"service123", false},
		{"person@example.test", false},
		{"opaque", false},
	} {
		if got := looksPhoneLike(tc.in); got != tc.want {
			t.Fatalf("LooksPhoneLike(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestDecodeAttributedBodyRejectsFloatingPointLength(t *testing.T) {
	body := []byte("\x04\x0bstreamtyped\x84\x01+")
	// 0x83 is a floating-point tag, not a 64-bit integer length.
	body = append(body, 0x83, 1, 0, 0, 0, 0, 0, 0, 0, 'x')
	if text, ok := decodeAttributedBodyValue(body); ok || text != "" {
		t.Fatalf("floating-point length decoded as %q, available=%v", text, ok)
	}
}

func TestDecodeStreamtypedLength(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want int
		ok   bool
	}{
		{"inline", []byte{127}, 127, true},
		{"int16", []byte{0x81, 0x00, 0x01}, 256, true},
		{"int32", []byte{0x82, 0x00, 0x00, 0x01, 0x00}, 65536, true},
		{"truncated int16", []byte{0x81, 0x01}, 0, false},
		{"truncated int32", []byte{0x82, 0x01, 0x00, 0x00}, 0, false},
		{"float", []byte{0x83, 1, 0, 0, 0, 0, 0, 0, 0}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, end, ok := decodeStreamtypedLength(tc.data, 0)
			if got != tc.want || ok != tc.ok || (ok && end != len(tc.data)) {
				t.Fatalf("length = %d, end = %d, ok = %v; want %d, ok = %v", got, end, ok, tc.want, tc.ok)
			}
		})
	}
}

func makeStreamtypedAttributedBody(text string) []byte {
	var out []byte
	out = append(out, "\x04\x0bstreamtyped\x81\xe8\x03\x84\x01@\x84\x84\x84"...)
	out = append(out, "\x12NSAttributedString"...)
	out = append(out, "\x00\x84\x84\x08NSObject\x00\x85\x92\x84\x84\x84\x08NSString\x01\x94"...)
	out = append(out, "\x84\x01+"...)
	out = appendTestStreamtypedLength(out, len(text))
	out = append(out, text...)
	out = append(out, 0x86)
	return out
}

func appendTestStreamtypedLength(out []byte, length int) []byte {
	switch {
	case length <= 0x7f:
		return append(out, byte(length))
	case length <= 0xffff:
		return append(out, 0x81, byte(length), byte(length>>8))
	case uint64(length) <= 0xffffffff:
		return append(out, 0x82, byte(length), byte(length>>8), byte(length>>16), byte(length>>24))
	default:
		panic("typedstream string length exceeds 32 bits")
	}
}
