package faker

import (
	"reflect"
	"regexp"
	"testing"
)

func TestGetLongitude(t *testing.T) {
	long := Longitude()
	if long > 180 || long < -180 {
		t.Error("function Longitude need return a valid longitude")
	}
}

func TestGetLatitude(t *testing.T) {
	lat := Latitude()
	if lat > 90 || lat < -90 {
		t.Error("function Latitude need return a valid longitude")
	}
}

func TestGetRealAddress(t *testing.T) {
	addr := GetRealAddress()
	if addr.Address == "" || addr.City == "" {
		t.Error("empty address")
	}
	t.Log(addr)
}

func TestGetCountryInfo(t *testing.T) {
	rand.Seed(31)
	countryInfo := GetCountryInfo()

	expectedCountryName := "Morocco"
	if countryInfo.Name != expectedCountryName {
		t.Errorf("Test failed, expected: %s, got: %s", expectedCountryName, countryInfo.Name)
	}

	if len(countryInfo.Abbr) != 2 {
		t.Error("Invalid ISO-3166 abbreviation")
	}

	if len(countryInfo.Continent) != 2 {
		t.Error("Invalid continent abbreviation")
	}

	re := regexp.MustCompile(`^\d{1,3}(,\d{3})*$`)
	if !re.MatchString(countryInfo.Population) {
		t.Error("Invalid population number")
	}
}

func TestRealAddressTagOnStringField(t *testing.T) {
	// The Unique field draws from a fixed set of addresses, so start and leave clean.
	ResetUnique()
	t.Cleanup(ResetUnique)
	type myString string
	type Place struct {
		Line       string    `faker:"real_address"`
		LinePtr    *string   `faker:"real_address"`
		LinePtrPtr **string  `faker:"real_address"`
		Named      myString  `faker:"real_address"`
		NamedPtr   *myString `faker:"real_address"`
		Unique     string    `faker:"real_address,unique"`
		Lines      []string  `faker:"real_address,slice_len=2"`
	}
	line := regexp.MustCompile(`^[^,]+, [^,]+, [A-Z]{2} \d{5}$`)
	seen := map[string]struct{}{}
	for range 50 {
		var p Place
		if err := FakeData(&p); err != nil {
			t.Fatalf("FakeData: %v", err)
		}
		if !line.MatchString(p.Line) {
			t.Fatalf("Line = %q, want \"<address>, <city>, <state> <postal code>\"", p.Line)
		}
		if p.LinePtr == nil || !line.MatchString(*p.LinePtr) {
			t.Fatalf("LinePtr = %v, want a pointer to a one-line address", p.LinePtr)
		}
		if p.LinePtrPtr == nil || *p.LinePtrPtr == nil || !line.MatchString(**p.LinePtrPtr) {
			t.Fatalf("LinePtrPtr = %v, want a pointer to a pointer to a one-line address", p.LinePtrPtr)
		}
		if !line.MatchString(string(p.Named)) {
			t.Fatalf("Named = %q, want a one-line address", p.Named)
		}
		if p.NamedPtr == nil || !line.MatchString(string(*p.NamedPtr)) {
			t.Fatalf("NamedPtr = %v, want a pointer to a one-line address", p.NamedPtr)
		}
		if !line.MatchString(p.Unique) {
			t.Fatalf("Unique = %q, want a one-line address", p.Unique)
		}
		if len(p.Lines) != 2 || !line.MatchString(p.Lines[0]) || !line.MatchString(p.Lines[1]) {
			t.Fatalf("Lines = %q, want two one-line addresses", p.Lines)
		}
		seen[p.Line] = struct{}{}
	}
	if len(seen) < 2 {
		t.Errorf("got the same address on every call: %v", seen)
	}
}

func TestStructTagOnIncompatibleFieldReturnsError(t *testing.T) {
	var s struct {
		A string `faker:"country_info"`
	}
	if err := FakeData(&s); err == nil {
		t.Errorf("country_info on string: got %q and nil error, want an error", s.A)
	}
	var m struct {
		A map[string]string `faker:"real_address"`
	}
	if err := FakeData(&m); err == nil {
		t.Error("real_address on map: got nil error, want an error")
	}
}

func TestCustomProviderOnDoublePointerField(t *testing.T) {
	const tag = "issue22_double_pointer"
	if err := AddProvider(tag, func(_ reflect.Value) (any, error) {
		s := "custom"
		p := &s
		return &p, nil
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = RemoveProvider(tag) })
	for range 50 {
		var s struct {
			A **string `faker:"issue22_double_pointer"`
		}
		if err := FakeData(&s); err != nil {
			t.Fatalf("FakeData: %v", err)
		}
		if s.A == nil || *s.A == nil || **s.A != "custom" {
			t.Fatalf("A = %v, want a pointer to a pointer to \"custom\"", s.A)
		}
	}
}

func TestRealAddressTagOnSliceOfPointers(t *testing.T) {
	for range 50 {
		var s struct {
			Addresses []*RealAddress `faker:"real_address,slice_len=2"`
			Lines     []*string      `faker:"real_address,slice_len=2"`
		}
		if err := FakeData(&s); err != nil {
			t.Fatalf("FakeData: %v", err)
		}
		if len(s.Addresses) != 2 || len(s.Lines) != 2 {
			t.Fatalf("got %d addresses and %d lines, want 2 of each", len(s.Addresses), len(s.Lines))
		}
		for i := range 2 {
			if s.Addresses[i] == nil || s.Addresses[i].City == "" {
				t.Fatalf("Addresses[%d] = %v, want a filled address", i, s.Addresses[i])
			}
			if s.Lines[i] == nil || *s.Lines[i] == "" {
				t.Fatalf("Lines[%d] = %v, want a one-line address", i, s.Lines[i])
			}
		}
	}
}

func TestCustomProviderReturningNamedString(t *testing.T) {
	type myString string
	const tag = "issue22_named_string"
	if err := AddProvider(tag, func(_ reflect.Value) (any, error) {
		return myString("custom"), nil
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = RemoveProvider(tag) })
	var s struct {
		A myString `faker:"issue22_named_string"`
	}
	if err := FakeData(&s); err != nil {
		t.Fatalf("FakeData: %v", err)
	}
	if s.A != "custom" {
		t.Fatalf("A = %q, want \"custom\"", s.A)
	}
}

func TestStructTagOnIncompatibleFieldDoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("FakeData panicked: %v", r)
		}
	}()
	var a struct {
		A *string `faker:"unix_time"`
	}
	if err := FakeData(&a); err == nil {
		t.Errorf("unix_time on *string: got %q and nil error, want an error", *a.A)
	}
	var b struct {
		A *string `faker:"country_info"`
	}
	if err := FakeData(&b); err == nil {
		t.Error("country_info on *string: got nil error, want an error")
	}
	var c struct {
		A bool `faker:"real_address"`
	}
	if err := FakeData(&c); err == nil {
		t.Error("real_address on bool: got nil error, want an error")
	}
	var d struct {
		A int `faker:"real_address"`
	}
	if err := FakeData(&d); err == nil {
		t.Error("real_address on int: got nil error, want an error")
	}
}

func TestOneOfWithRealAddressAsValue(t *testing.T) {
	const n = 4000
	count := map[string]int{}
	for range n {
		var s struct {
			A string `faker:"oneof: home, real_address"`
		}
		if err := FakeData(&s); err != nil {
			t.Fatalf("FakeData: %v", err)
		}
		count[s.A]++
	}
	if count["home"]+count["real_address"] != n {
		t.Fatalf("got values outside the oneof list: %v", count)
	}
	if count["home"] < n*4/10 || count["home"] > n*6/10 {
		t.Errorf("home picked %d of %d times, want about half: %v", count["home"], n, count)
	}
}
