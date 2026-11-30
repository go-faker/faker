package faker

import (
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
