package faker

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDigit(t *testing.T) {
	p := GetIdentifier()
	uuid, err := p.Digit(reflect.Value{})
	if err != nil {
		t.Error("Expected  not error, got err", err)
	}
	if match, err := regexp.Match("^[a-zA-Z0-9]{32}$", []byte(uuid.(string))); !match || err != nil {
		t.Errorf("Could not match the UUID format, err: %+v, match: %+v", err, match)
	}
}

func TestHyphenated(t *testing.T) {
	p := GetIdentifier()
	uuid, err := p.Hyphenated(reflect.Value{})
	if err != nil {
		t.Error("Expected  not error, got err", err)
	}
	exp := "[a-zA-Z 0-9]"
	pattern := fmt.Sprintf("^%s{8}-%s{4}-%s{4}-%s{4}-%s{12}$", exp, exp, exp, exp, exp)
	if match, err := regexp.Match(pattern, []byte(uuid.(string))); !match || err != nil {
		t.Errorf("Could not match the UUID hyphenated format, err: %+v, match: %+v", err, match)
	}

}

func TestGetIdentifier(t *testing.T) {
	identifier := GetIdentifier()
	if identifier == nil {
		t.Fatalf("TestGetIdentifier failed because identifier was nil")
	}
}

func TestFakeDigit(t *testing.T) {
	uuid := UUIDDigit()
	if match, err := regexp.Match("^[a-zA-Z0-9]{32}$", []byte(uuid)); !match || err != nil {
		t.Errorf("Could not match the UUID format, err: %+v, match: %+v", err, match)
	}
}

func TestFakeHyphenated(t *testing.T) {
	uuid := UUIDHyphenated()
	exp := "[a-zA-Z 0-9]"
	pattern := fmt.Sprintf("^%s{8}-%s{4}-%s{4}-%s{4}-%s{12}$", exp, exp, exp, exp, exp)
	if match, err := regexp.Match(pattern, []byte(uuid)); !match || err != nil {
		t.Errorf("Could not match the UUID hyphenated format, err: %+v, match: %+v", err, match)
	}
}

func TestUUIDVersionBits(t *testing.T) {
	v4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	v7 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

	// unixMilli decodes the 48-bit timestamp at the start of a v7 UUID.
	unixMilli := func(id string) int64 {
		ms, err := strconv.ParseInt(strings.ReplaceAll(id, "-", "")[:12], 16, 64)
		if err != nil {
			t.Fatalf("bad timestamp in %q: %v", id, err)
		}

		return ms
	}

	var s struct {
		ID string `faker:"uuid_v7"`
	}
	seen := map[string]bool{}

	for range 1000 {
		h, err := GetIdentifier().Hyphenated(reflect.Value{})
		if err != nil || !v4.MatchString(h.(string)) {
			t.Fatalf("not a v4 UUID: %v, err: %v", h, err)
		}

		before := time.Now().UnixMilli()
		m, err := UUID{}.V7(reflect.Value{})
		f := UUIDV7()
		err2 := FakeData(&s)
		after := time.Now().UnixMilli()
		if err != nil || err2 != nil {
			t.Fatalf("unexpected error: %v, %v", err, err2)
		}

		for _, id := range []string{m.(string), f, s.ID} {
			if !v7.MatchString(id) {
				t.Fatalf("not a v7 UUID: %q", id)
			}

			if ms := unixMilli(id); ms < before || ms > after {
				t.Fatalf("timestamp %d of %q outside [%d, %d]", ms, id, before, after)
			}
		}

		seen[s.ID] = true
	}

	if len(seen) < 1000 {
		t.Fatalf("expected 1000 distinct v7 UUIDs, got %d", len(seen))
	}
}
