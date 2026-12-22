package faker

import (
	"fmt"
	"math/big"
	mathrand "math/rand"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	fakerErrors "github.com/go-faker/faker/v4/pkg/errors"
	"github.com/go-faker/faker/v4/pkg/interfaces"
	"github.com/go-faker/faker/v4/pkg/options"
)

const (
	someStructLen           = 2
	someStructBoundaryStart = 5
	someStructBoundaryEnd   = 10

	someStructWithLenAndLangENG = 5
	someStructWithLenAndLangCHI = 10
	someStructWithLenAndLangRUS = 15
	someStructWithLenAndLangJPN = 20
	someStructWithLenAndLangKOR = 25
	someStructWithLenAndEmotEMJ = 50
)

var (
	langCorrectTagsMap = map[string]interfaces.LangRuneBoundary{"lang=eng": interfaces.LangENG,
		"lang=chi": interfaces.LangCHI, "lang=rus": interfaces.LangRUS, "lang=jpn": interfaces.LangJPN,
		"lang=kor": interfaces.LangKOR, "lang=emj": interfaces.EmotEMJ}
	langUncorrectTags = [3]string{"lang=", "lang", "lng=eng"}

	lenCorrectTags   = [3]string{"len=4", "len=5", "len=10"}
	lenUncorrectTags = [6]string{"len=b", "ln=10", "length=25", "lang=b", "ln=10", "lang=8d,,len=eng"}

	sliceLenCorrectTags   = [4]string{"slice_len=0", "slice_len=4", "slice_len=5", "slice_len=10"}
	sliceLenIncorrectTags = [3]string{"slice_len=b", "slice_len=-1", "slice_len=-10"}

	//Sets the random max size for slices and maps.
	randomMaxSize = 100
	//Sets the random min size for slices and maps.
	randomMinSize = 0
)

type Coupon struct {
	ID         int      `json:"id" xorm:"id"`
	BrokerCode string   `json:"broker_code" xorm:"broker_code"`
	IgetUID    int      `json:"iget_uid" xorm:"iget_uid"`
	CreateTime string   `json:"create_time" xorm:"create_time"`
	CFirstName string   `json:"chinese_first_name" faker:"chinese_first_name"`
	CLsstName  string   `json:"chinese_last_name" faker:"chinese_last_name"`
	CName      string   `json:"name" faker:"chinese_name"`
	AdNames    []string `json:"ad_name" xorm:"ad_name" faker:"slice_len=5,len=10"` // faker:"len=10,slice_len=5"
	CdNames    []string `json:"cd_name" xorm:"cd_name" faker:"len=10,slice_len=5"` //
}

func TestPLen(t *testing.T) {
	coupon := Coupon{}
	err := FakeData(&coupon)
	if err != nil {
		t.Fatal(err)
		return
	}
	if len(coupon.AdNames[0]) != 10 || len(coupon.AdNames) != 5 {
		t.Fatal("slice len is error")
	}
	if len(coupon.CdNames[0]) != 10 || len(coupon.CdNames) != 5 {
		t.Fatal("slice len is error")
	}
	t.Logf("%+v\n", coupon)
}

type SomeInt32 int32
type SomeString string
type TArray [16]byte

type SomeStruct struct {
	Inta    int
	Int8    int8
	Int16   int16
	Int32   int32
	Int64   int64
	Float32 float32
	Float64 float64

	UInta  uint
	UInt8  uint8
	UInt16 uint16
	UInt32 uint32
	UInt64 uint64

	CountryInfo            CountryInfo `faker:"country_info"`
	Latitude               float32     `faker:"lat"`
	LATITUDE               float64     `faker:"lat"`
	RealAddress            RealAddress `faker:"real_address"`
	Long                   float32     `faker:"long"`
	LONG                   float64     `faker:"long"`
	StringValue            string
	CreditCardType         string `faker:"cc_type"`
	CreditCardNumber       string `faker:"cc_number"`
	Email                  string `faker:"email"`
	IPV4                   string `faker:"ipv4"`
	IPV6                   string `faker:"ipv6"`
	UserAgent              string `faker:"user_agent"`
	Bool                   bool
	SString                []string
	SInt                   []int
	SInt8                  []int8
	SInt16                 []int16
	SInt32                 []int32
	SInt64                 []int64
	SFloat32               []float32
	SFloat64               []float64
	SBool                  []bool
	Struct                 AStruct
	TArray                 TArray
	Time                   time.Time
	Stime                  []time.Time
	Currency               string  `faker:"currency"`
	Amount                 float64 `faker:"amount"`
	AmountWithCurrency     string  `faker:"amount_with_currency"`
	ID                     string  `faker:"uuid_digit"`
	HyphenatedID           string  `faker:"uuid_hyphenated"`
	BloodType              string  `faker:"blood_type"`
	MapStringString        map[string]string
	MapStringStruct        map[string]AStruct
	MapCustomStringStruct  map[SomeString]AStruct
	MapCustomStringString  map[SomeString]string
	MapStringStructPointer map[string]*AStruct

	SomeInt32s []SomeInt32
}

type SomeStructWithLen struct {
	Inta  int   `faker:"boundary_start=5, boundary_end=10"`
	Int8  int8  `faker:"boundary_start=5, boundary_end=10"`
	Int16 int16 `faker:"boundary_start=5, boundary_end=10"`
	Int32 int32 `faker:"boundary_start=5, boundary_end=10"`
	Int64 int64 `faker:"boundary_start=5, boundary_end=10"`

	UInta  uint   `faker:"boundary_start=5, boundary_end=10"`
	UInt8  uint8  `faker:"boundary_start=5, boundary_end=10"`
	UInt16 uint16 `faker:"boundary_start=5, boundary_end=10"`
	UInt32 uint32 `faker:"boundary_start=5, boundary_end=10"`
	UInt64 uint64 `faker:"boundary_start=5, boundary_end=10"`

	Float32 float32 `faker:"boundary_start=5, boundary_end=10"`
	Float64 float64 `faker:"boundary_start=5, boundary_end=10"`

	ASString []string          `faker:"len=2"`
	SString  string            `faker:"len=2"`
	MSString map[string]string `faker:"len=2"`
	MIint    map[int]int       `faker:"boundary_start=5, boundary_end=10"`
}

type SomeStructWithLang struct {
	ValueENG string `faker:"lang=eng"`
	ValueCHI string `faker:"lang=chi"`
	ValueRUS string `faker:"lang=rus"`
	ValueJPN string `faker:"lang=jpn"`
	ValueKOR string `faker:"lang=kor"`
	ValueEMJ string `faker:"lang=emj"`

	ValueWithUndefinedLang string `faker:"lang=und"`
}

type SomeStructWithLenAndLang struct {
	ValueENG string `faker:"len=5, lang=eng"`
	ValueCHI string ` faker:"len=10, lang=chi"`
	ValueRUS string ` faker:"len=15, lang=rus"`
	ValueJPN string ` faker:"len=20, lang=jpn"`
	ValueKOR string ` faker:"len=25, lang=kor"`
	ValueEMJ string ` faker:"len=50, lang=emj"`
}

func (s SomeStruct) String() string {
	return fmt.Sprintf(`{
	Inta: %v
	Int8: %v
	Int16: %v
	Int32: %v
	Int64: %v
	Float32: %v
	Float64: %v

	UInta: %v
	UInt8: %v
	UInt16: %v
	UInt32: %v
	UInt64: %v

    CountryInfo: %v
	Latitude: %v
	LATITUDE: %v
	RealAddress: %v
	Long: %v
	LONG: %v
	StringValue: %v
	CreditCardType: %v
	CreditCardNumber: %v
	Email: %v
	IPV4: %v
	IPV6: %v
        UserAgent: %v
	Bool: %v
	SString: %v
	SInt: %v
	SInt8: %v
	SInt16: %v
	SInt32: %v
	SInt64: %v
	SFloat32: %v
	SFloat64:%v
	SBool: %v
	Struct: %v
	Time: %v
	Stime: %v
	Currency: %v
	Amount: %v
	AmountWithCurrency: %v
	ID: %v
	HyphenatedID: %v
	BloodType: %v
	MapStringString: %v
	MapStringStruct: %v
	MapStringStructPointer: %v
	}`, s.Inta, s.Int8, s.Int16, s.Int32,
		s.Int64, s.Float32, s.Float64, s.UInta,
		s.UInt8, s.UInt16, s.UInt32, s.UInt64,
		s.CountryInfo, s.Latitude, s.LATITUDE, s.RealAddress, s.Long, s.LONG,
		s.StringValue, s.CreditCardType, s.CreditCardNumber,
		s.Email, s.IPV4, s.IPV6, s.UserAgent, s.Bool, s.SString, s.SInt,
		s.SInt8, s.SInt16, s.SInt32, s.SInt64, s.SFloat32, s.SFloat64,
		s.SBool, s.Struct, s.Time, s.Stime, s.Currency, s.Amount,
		s.AmountWithCurrency, s.ID, s.HyphenatedID, s.BloodType, s.MapStringString,
		s.MapStringStruct, s.MapStringStructPointer)
}

type AStruct struct {
	Number        int64
	Height        int64
	AnotherStruct CStruct
}

type BStruct struct {
	Image string
}
type CStruct struct {
	BStruct
	Name string
}

type TaggedStruct struct {
	Latitude           float32 `faker:"lat"                  custom_tag_name:"lat"                                 `
	Longitude          float32 `faker:"long"                 custom_tag_name:"long"`
	CreditCardNumber   string  `faker:"cc_number"            custom_tag_name:"cc_number"`
	CreditCardType     string  `faker:"cc_type"              custom_tag_name:"cc_type"`
	Email              string  `faker:"email"                custom_tag_name:"email"`
	DomainName         string  `faker:"domain_name"          custom_tag_name:"domain_name"`
	IPV4               string  `faker:"ipv4"                 custom_tag_name:"ipv4"`
	IPV6               string  `faker:"ipv6"                 custom_tag_name:"ipv6"`
	Password           string  `faker:"password"             custom_tag_name:"password"`
	Jwt                string  `faker:"jwt"                  custom_tag_name:"jwt"`
	PhoneNumber        string  `faker:"phone_number"         custom_tag_name:"phone_number"`
	MacAddress         string  `faker:"mac_address"          custom_tag_name:"mac_address"`
	URL                string  `faker:"url"                  custom_tag_name:"url"`
	UserName           string  `faker:"username"             custom_tag_name:"username"`
	TollFreeNumber     string  `faker:"toll_free_number"     custom_tag_name:"toll_free_number"`
	E164PhoneNumber    string  `faker:"e_164_phone_number"   custom_tag_name:"e_164_phone_number"`
	TitleMale          string  `faker:"title_male"           custom_tag_name:"title_male"`
	TitleFemale        string  `faker:"title_female"         custom_tag_name:"title_female"`
	FirstName          string  `faker:"first_name"           custom_tag_name:"first_name"`
	FirstNameMale      string  `faker:"first_name_male"      custom_tag_name:"first_name_male"`
	FirstNameFemale    string  `faker:"first_name_female"    custom_tag_name:"first_name_female"`
	LastName           string  `faker:"last_name"            custom_tag_name:"last_name"`
	Name               string  `faker:"name"                 custom_tag_name:"name"`
	ChineseFirstName   string  `faker:"chinese_first_name"   custom_tag_name:"chinese_first_name"`
	ChineseLastName    string  `faker:"chinese_last_name"    custom_tag_name:"chinese_last_name"`
	ChineseName        string  `faker:"chinese_name"         custom_tag_name:"chinese_name"`
	ChinesePhoneNumber string  `faker:"chinese_phone_number" custom_tag_name:"chinese_phone_number"`
	UnixTime           int64   `faker:"unix_time"            custom_tag_name:"unix_time"`
	Date               string  `faker:"date"                 custom_tag_name:"date"`
	Time               string  `faker:"time"                 custom_tag_name:"time"`
	MonthName          string  `faker:"month_name"           custom_tag_name:"month_name"`
	Year               string  `faker:"year"                 custom_tag_name:"year"`
	DayOfWeek          string  `faker:"day_of_week"          custom_tag_name:"day_of_week"`
	DayOfMonth         string  `faker:"day_of_month"         custom_tag_name:"day_of_month"`
	Timestamp          string  `faker:"timestamp"            custom_tag_name:"timestamp"`
	Century            string  `faker:"century"              custom_tag_name:"century"`
	TimeZone           string  `faker:"timezone"             custom_tag_name:"timezone"`
	TimePeriod         string  `faker:"time_period"          custom_tag_name:"time_period"`
	Word               string  `faker:"word"                 custom_tag_name:"word"`
	Sentence           string  `faker:"sentence"             custom_tag_name:"sentence"`
	Paragraph          string  `faker:"paragraph"            custom_tag_name:"paragraph"`
	Currency           string  `faker:"currency"             custom_tag_name:"currency"`
	Amount             float32 `faker:"amount"               custom_tag_name:"amount"`
	AmountWithCurrency string  `faker:"amount_with_currency" custom_tag_name:"amount_with_currency"`
	ID                 string  `faker:"uuid_digit"           custom_tag_name:"uuid_digit"`
	HyphenatedID       string  `faker:"uuid_hyphenated"      custom_tag_name:"uuid_hyphenated"`
}

func (t TaggedStruct) String() string {
	return fmt.Sprintf(`{
	Latitude: %f,
	Long: %f,
	CreditCardNumber: %s,
	CreditCardType: %s,
	Email: %s,
	DomainName: %s,
	IPV4: %s,
	IPV6: %s,
	Password: %s,
	Jwt: %s,
	PhoneNumber: %s,
	MacAddress: %s,
	URL: %s,
	UserName: %s,
	TollFreeNumber: %s,
	E164PhoneNumber: %s,
	TitleMale: %s,
	TitleFemale: %s,
	FirstName: %s,
	FirstNameMale: %s,
	FirstNameFemale: %s,
	LastName: %s,
	Name: %s,
	UnixTime: %d,
	Date: %s,
	Time: %s,
	MonthName: %s,
	Year: %s,
	DayOfWeek: %s,
	DayOfMonth: %s,
	Timestamp: %s,
	Century: %s,
	TimeZone: %s,
	TimePeriod: %s,
	Word: %s,
	Sentence: %s,
	Paragraph: %s,
	Currency: %s,
	Amount: %f,
	AmountWithCurrency: %s,
	HyphenatedID: %s,
	ID: %s,
}`, t.Latitude, t.Longitude, t.CreditCardNumber,
		t.CreditCardType, t.Email, t.DomainName, t.IPV4,
		t.IPV6, t.Password, t.Jwt, t.PhoneNumber, t.MacAddress,
		t.URL, t.UserName, t.TollFreeNumber,
		t.E164PhoneNumber, t.TitleMale, t.TitleFemale,
		t.FirstName, t.FirstNameMale, t.FirstNameFemale, t.LastName,
		t.Name, t.UnixTime, t.Date,
		t.Time, t.MonthName, t.Year, t.DayOfWeek,
		t.DayOfMonth, t.Timestamp, t.Century, t.TimeZone,
		t.TimePeriod, t.Word, t.Sentence, t.Paragraph,
		t.Currency, t.Amount, t.AmountWithCurrency,
		t.HyphenatedID, t.ID,
	)
}

type NotTaggedStruct struct {
	Latitude         float32
	Long             float32
	CreditCardType   string
	CreditCardNumber string
	Email            string
	IPV4             string
	IPV6             string
}

func TestFakerData(t *testing.T) {
	var a SomeStruct
	err := FakeData(&a)

	if err != nil {
		t.Error("Expected NoError:", err)
	}
	fmt.Println("SomeStruct:")
	t.Logf("%+v\n", a)

	var b TaggedStruct
	err = FakeData(&b)

	if err != nil {
		t.Error("Expected NoError, but Got Err: ", err)
	}

	fmt.Println("TaggedStruct:")
	t.Logf("%+v\n", b)

	// Example Result :
	// {Int:8906957488773767119 Int8:6 Int16:14 Int32:391219825 Int64:2374447092794071106 String:poraKzAxVbWVkMkpcZCcWlYMd Bool:false SString:[MehdV aVotHsi] SInt:[528955241289647236 7620047312653801973 2774096449863851732] SInt8:[122 -92 -92] SInt16:[15679 -19444 -30246] SInt32:[1146660378 946021799 852909987] SInt64:[6079203475736033758 6913211867841842836 3269201978513619428] SFloat32:[0.019562425 0.12729558 0.36450312] SFloat64:[0.7825838989890364 0.9732903338838912 0.8316541489234004] SBool:[true false true] Struct:{Number:7693944638490551161 Height:6513508020379591917}}

}

func TestCustomFakerOnUnsupportedMapStringInterface(t *testing.T) {
	type Sample struct {
		Map map[string]any `faker:"custom"`
	}

	err := AddProvider("custom", func(v reflect.Value) (any, error) {
		return map[string]any{"foo": "bar"}, nil
	})
	if err != nil {
		t.Error("Expected NoError, but Got Err", err)
	}

	var sample = new(Sample)
	err = FakeData(sample)
	if err != nil {
		t.Error("Expected NoError, but Got Err:", err)
	}

	actual, ok := sample.Map["foo"]
	if !ok {
		t.Error("map key not set by custom faker")
	}

	if actual != "bar" {
		t.Error("map value not set by custom faker")
	}
}

func TestUnsuportedMapStringInterface(t *testing.T) {
	type Sample struct {
		Map map[string]any
	}
	var sample = new(Sample)
	if err := FakeData(sample, options.WithRandomMapAndSliceMinSize(1)); err == nil {
		t.Error("Expected Error. But got nil")
	}
	if err := FakeData(sample, options.WithRandomMapAndSliceMaxSize(1)); err != nil {
		t.Errorf("Expected nil. But got error: %+v", err) // empty map
	}
}

func TestSetDataIfArgumentNotPtr(t *testing.T) {
	temp := struct{}{}
	if FakeData(temp).Error() != "Not a pointer value" {
		t.Error("Expected in arguments not ptr")
	}
}

func TestSetDataIfArgumentNotHaveReflect(t *testing.T) {
	temp := func() {}

	if err := FakeData(temp); err == nil {
		t.Error("Exptected error but got nil")
	}
}

func TestSetDataErrorDataParseTagStringType(t *testing.T) {
	temp := &struct {
		Test string `faker:"test_no_exist"`
	}{}
	for idx, tag := range PriorityTags {
		if tag == "test_no_exist" {
			PriorityTags[idx] = ""
		}
	}
	if err := FakeData(temp); err == nil {
		t.Error("Exptected error Unsupported tag, but got nil", temp, err)
	}

}

func TestSetDataErrorDataParseTagIntType(t *testing.T) {
	temp := &struct {
		Test int `faker:"test_no_exist"`
	}{}
	for idx, tag := range PriorityTags {
		if tag == "test_no_exist" {
			PriorityTags[idx] = ""
		}
	}
	if err := FakeData(temp); err == nil {
		t.Error("Expected error Unsupported tag, but got nil")
	}
}

func TestSetRandomStringLength(t *testing.T) {
	someStruct := SomeStruct{}
	strLen := 5
	if err := FakeData(&someStruct, options.WithRandomStringLength(uint(strLen))); err != nil {
		t.Error("Fake data generation has failed")
	}
	if utfLen(someStruct.StringValue) > strLen {
		t.Error("SetRandomStringLength did not work.")
	}
	strLen = 1
	if err := SetRandomStringLength(strLen); err != nil {
		t.Error("Fake data generation has failed")
	}
	if err := FakeData(&someStruct); err != nil {
		t.Error("Fake data generation has failed")
	}
	if utfLen(someStruct.StringValue) > strLen {
		t.Error("SetRandomStringLength did not work.")
	}
}

func TestSetStringLang(t *testing.T) {
	someStruct := SomeStruct{}
	// optionsSetStringLang(LangENG)
	if err := FakeData(&someStruct, options.WithStringLanguage(interfaces.LangENG)); err != nil {
		t.Error("Fake data generation has failed")
	}

	someStruct = SomeStruct{}
	SetStringLang(interfaces.LangENG)
	if err := FakeData(&someStruct); err != nil {
		t.Error("Fake data generation has failed")
	}
}

func TestSetRandomNumberBoundaries(t *testing.T) {
	someStruct := SomeStruct{}
	boundary := interfaces.RandomIntegerBoundary{Start: 10, End: 90}
	if err := FakeData(&someStruct, options.WithRandomIntegerBoundaries(boundary)); err != nil {
		t.Error("Fake data generation has failed")
	}

	if someStruct.Inta >= boundary.End || someStruct.Inta < boundary.Start {
		t.Errorf("%d must be between [%d,%d)", someStruct.Inta, boundary.Start, boundary.End)
	}

	someStruct = SomeStruct{}
	if err := SetRandomNumberBoundaries(10, 0); err == nil {
		t.Error("Start must be smaller than end value")
	}
	boundary = interfaces.RandomIntegerBoundary{Start: 10, End: 90}
	if err := SetRandomNumberBoundaries(boundary.Start, boundary.End); err != nil {
		t.Error("SetRandomNumberBoundaries method is corrupted.")
	}
	if err := FakeData(&someStruct); err != nil {
		t.Error("Fake data generation has failed")
	}
	if someStruct.Inta >= boundary.End || someStruct.Inta < boundary.Start {
		t.Errorf("%d must be between [%d,%d)", someStruct.Inta, boundary.Start, boundary.End)
	}
}

func TestSetRandomMapAndSliceSize(t *testing.T) {
	someStruct := SomeStruct{}
	size := 2
	if err := FakeData(&someStruct, options.WithRandomMapAndSliceMaxSize(uint(size))); err != nil {
		t.Error("Fake data generation has failed")
	}
	if len(someStruct.MapStringStruct) > size || len(someStruct.SBool) > size {
		t.Error("SetRandomMapAndSliceSize did not work.")
	}

	someStruct = SomeStruct{}
	if err := SetRandomMapAndSliceSize(-1); err == nil {
		t.Error("Random Map and Slice must not accept lower than 0 as a size")
	}
	size = 5
	if err := SetRandomMapAndSliceSize(size); err != nil {
		t.Error("SetRandomMapAndSliceSize method is corrupted.")
	}
	if err := FakeData(&someStruct); err != nil {
		t.Error("Fake data generation has failed")
	}
	if len(someStruct.MapStringStruct) > size || len(someStruct.SBool) > size {
		t.Error("SetRandomMapAndSliceSize did not work.")
	}
}

func TestSetNilIfLenIsZero(t *testing.T) {
	someStruct := SomeStruct{}
	// testRandZero = true
	if err := FakeData(&someStruct, options.WithNilIfLenIsZero(true), options.WithSliceMapRandomToZero(true)); err != nil {
		t.Error("Fake data generation has failed")
	}
	if someStruct.MapStringString != nil && someStruct.MapStringStruct != nil &&
		someStruct.MapStringStructPointer != nil {
		t.Error("Map has to be nil")
	}
	if someStruct.Stime != nil && someStruct.SBool != nil {
		t.Error("Array has to be nil")
	}
}

func TestSetIgnoreInterface(t *testing.T) {
	var someInterface any
	if err := FakeData(&someInterface, options.WithIgnoreInterface(false)); err == nil {
		t.Error("Fake data generation didn't fail on interface{}")
	}
	if err := FakeData(&someInterface, options.WithIgnoreInterface(true)); err != nil {
		t.Error("Fake data generation fail on interface{} with SetIgnoreInterface(true)")
	}

	someInterface = nil
	SetIgnoreInterface(false)
	if err := FakeData(&someInterface); err == nil {
		t.Error("Fake data generation didn't fail on interface{}")
	}
	SetIgnoreInterface(true)
	if err := FakeData(&someInterface); err != nil {
		t.Error("Fake data generation fail on interface{} with SetIgnoreInterface(true)")
	}
	SetIgnoreInterface(false)
}

func TestBoundaryAndLen(t *testing.T) {
	iterate := 10
	someStruct := SomeStructWithLen{}
	for range iterate {
		if err := FakeData(&someStruct); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.Int8)); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.Int16)); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.Int32)); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(someStruct.Inta); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.Int64)); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.UInt8)); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.UInt16)); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.UInt32)); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.UInta)); err != nil {
			t.Error(err)
		}
		if err := validateIntRange(int(someStruct.UInt64)); err != nil {
			t.Error(err)
		}
		if err := validateFloatRange(float64(someStruct.Float32)); err != nil {
			t.Error(err)
		}
		if err := validateFloatRange(someStruct.Float64); err != nil {
			t.Error(err)
		}
		if err := validateLen(someStruct.SString); err != nil {
			t.Error(err)
		}
		for _, str := range someStruct.ASString {
			if err := validateLen(str); err != nil {
				t.Error(err)
			}
		}
		for k, v := range someStruct.MSString {
			if err := validateLen(k); err != nil {
				t.Error(err)
			}
			if err := validateLen(v); err != nil {
				t.Error(err)
			}
		}
		for k, v := range someStruct.MIint {
			if err := validateIntRange(k); err != nil {
				t.Error(err)
			}
			if err := validateIntRange(v); err != nil {
				t.Error(err)
			}
		}
	}
}

func TestWrongBoundaryAndLen(t *testing.T) {
	type SomeStruct struct {
		Value int `faker:"boundary_start=a, boundary_end=b"`
	}
	s := SomeStruct{}
	if err := FakeData(&s); err == nil {
		t.Error(err)
	}
}

func TestLang(t *testing.T) {
	someStruct := SomeStructWithLang{}
	if err := FakeData(&someStruct); err != nil {
		t.Error("Fake data generation has failed")
	}

	var err error
	err = isStringLangCorrect(someStruct.ValueENG, interfaces.LangENG)
	if err != nil {
		t.Error(err.Error())
	}
	err = isStringLangCorrect(someStruct.ValueRUS, interfaces.LangRUS)
	if err != nil {
		t.Error(err.Error())
	}
	err = isStringLangCorrect(someStruct.ValueCHI, interfaces.LangCHI)
	if err != nil {
		t.Error(err.Error())
	}
	err = isStringLangCorrect(someStruct.ValueJPN, interfaces.LangJPN)
	if err != nil {
		t.Error(err.Error())
	}
	err = isStringLangCorrect(someStruct.ValueKOR, interfaces.LangKOR)
	if err != nil {
		t.Error(err.Error())
	}
	err = isStringLangCorrect(someStruct.ValueEMJ, interfaces.EmotEMJ)
	if err != nil {
		t.Error(err.Error())
	}

	err = isStringLangCorrect(someStruct.ValueWithUndefinedLang, interfaces.LangENG)
	if err != nil {
		t.Error(err.Error())
	}
}

func TestLangWithWrongLang(t *testing.T) {
	type SomeStruct struct {
		String string `faker:"lang=undefined"`
	}

	s := SomeStruct{}
	err := FakeData(&s)

	if err != nil {
		t.Error(err.Error())
	}
}

func TestExtractingLangFromTag(t *testing.T) {
	var err error
	var lng *interfaces.LangRuneBoundary
	for k, v := range langCorrectTagsMap {
		if lng, err = extractLangFromTag(k); err != nil {
			t.Error(err.Error())
		}
		if !reflect.DeepEqual(v, *lng) {
			t.Errorf("Got %v lang rune range, but expected %v", lng, k)
		}
	}
	for _, tag := range langUncorrectTags {
		if _, err := extractLangFromTag(tag); err == nil {
			t.Error(err.Error())
		}
	}

}

func TestExtractingStringFromTag(t *testing.T) {
	for _, tag := range lenCorrectTags {
		if _, err := extractStringFromTag(tag, *options.DefaultOption()); err != nil {
			t.Error(err.Error())
		}
	}
	for _, tag := range lenUncorrectTags {
		if _, err := extractStringFromTag(tag, *options.DefaultOption()); err == nil {
			t.Error(err.Error())
		}
	}
}

func TestSliceLen(t *testing.T) {
	type SomeStruct struct {
		String1 []string `faker:"slice_len=0"`
		String2 []string `faker:"slice_len=5"`
		String3 []string `faker:"slice_len=10"`
	}
	var someStruct SomeStruct
	if err := FakeData(&someStruct); err != nil {
		t.Error("Fake data generation has failed")
	}

	if len(someStruct.String1) != 0 {
		t.Errorf("Wrong slice length based on slice_len tag, got %d, wanted 0", len(someStruct.String1))
	}
	if len(someStruct.String2) != 5 {
		t.Errorf("Wrong slice length based on slice_len tag, got %d, wanted 5", len(someStruct.String2))
	}
	if len(someStruct.String3) != 10 {
		t.Errorf("Wrong slice length based on slice_len tag, got %d, wanted 10", len(someStruct.String3))
	}
}

func TestSliceOfStructPointersLen(t *testing.T) {
	type Child struct {
		ID    int
		Value string
	}
	type Parent struct {
		Children []*Child `faker:"slice_len=3"`
	}
	var p Parent
	if err := FakeData(&p); err != nil {
		t.Fatalf("failed to generate fake data: %s", err.Error())
	}
	if len(p.Children) != 3 {
		t.Errorf("wrong slice length based on slice_len tag, got %d, wanted 3", len(p.Children))
	}
}
func TestSliceOfStructsLen(t *testing.T) {
	type Child struct {
		ID    int
		Value string
	}
	type Parent struct {
		Children []Child `faker:"slice_len=5"`
	}
	var p Parent
	if err := FakeData(&p); err != nil {
		t.Fatalf("failed to generate fake data: %s", err.Error())
	}
	if len(p.Children) != 5 {
		t.Errorf("wrong slice length based on slice_len tag, got %d, wanted 5", len(p.Children))
	}
}

type sliceLenScore float64

type sliceLenName string

func TestSliceLenElementTypes(t *testing.T) {
	type Parent struct {
		Floats     []float64       `faker:"slice_len=3"`
		Floats32   []float32       `faker:"slice_len=3"`
		Bools      []bool          `faker:"slice_len=3"`
		Scores     []sliceLenScore `faker:"slice_len=3"`
		Names      []sliceLenName  `faker:"slice_len=3"`
		Nested     [][]int         `faker:"slice_len=3"`
		FloatArray [3]float64      `faker:"slice_len=3"`
		FixedNames []sliceLenName  `faker:"len=4,slice_len=3"`
	}

	seenTrue, seenFalse := false, false
	for range 50 {
		var p Parent
		if err := FakeData(&p, options.WithRandomMapAndSliceMinSize(1)); err != nil {
			t.Fatalf("failed to generate fake data: %s", err.Error())
		}
		for name, l := range map[string]int{
			"Floats": len(p.Floats), "Floats32": len(p.Floats32), "Bools": len(p.Bools),
			"Scores": len(p.Scores), "Names": len(p.Names), "Nested": len(p.Nested),
			"FixedNames": len(p.FixedNames),
		} {
			if l != 3 {
				t.Fatalf("%s: got length %d, want 3", name, l)
			}
		}
		if p.Floats[0] == p.Floats[1] && p.Floats[1] == p.Floats[2] {
			t.Errorf("Floats: got the same value three times: %v", p.Floats)
		}
		if p.FloatArray == [3]float64{} {
			t.Errorf("FloatArray: got zero values: %v", p.FloatArray)
		}
		for _, inner := range p.Nested {
			if len(inner) == 0 {
				t.Errorf("Nested: got an empty inner slice: %v", p.Nested)
			}
		}
		for _, n := range p.Names {
			if n == "" {
				t.Errorf("Names: got an empty value: %v", p.Names)
			}
		}
		for _, n := range p.FixedNames {
			if utfLen(string(n)) != 4 {
				t.Errorf("FixedNames: got %q, want 4 characters", n)
			}
		}
		for _, b := range p.Bools {
			seenTrue = seenTrue || b
			seenFalse = seenFalse || !b
		}
	}
	if !seenTrue || !seenFalse {
		t.Errorf("Bools: want both true and false over 50 runs, got true=%v false=%v", seenTrue, seenFalse)
	}
}

func TestOneOfNamedElementTypes(t *testing.T) {
	type Parent struct {
		Names []sliceLenName                `faker:"oneof: a, b"`
		Map   map[sliceLenName]sliceLenName `faker:"oneof: a, b"`
	}
	for range 50 {
		var p Parent
		if err := FakeData(&p, options.WithRandomMapAndSliceMinSize(1)); err != nil {
			t.Fatalf("failed to generate fake data: %s", err.Error())
		}
		if len(p.Names) == 0 || len(p.Map) == 0 {
			t.Fatalf("got an empty slice or map: %+v", p)
		}
		for _, n := range p.Names {
			if n != "a" && n != "b" {
				t.Errorf("Names: got %q, want a or b", n)
			}
		}
		for k, n := range p.Map {
			if (k != "a" && k != "b") || (n != "a" && n != "b") {
				t.Errorf("Map: got %q: %q, want a or b", k, n)
			}
		}
	}
}

func TestSliceLenUnsupportedElementType(t *testing.T) {
	type Parent struct {
		Values []any `faker:"slice_len=2"`
	}
	var p Parent
	if err := FakeData(&p); err == nil {
		t.Error("want an error for a slice of interface values, got nil")
	}
}

func TestWrongSliceLen(t *testing.T) {
	type SomeStruct struct {
		String []string `faker:"slice_len=bla"`
	}

	s := SomeStruct{}
	err := FakeData(&s)

	if err == nil {
		t.Error("An error should be thrown for the wrong slice_len")
	}
}

func TestExtractingSliceLenFromTag(t *testing.T) {
	for _, tag := range sliceLenCorrectTags {
		if _, err := extractSliceLengthFromTag(tag, *options.DefaultOption()); err != nil {
			t.Error(err.Error())
		}
	}
	for _, tag := range sliceLenIncorrectTags {
		if _, err := extractSliceLengthFromTag(tag, *options.DefaultOption()); err == nil {
			t.Errorf("Extracting should have thrown an error for tag %s", tag)
		}
	}
}

func TestLangWithLen(t *testing.T) {
	someStruct := SomeStructWithLenAndLang{}
	if err := FakeData(&someStruct); err != nil {
		t.Error("Fake data generation has failed")
	}

	var err error
	err = isStringLangCorrect(someStruct.ValueENG, interfaces.LangENG)
	if err != nil {
		t.Error(err.Error())
	}
	engLen := utfLen(someStruct.ValueENG)
	if engLen != someStructWithLenAndLangENG {
		t.Errorf("Got %d, but expected to be %d as a string len", engLen, someStructWithLenAndLangENG)
	}

	err = isStringLangCorrect(someStruct.ValueRUS, interfaces.LangRUS)
	if err != nil {
		t.Error(err.Error())
	}
	chiLen := utfLen(someStruct.ValueCHI)
	if chiLen != someStructWithLenAndLangCHI {
		t.Errorf("Got %d, but expected to be %d as a string len", chiLen, someStructWithLenAndLangCHI)
	}

	err = isStringLangCorrect(someStruct.ValueCHI, interfaces.LangCHI)
	if err != nil {
		t.Error(err.Error())
	}
	rusLen := utfLen(someStruct.ValueRUS)
	if rusLen != someStructWithLenAndLangRUS {
		t.Errorf("Got %d, but expected to be %d as a string len", rusLen, someStructWithLenAndLangRUS)
	}

	err = isStringLangCorrect(someStruct.ValueJPN, interfaces.LangJPN)
	if err != nil {
		t.Error(err.Error())
	}
	jpnLen := utfLen(someStruct.ValueJPN)
	if jpnLen != someStructWithLenAndLangJPN {
		t.Errorf("Got %d, but expected to be %d as a string len", jpnLen, someStructWithLenAndLangJPN)
	}

	err = isStringLangCorrect(someStruct.ValueKOR, interfaces.LangKOR)
	if err != nil {
		t.Error(err.Error())
	}
	korLen := utfLen(someStruct.ValueKOR)
	if korLen != someStructWithLenAndLangKOR {
		t.Errorf("Got %d, but expected to be %d as a string len", korLen, someStructWithLenAndLangKOR)
	}

	err = isStringLangCorrect(someStruct.ValueEMJ, interfaces.EmotEMJ)
	if err != nil {
		t.Error(err.Error())
	}
	emjLen := utfLen(someStruct.ValueEMJ)
	if emjLen != someStructWithLenAndEmotEMJ {
		t.Errorf("Got %d, but expected to be %d as a string len", emjLen, someStructWithLenAndEmotEMJ)
	}
}

func isStringLangCorrect(value string, lang interfaces.LangRuneBoundary) error {
	for i := 0; i < len(value); {
		r, size := utf8.DecodeLastRuneInString(value[i:])
		if r < lang.Start || r > lang.End {
			return fmt.Errorf("Symbol is not in selected alphabet: start: %d, end: %d", lang.Start, lang.End)
		}
		i += size
	}
	return nil
}

func TestExtractNumberFromTagFail(t *testing.T) {
	notSupportedStruct := &struct {
		Test int `faker:"boundary_start=5"`
	}{}
	if err := FakeData(&notSupportedStruct); err == nil {
		t.Error(err)
	}
	wrongFormatStruct := &struct {
		Test int `faker:"boundary_start=5 boundary_end=10"`
	}{}
	if err := FakeData(&wrongFormatStruct); err == nil {
		t.Error(err)
	}
	startExtractionStruct := &struct {
		Test int `faker:"boundary_start=asda, boundary_end=10"`
	}{}
	if err := FakeData(&startExtractionStruct); err == nil {
		t.Error(err)
	}
	endExtractionStruct := &struct {
		Test int `faker:"boundary_start=5, boundary_end=asda"`
	}{}
	if err := FakeData(&endExtractionStruct); err == nil {
		t.Error(err)
	}
	wrongSplitFormatStruct := &struct {
		Test int `faker:"boundary_start5, boundary_end=10"`
	}{}
	if err := FakeData(&wrongSplitFormatStruct); err == nil {
		t.Error(err)
	}
}

func TestUserDefinedStringFail(t *testing.T) {
	wrongFormatStruct := &struct {
		Test string `faker:"len=asd"`
	}{}
	if err := FakeData(&wrongFormatStruct); err == nil {
		t.Error(err)
	}
}

func validateLen(value string) error {
	if len(value) != someStructLen {
		return fmt.Errorf("Got %d, but expected to be %d as a string len", len(value), someStructLen)
	}
	return nil
}

func validateIntRange(value int) error {
	if value < someStructBoundaryStart || value > someStructBoundaryEnd {
		return fmt.Errorf("%d must be between %d and %d", value, someStructBoundaryStart,
			someStructBoundaryEnd)
	}
	return nil
}

func validateFloatRange(value float64) error {
	if value < someStructBoundaryStart || value > someStructBoundaryEnd {
		return fmt.Errorf("%f must be between %d and %d", value, someStructBoundaryStart,
			someStructBoundaryEnd)
	}
	return nil
}

func TestSetDataWithTagIfFirstArgumentNotPtr(t *testing.T) {
	temp := struct{}{}
	if setDataWithTag(reflect.ValueOf(temp), "", *options.DefaultOption()).Error() != "Not a pointer value" {
		t.Error("Expected in arguments not ptr")
	}
}

func BenchmarkFakerDataNOTTagged(b *testing.B) {
	for i := 0; i < b.N; i++ {
		a := NotTaggedStruct{}
		err := FakeData(&a)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFakerDataTagged(b *testing.B) {
	for i := 0; i < b.N; i++ {
		a := TaggedStruct{}
		err := FakeData(&a)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFakeDataNoOption measures the common hot path: repeated FakeData
// calls with no per-call options. This is the case the sync.Once/atomic guard
// optimizes, since the default mapperTag population runs only once.
func BenchmarkFakeDataNoOption(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a := TaggedStruct{}
		if err := FakeData(&a); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFakeDataNoOptionThenOption alternates a no-option call with an
// option call (custom email domain). Each option call overwrites the global
// mapperTag, so the following no-option call must re-store the defaults.
func BenchmarkFakeDataNoOptionThenOption(b *testing.B) {
	domain := options.WithCustomDomain("bench.example")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a := TaggedStruct{}
		if err := FakeData(&a); err != nil {
			b.Fatal(err)
		}
		if err := FakeData(&a, domain); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFakeDataNoOptionOptionNoOption runs no-option, then option, then
// no-option again per iteration. The trailing no-option call exercises the
// path that restores the defaults after an option call overwrote them.
func BenchmarkFakeDataNoOptionOptionNoOption(b *testing.B) {
	domain := options.WithCustomDomain("bench.example")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a := TaggedStruct{}
		if err := FakeData(&a); err != nil {
			b.Fatal(err)
		}
		if err := FakeData(&a, domain); err != nil {
			b.Fatal(err)
		}
		if err := FakeData(&a); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFakeDataNoOptionParallel is the concurrent version of the hot path:
// many goroutines calling FakeData with no options at once. This is the case
// the guard targets most directly, since it removes the per-call re-store of
// mapperTag and the lock contention that came with it.
func BenchmarkFakeDataNoOptionParallel(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			a := TaggedStruct{}
			if err := FakeData(&a); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkFakeDataNoOptionThenOptionParallel runs the no-option + option pair
// concurrently across goroutines. Note: option calls mutate the shared global
// mapperTag, so this intentionally exercises the contended mixed workload (do
// not run under -race, which will flag the pre-existing shared-map access).
func BenchmarkFakeDataNoOptionThenOptionParallel(b *testing.B) {
	domain := options.WithCustomDomain("bench.example")
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			a := TaggedStruct{}
			if err := FakeData(&a); err != nil {
				b.Fatal(err)
			}
			if err := FakeData(&a, domain); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkFakeDataNoOptionOptionNoOptionParallel runs the no-option, option,
// no-option sequence concurrently across goroutines. As above, the option call
// mutates shared global state, so this is a throughput/contention measurement
// under a mixed workload, not a race-clean benchmark.
func BenchmarkFakeDataNoOptionOptionNoOptionParallel(b *testing.B) {
	domain := options.WithCustomDomain("bench.example")
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			a := TaggedStruct{}
			if err := FakeData(&a); err != nil {
				b.Fatal(err)
			}
			if err := FakeData(&a, domain); err != nil {
				b.Fatal(err)
			}
			if err := FakeData(&a); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestRandomIntOnlyFirstParameter(t *testing.T) {
	r := rand.Intn(100)
	res, _ := RandomInt(r)
	if len(res) != r {
		t.Error("It is expected that the refund amount is equal to the argument (RandomInt)")
	}
}

func TestRandomIntOnlySecondParameters(t *testing.T) {
	first := rand.Intn(50)
	second := rand.Intn(100) + first
	res, _ := RandomInt(first, second)
	if len(res) != (second - first + 1) {
		t.Error("It is expected that the refund amount is equal to the argument (RandomInt)")
	}
}

func TestRandomIntThreeParameters(t *testing.T) {
	if res, err := RandomInt(1, 2, 3); err != nil {
		t.Fatal(err)
	} else if len(res) != 2 {
		t.Fatalf("expect 2 numbers, got %d", len(res))
	}
	if res, err := RandomInt(1, 10, 3); err != nil {
		t.Fatal(err)
	} else if len(res) != 3 {
		t.Fatalf("expect 3 numbers, got %d", len(res))
	}

	first := rand.Intn(50)
	second := rand.Intn(100) + first + 5 // at least 5 numbers
	third := rand.Intn(5)
	res, _ := RandomInt(first, second, third)
	if len(res) != (third) {
		t.Errorf("Incorrect number of results returned. Expected %v. Got %v.", third, len(res))
	}

	for _, v := range res {
		if v < first {
			t.Errorf("Found value %v below minimum %v.", v, first)
		}
		if v > second {
			t.Errorf("Found value %v above maximum %v.", v, second)
		}
	}
}

func TestRandomIntOnlyError(t *testing.T) {
	arguments := []int{1, 3, 4, 5, 6}
	_, err := RandomInt(arguments...)
	if err == nil && err.Error() == fmt.Errorf(fakerErrors.ErrMoreArguments, len(arguments)).Error() {
		t.Error("Expected error from function RandomInt")
	}
}

type PointerStructA struct {
	SomeStruct *SomeStruct
}
type PointerStructB struct {
	PointA PointerStructA
}

type PointerC struct {
	TaggedStruct *TaggedStruct
}

func TestStructPointer(t *testing.T) {
	a := new(PointerStructB)
	err := FakeData(a)
	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}
	t.Logf(" A value: %+v , Somestruct Value: %+v  ", a, a)

	tagged := new(PointerC)
	err = FakeData(tagged)
	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}
	t.Logf(" tagged value: %+v , TaggedStruct Value: %+v  ", a, a.PointA.SomeStruct)
}

type CustomString string
type CustomInt int
type CustomMap map[string]string
type CustomPointerStruct PointerStructB
type CustomTypeStruct struct {
	CustomString        CustomString `faker:"len=2"`
	CustomInt           CustomInt    `faker:"boundary_start=0, boundary_end=2"`
	CustomMap           CustomMap    `faker:"len=2"`
	CustomPointerStruct CustomPointerStruct
}

func TestCustomType(t *testing.T) {
	a := new(CustomTypeStruct)
	err := FakeData(a)
	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}
	t.Logf(" A value: %+v , Somestruct Value: %+v  ", a, a)
}

type SampleStruct struct {
	name string
	Age  int
}

func (s SampleStruct) GetName() string {
	return s.name
}

func TestUnexportedFieldStruct(t *testing.T) {
	// This test is to ensure that the faker won't panic if trying to fake data on struct that has unexported field
	a := new(SampleStruct)
	err := FakeData(a)

	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
		t.FailNow()
	}
	t.Logf(" A value: %+v , SampleStruct Value: %+v  ", a, a)
}

func TestPointerToCustomScalar(t *testing.T) {
	// This test is to ensure that the faker won't panic if trying to fake data on struct that has field
	a := new(CustomInt)
	err := FakeData(a)

	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}
	t.Logf(" A value: %+v , Custom scalar Value: %+v  ", a, a)
}

type PointerCustomIntStruct struct {
	V *CustomInt
}

func TestPointerToCustomIntStruct(t *testing.T) {
	// This test is to ensure that the faker won't panic if trying to fake data on struct that has field
	a := new(PointerCustomIntStruct)
	err := FakeData(a)

	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}
	t.Logf(" A value: %+v , PointerCustomIntStruct scalar Value: %+v  ", a, a)
}

func TestSkipField(t *testing.T) {
	// This test is to ensure that the faker won't fill field with tag skip

	a := struct {
		ID                    int
		ShouldBeSkipped       int `faker:"-"`
		ShouldBeSkippedFilled int `faker:"-"`
	}{}

	a.ShouldBeSkippedFilled = 10

	err := FakeData(&a)

	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}

	if a.ShouldBeSkipped != 0 {
		t.Error("Expected that field will be skipped")
	}

	if a.ShouldBeSkippedFilled != 10 {
		t.Error("Expected that field will be skipped")
	}
}

type Student struct {
	Name   string
	School School `faker:"custom-school"`
}
type School struct {
	Location string
}

func TestExtend(t *testing.T) {
	// This test is to ensure that faker can be extended new providers

	t.Run("test-string", func(t *testing.T) {
		a := struct {
			ID string `faker:"test"`
		}{}

		err := AddProvider("test", func(v reflect.Value) (any, error) {
			return "test", nil
		})

		if err != nil {
			t.Error("Expected Not Error, But Got: ", err)
		}

		err = FakeData(&a)

		if err != nil {
			t.Error("Expected Not Error, But Got: ", err)
		}

		if a.ID != "test" {
			t.Error("ID should be equal test value")
		}
	})

	t.Run("test-struct", func(t *testing.T) {
		a := &Student{}
		err := AddProvider("custom-school", func(v reflect.Value) (any, error) {

			sch := School{
				Location: "North Kindom",
			}

			return sch, nil
		})

		if err != nil {
			t.Error("Expected Not Error, But Got: ", err)
		}

		err = FakeData(&a)

		if err != nil {
			t.Error("Expected Not Error, But Got: ", err)
		}

		if a.School.Location != "North Kindom" {
			t.Error("ID should be equal test value")
		}
	})

	type CustomTypeOverSlice []byte
	type CustomThatUsesSlice struct {
		UUID CustomTypeOverSlice `faker:"custom-type-over-slice"`
	}

	t.Run("test-with-custom-slice-type", func(t *testing.T) {
		a := CustomThatUsesSlice{}
		err := AddProvider("custom-type-over-slice", func(v reflect.Value) (any, error) {
			return CustomTypeOverSlice{0, 1, 2, 3, 4}, nil
		})

		if err != nil {
			t.Error("Expected Not Error, But Got: ", err)
		}

		err = FakeData(&a)

		if err != nil {
			t.Error("Expected Not Error, But Got: ", err)
		}

		if reflect.DeepEqual(a.UUID, []byte{0, 1, 2, 3, 4}) {
			t.Error("UUID should equal test value")
		}
	})

	type MyInt int
	type Sample struct {
		Value []MyInt `faker:"myint"`
	}

	t.Run("test with type alias for int", func(t *testing.T) {
		a := Sample{}
		sliceLen := 10
		err := AddProvider("myint", func(v reflect.Value) (any, error) {
			r1 := mathrand.New(NewSafeSource(mathrand.NewSource(time.Now().UnixNano())))
			r := make([]MyInt, sliceLen)
			for i := range r {
				r[i] = MyInt(r1.Intn(100))
			}
			return r, nil
		})

		if err != nil {
			t.Error("Expected Not Error, But Got: ", err)
		}

		err = FakeData(&a)

		if err != nil {
			t.Error("Expected Not Error, But Got: ", err)
		}

		if len(a.Value) != sliceLen {
			t.Errorf("Expected a slice of length %v but got %v", sliceLen, len(a.Value))
		}

	})

}

func TestTagAlreadyExists(t *testing.T) {
	// This test is to ensure that existing tag cannot be rewritten

	err := AddProvider(EmailTag, func(v reflect.Value) (any, error) {
		return nil, nil
	})

	if err == nil || err.Error() != fakerErrors.ErrTagAlreadyExists {
		t.Error("Expected ErrTagAlreadyExists Error,  But Got: ", err)
	}
}

func TestRemoveProvider(t *testing.T) {
	err := AddProvider("new_test_tag", func(v reflect.Value) (any, error) {
		return "test", nil
	})
	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}

	err = RemoveProvider("new_test_tag")
	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}
}

func TestTagDoesNotExist(t *testing.T) {
	err := RemoveProvider("not_existing_test_tag")

	if err == nil || err.Error() != fakerErrors.ErrTagDoesNotExist {
		t.Error("Expected ErrTagDoesNotExist Error,  But Got: ", err)
	}
}

func TestTagWithPointer(t *testing.T) {

	type TestStruct struct {
		FirstName  *string  `json:"first_name,omitempty" faker:"first_name_male"`
		Email      *string  `json:"email,omitempty" faker:"email"`
		Latitude   *float64 `faker:"lat"`
		Latitude32 *float32 `faker:"lat"`
		UnixTime   *int64   `faker:"unix_time"`
		School     *School  `faker:"school"`
	}
	// With custom provider
	err := AddProvider("school", func(v reflect.Value) (any, error) {
		return &School{Location: "Jakarta"}, nil
	})
	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}
	var sample TestStruct
	err = FakeData(&sample)
	if err != nil {
		t.Error("Expected Not Error, But Got: ", err)
	}

	// Assert
	if sample.FirstName == nil || *sample.FirstName == "" {
		t.Error("Expected filled but got empty")
	}
	if sample.Email == nil || *sample.Email == "" {
		t.Error("Expected filled but got empty")
	}
	if sample.Latitude == nil || *sample.Latitude == 0 {
		t.Error("Expected filled but got empty")
	}
	if sample.Latitude32 == nil || *sample.Latitude32 == 0 {
		t.Error("Expected filled but got empty")
	}

	if sample.UnixTime == nil || *sample.UnixTime == 0 {
		t.Error("Expected filled but got empty")
	}

	if sample.School == nil || sample.School.Location == "" {
		t.Error("Expected filled but got empty")
	}
}

func TestItOverwritesDefaultValueIfKeepIsSet(t *testing.T) {
	type TestStruct struct {
		Email string `json:"email,omitempty" faker:"email,keep"`
	}

	test := TestStruct{}

	err := FakeData(&test)
	if err != nil {
		t.Error("expected not error, but got: ", err)
	}

	if test.Email == "" {
		t.Error("expected filled but got empty")
	}
}
func TestItKeepsStructPropertyWhenTagKeepIsSet(t *testing.T) {
	type TestStruct struct {
		FirstName string            `json:"first_name,omitempty" faker:"first_name_male,keep"`
		Email     string            `json:"email,omitempty" faker:"email,keep"`
		Map       map[string]string `json:"map,omitempty" faker:"keep"`
	}

	firstName := "Heino van der Laien"
	m := map[string]string{"foo": "bar"}
	test := TestStruct{
		FirstName: firstName,
		Map:       m,
	}

	err := FakeData(&test)
	if err != nil {
		t.Error("expected not error, but got: ", err)
	}

	if test.FirstName != firstName {
		t.Fatalf("expected: %s, but got: %s", firstName, test.FirstName)
	}

	for k, v := range m {
		if test.Map[k] != v {
			t.Fatalf("expected: %s, but got: %s", m, test.Map)
		}
	}

	if test.Email == "" {
		t.Error("expected filled but got empty")
	}
}

func TestItThrowsAnErrorWhenKeepIsUsedOnIncomparableType(t *testing.T) {
	type TypeStructWithStruct struct {
		Struct struct{} `faker:"first_name_male,keep"`
	}
	type TypeStructWithSlice struct {
		Slice []string `faker:"first_name_male,keep"`
	}
	type TypeStructWithArray struct {
		Array [4]string `faker:"first_name_male,keep"`
	}

	withStruct := TypeStructWithStruct{}
	withSlice := TypeStructWithSlice{}
	withArray := TypeStructWithArray{}

	for _, item := range []any{withArray, withStruct, withSlice} {
		err := FakeData(&item)
		if err == nil {
			t.Errorf("expected error, but got nil")
		}
	}
}

func TestItThrowsAnErrorWhenPointerToInterfaceIsUsed(t *testing.T) {
	type PtrToInterface struct {
		Interface *any
	}

	interfacePtr := PtrToInterface{}

	err := FakeData(&interfacePtr)
	if err == nil {
		t.Errorf("expected error, but got nil")
	}
}

func TestItThrowsAnErrorWhenZeroValueWithKeepAndUnsupportedTagIsUsed(t *testing.T) {
	type String struct {
		StringVal string `faker:"keep,unsupported"`
	}

	val := String{}

	err := FakeData(&val)
	if err == nil {
		t.Errorf("expected error, but got nil")
	}
}

func TestUnique(t *testing.T) {
	type UniqueStruct struct {
		StringVal string `faker:"word,unique"`
		IntVal    int    `faker:"unique"`
	}

	for range 50 {
		val := UniqueStruct{}
		err := FakeData(&val)
		if err != nil {
			t.Fatal("can't fake the unique data", err)
		}
	}

	found := []any{}
	uniqueVal, _ := uniqueValues.Load("word")
	uniqueValArr := uniqueVal.([]any)
	for _, v := range uniqueValArr {
		if slices.Contains(found, v) {
			t.Errorf("expected unique values, found \"%s\" at least twice", v)
			ResetUnique()
			return
		}
		found = append(found, v)
	}

	ResetUnique()
}

func TestUniqueInConcurrentParallel(t *testing.T) {
	t.Parallel()

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		Username(options.WithGenerateUniqueValues(true))
	}()

	go func() {
		defer wg.Done()
		IPv4(options.WithGenerateUniqueValues(true))
	}()

	go func() {
		defer wg.Done()
		Email(options.WithGenerateUniqueValues(true))
	}()

	wg.Wait()
}

func TestFlagsAfterSpace(t *testing.T) {
	for tag, want := range map[string]structTag{
		"word, unique":                    {fieldType: "word", unique: true},
		"unique, word":                    {fieldType: " word", unique: true},
		"email, keep":                     {fieldType: "email", keepOriginal: true},
		"email, keep, unique":             {fieldType: "email", keepOriginal: true, unique: true},
		" unique":                         {unique: true},
		"slice_len=2, unique":             {fieldType: "slice_len=2", unique: true},
		"unique, template:{{.A}}":         {isTemplate: true, template: "{{.A}}", unique: true},
		"template:{{.A}}, unique":         {isTemplate: true, template: "{{.A}}, unique"},
		"oneof: unique, keep, other":      {fieldType: "oneof: unique, keep, other"},
		"oneof: common, rare, unique":     {fieldType: "oneof: common, rare, unique"},
		"keep, oneof: common, rare, keep": {fieldType: "keep, oneof: common, rare, keep", keepOriginal: true},
	} {
		field := reflect.StructField{Name: "X", Type: reflect.TypeOf(""), Tag: reflect.StructTag(`faker:"` + tag + `"`)}
		sample := reflect.New(reflect.StructOf([]reflect.StructField{field})).Elem().Interface()
		if got := tagOf(t, sample); got != want {
			t.Errorf("tag %q decoded to %+v, want %+v", tag, got, want)
		}
	}
}

func TestUniqueAfterSpace(t *testing.T) {
	type UniqueStruct struct {
		Gender string `faker:"gender, unique"`
	}
	t.Cleanup(ResetUnique)

	seen := map[string]bool{}
	for range 50 {
		var val UniqueStruct
		if err := FakeData(&val); err != nil {
			// all the values were used, which only happens if they are tracked
			return
		}
		if seen[val.Gender] {
			t.Fatalf("got %q twice", val.Gender)
		}
		seen[val.Gender] = true
	}
}

func TestKeepAfterSpace(t *testing.T) {
	type KeepStruct struct {
		Email string `faker:"email, keep"`
	}

	val := KeepStruct{Email: "me@example.com"}
	if err := FakeData(&val); err != nil {
		t.Fatal(err)
	}
	if val.Email != "me@example.com" {
		t.Errorf("the value was replaced with %q", val.Email)
	}
}

func TestUniqueReset(t *testing.T) {
	type String struct {
		StringVal string `faker:"word,unique"`
	}

	for range 20 {
		val := String{}
		err := FakeData(&val)
		if err != nil {
			t.Fatal("can't fake the unique data", err)
		}
	}

	ResetUnique()
	var getSize = func(m *sync.Map) (count int) {
		m.Range(func(_, _ any) bool {
			count++
			return true
		})
		return
	}

	length := getSize(uniqueValues)
	if length > 0 {
		t.Errorf("expected empty uniqueValues map, but got a length of %d", length)
	}
}

func TestUniqueFailure(t *testing.T) {
	type String struct {
		StringVal string `faker:"word,unique"`
	}

	hasError := false
	length := len(wordList) + 1
	for range length {
		val := String{}
		err := FakeData(&val)
		if err != nil {
			hasError = true
			break
		}
	}

	ResetUnique()
	if !hasError {
		t.Errorf("expected error, but got nil")
	}
}

func TestOneOfTag__GoodInputs(t *testing.T) {

	type CustomOneString struct {
		PaymentType string `faker:"oneof: credit card"`
	}

	t.Run("creates one of the desired string values", func(t *testing.T) {
		a := CustomOneString{}
		err := FakeData(&a)
		if err != nil {
			t.Errorf("expected no error, but got %v", err)
		}
		if a.PaymentType != "credit card" {
			t.Errorf(
				"expected credit card but got %v",
				a.PaymentType,
			)
		}
	})

	type CustomTwoString struct {
		PaymentType string `faker:"oneof: credit card, paypal"`
	}

	t.Run("creates one of the desired string values", func(t *testing.T) {
		a := CustomTwoString{}
		err := FakeData(&a)
		if err != nil {
			t.Errorf("expected no error, but got %v", err)
		}
		one := a.PaymentType == "credit card"
		two := a.PaymentType == "paypal"

		if !one && !two {
			t.Errorf(
				"expected either %v or %v but got %v",
				"credit card",
				"paypal",
				a.PaymentType,
			)
		}
	})

	type CustomMultiString struct {
		PaymentType string `faker:"oneof: cc, check, paypal, bank account"`
	}
	t.Run("creates only one of the desired string values from many", func(t *testing.T) {
		a := CustomMultiString{}
		err := FakeData(&a)
		if err != nil {
			t.Errorf("expected no error, but got %v", err)
		}
		one := a.PaymentType == "cc"
		two := a.PaymentType == "paypal"
		three := a.PaymentType == "check"
		four := a.PaymentType == "bank account"

		if !one && !two && !three && !four {
			t.Errorf(
				"expected either %v or %v or %v or %v but got %v",
				"cc",
				"paypal",
				"check",
				"bank account",
				a.PaymentType,
			)
		}
	})

	type CustomOneofInt1 struct {
		Age int `faker:"oneof: 16, 18, 21"`
	}

	t.Run("should pick one of the number args", func(t *testing.T) {
		a := CustomOneofInt1{}
		err := FakeData(&a)
		if err != nil {
			t.Errorf("expected no error, but got %v", err)
		}
		one := a.Age == 16
		two := a.Age == 18
		three := a.Age == 21
		actual := a.Age
		if !one && !two && !three {
			t.Errorf(
				"expected either %v, %v, or %v, but got %v",
				16, 18, 21, actual,
			)
		}
	})

	type CustomOneofInt struct {
		Age int `faker:"oneof: 15"`
	}

	t.Run("errors when tag is not used correctly int only one argument", func(t *testing.T) {
		a := CustomOneofInt{}
		err := FakeData(&a)
		if err != nil {
			t.Errorf("expected no error, but got %v", err)
		}
		if a.Age != 15 {
			t.Errorf(
				"expected either %v, but got %v",
				15, a.Age,
			)
		}
	})

	type CustomFloat1 struct {
		Price float32 `faker:"oneof: 3.14, 15.92"`
	}

	t.Run("correctly picks one of the float32s", func(t *testing.T) {
		a := CustomFloat1{}
		err := FakeData(&a)
		if err != nil {
			t.Error("expected no error but got ", err)
		}
		one := a.Price == 3.14
		two := a.Price == 15.92

		if !one && !two {
			t.Errorf("expected either %v or %v but got %v", 3.14, 15.92, a.Price)
		}
	})

	type CustomFloat2 struct {
		Price float32 `faker:"oneof: 1848205.48483727"`
	}

	t.Run("errors when tag is not used correctly float32 only one argument", func(t *testing.T) {
		a := CustomFloat2{}
		err := FakeData(&a)
		if err != nil {
			t.Error("expected no error but got ", err)
		}
		if a.Price != float32(1848205.48483727) {
			t.Errorf("expected either %v but got %v", 1848205.48483727, a.Price)
		}
	})

	type CustomFloat3 struct {
		Price float64 `faker:"oneof: 1848205.48483727"`
	}

	t.Run("errors when tag is not used correctly float64 only one argument", func(t *testing.T) {
		a := CustomFloat3{}
		err := FakeData(&a)
		if err != nil {
			t.Error("expected no error but got ", err)
		}
		if a.Price != float64(1848205.48483727) {
			t.Errorf("expected either %v but got %v", 1848205.48483727, a.Price)
		}
	})

	type CustomFloat6 struct {
		Price float64 `faker:"oneof: 34566872.57446732, 969525372.57563314"`
	}

	t.Run("correctly picks one of the float64s", func(t *testing.T) {
		a := CustomFloat6{}
		err := FakeData(&a)
		if err != nil {
			t.Error("expected no error but got ", err)
		}
		const first = 34566872.57446732
		const second = 969525372.57563314
		one := a.Price == first
		two := a.Price == second

		if !one && !two {
			t.Errorf("expected either %v or %v but got %v", first, second, a.Price)
		}
	})

	type CustomTypeLotsOfInts struct {
		Age1 int64  `faker:"oneof: 1, 2"`
		Age2 int32  `faker:"oneof: 3, 5"`
		Age3 int16  `faker:"oneof: 8, 13"`
		Age4 int8   `faker:"oneof: 21, 34"`
		Age5 int    `faker:"oneof: 55, 89"`
		Age6 uint64 `faker:"oneof: 2, 4"`
		Age7 uint32 `faker:"oneof: 6, 8"`
		Age8 uint16 `faker:"oneof: 10, 12"`
		Age9 uint8  `faker:"oneof: 3, 5"`
		Age0 uint   `faker:"oneof: 7, 9"`
	}

	t.Run("Should support all the int types", func(t *testing.T) {
		a := CustomTypeLotsOfInts{}
		err := FakeData(&a)
		if err != nil {
			t.Errorf("expected no error but got %v", err)
		}
	})

	type CustomTypeLotsOfPtrNumbers struct {
		Age1 *int64  `faker:"oneof: 1, 2"`
		Age2 *int32  `faker:"oneof: 3, 5"`
		Age3 *int16  `faker:"oneof: 8, 3"`
		Age4 *int8   `faker:"oneof: 7, 9"`
		Age5 *int    `faker:"oneof: 6, 2"`
		Age6 *uint64 `faker:"oneof: 2, 4"`
		Age7 *uint32 `faker:"oneof: 6, 8"`
		Age8 *uint16 `faker:"oneof: 9, 6"`
		Age9 *uint8  `faker:"oneof: 3, 5"`
		Age0 *uint   `faker:"oneof: 1, 4"`
	}

	t.Run("Should support all the ptr number types", func(t *testing.T) {
		a := CustomTypeLotsOfPtrNumbers{}
		err := FakeData(&a)
		if err != nil {
			t.Errorf("expected no error but got %v", err)
		}
		val := reflect.ValueOf(a)

		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).IsZero() {
				t.Errorf("%s: expected non-nil but got %v", val.Type().Field(i).Name, val.Field(i).Interface())
				continue
			}
			strVal := fmt.Sprintf("%d", val.Field(i).Elem().Interface())
			if len(strVal) != 1 {
				t.Errorf("%s: expected [0,9] but got %s", val.Type().Field(i).Name, strVal)
			}
		}

	})
}

func TestOneOfTag__ValueContainsLenOrLang(t *testing.T) {
	// Issue #15: extractStringFromTag treated the substrings "len" and "lang"
	// inside oneof values as len= / lang= options, so tags such as
	// `oneof: Bedrijfsmatig handelen` returned ErrWrongFormattedTag.
	type WithLenSubstring struct {
		Trade string `faker:"oneof: Bedrijfsmatig handelen, particulier"`
	}
	type WithLangSubstring struct {
		Word string `faker:"oneof: language, slang, length"`
	}

	for range 20 {
		var trade WithLenSubstring
		if err := FakeData(&trade); err != nil {
			t.Fatalf("FakeData with oneof value containing %q: %v", "len", err)
		}
		if trade.Trade != "Bedrijfsmatig handelen" && trade.Trade != "particulier" {
			t.Fatalf("unexpected oneof value %q", trade.Trade)
		}

		var word WithLangSubstring
		if err := FakeData(&word); err != nil {
			t.Fatalf("FakeData with oneof value containing %q: %v", "lang", err)
		}
		if word.Word != "language" && word.Word != "slang" && word.Word != "length" {
			t.Fatalf("unexpected oneof value %q", word.Word)
		}
	}

	// Real len= and lang= options must still be honored.
	type WithLenAndLang struct {
		Value string `faker:"len=8,lang=eng"`
	}
	var v WithLenAndLang
	if err := FakeData(&v); err != nil {
		t.Fatalf("FakeData with len and lang: %v", err)
	}
	if len(v.Value) != 8 {
		t.Fatalf("len=8: got %q (len %d)", v.Value, len(v.Value))
	}

	// A malformed lang option next to a valid len option must still be rejected.
	for _, tag := range []string{"len=5,lang=ENG", "len=5,lang=xx", "len=5,lang="} {
		_, err := extractStringFromTag(tag, *options.BuildOptions(nil))
		want := fmt.Sprintf(fakerErrors.ErrWrongFormattedTag, tag)
		if err == nil || err.Error() != want {
			t.Errorf("tag %q: got error %v, want %q", tag, err, want)
		}
	}
}

func TestOneOfTag__BadInputsForFloats(t *testing.T) {

	type CustomWrongFloat1 struct {
		Price float32 `faker:"oneof:"`
	}

	t.Run("errors when tag is not used correctly no args float32", func(t *testing.T) {
		a := CustomWrongFloat1{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrNotEnoughTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongFloat2 struct {
		Price float32 `faker:"oneof: 15.5: 18.9, 35.4747"`
	}

	t.Run("errors when tag is not used correctly float32 invalid argument separator", func(t *testing.T) {
		a := CustomWrongFloat2{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrUnsupportedTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongFloat3 struct {
		Price float32 `faker:"oneof: 1648.4564673, 894572.997376, oops"`
	}

	t.Run("errors when tag is not used correctly float32 invalid argument type", func(t *testing.T) {
		a := CustomWrongFloat3{}
		err := FakeData(&a)
		if err == nil {
			t.Fatal("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrUnsupportedTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongFloat5 struct {
		Price float32 `faker:"oneof: 15,,16,17"`
	}

	t.Run("errors when tag is not used correctly float32 only one argument", func(t *testing.T) {
		a := CustomWrongFloat5{}
		err := FakeData(&a)
		if err == nil {
			t.Fatal("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrDuplicateSeparator
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongFloat7 struct {
		Price float64 `faker:"oneof:"`
	}

	t.Run("errors when tag is not used correctly no args float64", func(t *testing.T) {
		a := CustomWrongFloat7{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
			return
		}
		actual := err.Error()
		expected := fakerErrors.ErrNotEnoughTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongFloat8 struct {
		Price float64 `faker:"oneof: 157285.842725: 184028.474729, 3574626.4747"`
	}

	t.Run("errors when tag is not used correctly float64 invalid argument separator", func(t *testing.T) {
		a := CustomWrongFloat8{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrUnsupportedTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongFloat9 struct {
		Price float64 `faker:"oneof: 1648.4564673, 894572.997376, oops"`
	}

	t.Run("errors when tag is not used correctly float64 invalid argument type", func(t *testing.T) {
		a := CustomWrongFloat9{}
		err := FakeData(&a)
		if err == nil {
			t.Fatal("expected error, but got no error", err)
		}
		actual := err.Error()
		expected := fakerErrors.ErrUnsupportedTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongFloat11 struct {
		Price float64 `faker:"oneof: 15,,16,17"`
	}

	t.Run("errors when tag is not used correctly float64 only one argument", func(t *testing.T) {
		a := CustomWrongFloat11{}
		err := FakeData(&a)
		if err == nil {
			t.Fatal("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrDuplicateSeparator
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

}

func TestOneOfTag__BadInputsForStrings(t *testing.T) {

	type CustomOneofWrongString struct {
		PaymentType string `faker:"oneof:"`
	}

	t.Run("errors when tag is not used correctly string no args", func(t *testing.T) {
		a := CustomOneofWrongString{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrNotEnoughTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomOneofWrongString1 struct {
		PaymentType string `faker:"oneof"`
	}

	t.Run("errors when tag is not used correctly string no args or even colon separator", func(t *testing.T) {
		a := CustomOneofWrongString1{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrUnsupportedTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomOneofWrongString2 struct {
		PaymentType string `faker:"oneof: cc: check, bank"`
	}

	t.Run("errors when tag is not used correctly string invalid argument separator", func(t *testing.T) {
		a := CustomOneofWrongString2{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrUnsupportedTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongString4 struct {
		PaymentType string `faker:"oneof: ,,,cc, credit card,,"`
	}

	t.Run("errors when tag is not used correctly string duplicate separator", func(t *testing.T) {
		a := CustomWrongString4{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrDuplicateSeparator
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

}

func TestOneOfTag__BadInputsForInts(t *testing.T) {

	type CustomTypeInt64Wrong struct {
		Age int64 `faker:"oneof: 1_000_000, oops"`
		Avg int64 `faker:"boundary_start=31, boundary_end=88"`
	}

	t.Run("should error for int64 with bad tag arguments", func(t *testing.T) {
		a := CustomTypeInt64Wrong{}
		err := FakeData(&a)
		t.Log(a.Age, a.Avg)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

	type CustomTypeInt32Wrong struct {
		Age int32 `faker:"oneof: 1_000_000, oops"`
	}

	t.Run("should error for int32 with bad tag arguments", func(t *testing.T) {
		a := CustomTypeInt32Wrong{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

	type CustomTypeInt16Wrong struct {
		Age int16 `faker:"oneof: 1_000, oops"`
	}

	t.Run("should error for int16 with bad tag arguments", func(t *testing.T) {
		a := CustomTypeInt16Wrong{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

	type CustomTypeInt8Wrong struct {
		Age int8 `faker:"oneof: 250, oops"`
	}

	t.Run("should error for int8 with bad tag arguments", func(t *testing.T) {
		a := CustomTypeInt8Wrong{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

	type CustomTypeUint64Wrong struct {
		Age uint64 `faker:"oneof: 250_000_000, oops"`
	}

	t.Run("should error for uint64 with bad tag arguments", func(t *testing.T) {
		a := CustomTypeUint64Wrong{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

	type CustomTypeUint32Wrong struct {
		Age uint32 `faker:"oneof: 2_000_000, oops"`
	}

	t.Run("should error for uint32 with bad tag arguments", func(t *testing.T) {
		a := CustomTypeUint32Wrong{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

	type CustomTypeUint16Wrong struct {
		Age uint16 `faker:"oneof: 2_000, oops"`
	}

	t.Run("should error for uint16 with bad tag arguments", func(t *testing.T) {
		a := CustomTypeUint16Wrong{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

	type CustomTypeUint8Wrong struct {
		Age uint8 `faker:"oneof: 400, oops"`
	}

	t.Run("should error for uint8 with bad tag arguments", func(t *testing.T) {
		a := CustomTypeUint8Wrong{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

	type CustomOneofWrongInt struct {
		Age int `faker:"oneof:"`
	}

	t.Run("errors when tag is not used correctly no args int", func(t *testing.T) {
		a := CustomOneofWrongInt{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrNotEnoughTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomOneofWrongInt2 struct {
		Age int `faker:"oneof: 15: 18, 35"`
	}

	t.Run("errors when tag is not used correctly int invalid argument separator", func(t *testing.T) {
		a := CustomOneofWrongInt2{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrUnsupportedTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomOneofWrongInt3 struct {
		Age int `faker:"oneof: 15, 18, oops"`
	}

	t.Run("errors when tag is not used correctly int invalid argument type", func(t *testing.T) {
		a := CustomOneofWrongInt3{}
		err := FakeData(&a)
		if err == nil {
			t.Fatal("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrUnsupportedTagArguments
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomWrongInt5 struct {
		Age int `faker:"oneof: 15,,16,17"`
	}

	t.Run("errors when tag is not used correctly int only one argument", func(t *testing.T) {
		a := CustomWrongInt5{}
		err := FakeData(&a)
		if err == nil {
			t.Fatal("expected error, but got no error")
		}
		actual := err.Error()
		expected := fakerErrors.ErrDuplicateSeparator
		if actual != expected {
			t.Errorf("expected %v, but got %v", expected, actual)
		}
	})

	type CustomTypeNegativeUnsigned struct {
		Age uint `faker:"oneof: -45, -42"`
	}

	t.Run("passing a negative int to an unsigned int should cause error", func(t *testing.T) {
		a := CustomTypeNegativeUnsigned{}
		err := FakeData(&a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		expected := fakerErrors.ErrUnsupportedTagArguments
		actual := err.Error()
		if expected != actual {
			t.Errorf("expected %v but got %v", expected, actual)
		}
	})

}

func TestFakeData3(t *testing.T) {
	t.Run("test nil pointer", func(t *testing.T) {
		var a *int
		err := FakeData(a)
		if err == nil {
			t.Errorf("expected error but got nil")
		}
		actual := err.Error()
		expected1 := "Use sample:=new"
		expected2 := "faker.FakeData(sample) instead"
		if !strings.Contains(actual, expected1) && !strings.Contains(actual, expected2) {
			t.Errorf("expected %v to contain %v & %v", actual, expected1, expected2)
		}
	})
}

// getStringLen for language independent string length
func utfLen(value string) int {
	var r int
	fmt.Println(len(value))
	for i := 0; i < len(value); {
		_, size := utf8.DecodeRuneInString(value[i:])
		i += size
		r++
	}
	return r
}

func TestRandomMaxMinMapSliceSize(t *testing.T) {
	type SliceMap struct {
		Slice []int
		Map   map[string]int
	}

	for _, c := range []struct {
		max, min, expect int
	}{
		{2, 1, 1}, // [1,2) => always 1
		{2, 2, 2},
		{2, 3, 3}, // if min >= max, result will always be min
	} {

		s := SliceMap{}
		err := FakeData(&s, options.WithRandomMapAndSliceMaxSize(uint(c.max)),
			options.WithRandomMapAndSliceMinSize(uint(c.min)))
		if err != nil {
			t.Error(err)
		}

		if len(s.Map) > c.expect {
			t.Errorf("map (len:%d) not expect length with test case %+v\n", len(s.Map), c)
		}

		if len(s.Slice) != c.expect {
			t.Errorf("slice (len:%d) not expect length with test case %+v\n", len(s.Slice), c)
		}
	}

	orimax, orimin := randomMaxSize, randomMinSize
	defer func() {
		err := SetRandomMapAndSliceMaxSize(orimax)
		if err != nil {
			t.Fatal(err)
		}
	}()
	defer func() {
		err := SetRandomMapAndSliceMinSize(orimin)
		if err != nil {
			t.Fatal(err)
		}
	}()

	for _, c := range []struct {
		max, min, expect int
	}{
		{2, 1, 1}, // [1,2) => always 1
		{2, 2, 2},
		{2, 3, 3}, // if min >= max, result will always be min
	} {
		err := SetRandomMapAndSliceMaxSize(c.max)
		if err != nil {
			t.Fatal(err)
		}
		err = SetRandomMapAndSliceMinSize(c.min)
		if err != nil {
			t.Fatal(err)
		}
		s := SliceMap{}
		err = FakeData(&s)
		if err != nil {
			t.Error(err)
		}

		if len(s.Map) > c.expect {
			t.Errorf("map (len:%d) not expect length with test case %+v\n", len(s.Map), c)
		}

		if len(s.Slice) != c.expect {
			t.Errorf("slice (len:%d) not expect length with test case %+v\n", len(s.Slice), c)
		}
	}
}

func TestRandomMapSliceSize(t *testing.T) {
	// test if old func behaves the same
	type SliceMap struct {
		Slice []int
		Map   map[string]int
	}
	expect := 5
	for range 10 {
		s := SliceMap{}
		err := FakeData(&s, options.WithRandomMapAndSliceMaxSize(uint(expect)))
		if err != nil {
			t.Error(err)
		}

		if len(s.Map) >= 5 {
			t.Errorf("map (len:%d) is greater than expected length %d", len(s.Map), expect)
		}

		if len(s.Slice) >= expect {
			t.Errorf("slice (len:%d) not expect length with test case %+v\n", len(s.Slice), expect)
		}
	}
}

// TestNestedSliceSizeOption reproduces the performance issue from
// https://github.com/go-faker/faker/issues/42: generating a large outer []User slice whose
// User structs each contain nested []Location and []Service slices must not cause exponential
// memory growth. Without WithNestedRandomMapAndSliceSize the outer size (500) would propagate
// into every nested slice, producing 500*500 = 250 000 Location structs instead of ~2500.
func TestNestedSliceSizeOption(t *testing.T) {
	type Location struct {
		Name    string
		Address string
	}
	type Service struct {
		Name        string
		Description string
	}
	type User struct {
		Name      string
		Email     string
		Locations []Location
		Services  []Service
	}

	const outerSize = 500
	const nestedMax = 5

	var users []User
	err := FakeData(&users,
		options.WithRandomMapAndSliceMaxSize(outerSize),
		options.WithRandomMapAndSliceMinSize(outerSize),
		options.WithNestedRandomMapAndSliceSize(1, nestedMax),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(users) != outerSize {
		t.Fatalf("expected %d users, got %d", outerSize, len(users))
	}
	for i, u := range users {
		if len(u.Locations) > nestedMax {
			t.Errorf("user %d: Locations len %d exceeds nested max %d", i, len(u.Locations), nestedMax)
		}
		if len(u.Services) > nestedMax {
			t.Errorf("user %d: Services len %d exceeds nested max %d", i, len(u.Services), nestedMax)
		}
	}
}

// TestNestedSliceSizeDefaultBehavior ensures that without WithNestedRandomMapAndSliceSize,
// the original behavior is preserved: sizes propagate to all nesting levels.
func TestNestedSliceSizeDefaultBehavior(t *testing.T) {
	type Location struct {
		Name string
	}
	type User struct {
		Name      string
		Locations []Location
	}

	const size = 3
	var users []User
	err := FakeData(&users,
		options.WithRandomMapAndSliceMaxSize(size),
		options.WithRandomMapAndSliceMinSize(size),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != size {
		t.Fatalf("expected %d users, got %d", size, len(users))
	}
	for i, u := range users {
		if len(u.Locations) != size {
			t.Errorf("user %d: expected Locations len %d, got %d", i, size, len(u.Locations))
		}
	}
}

func TestWithTagName(t *testing.T) {
	a := TaggedStruct{}
	if err := FakeData(&a, options.WithTagName("custom_tag_name")); err != nil {
		t.Error(err)
	}

	if err := assertAllStructFieldsNonZero(a); err != nil {
		t.Error(err)
	}
}

// assertAllStructFieldsNonZero asserts that the given struct s has all fields set to a non-zero value.
// s must be a struct or a pointer to a struct, the function panics otherwise.
func assertAllStructFieldsNonZero(s any) error {
	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		panic("passed interface is not a struct or a pointer to a struct")
	}

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		zero := reflect.Zero(field.Type())

		if reflect.DeepEqual(field.Interface(), zero.Interface()) {
			return fmt.Errorf("field '%s' has a zero value", v.Type().Field(i).Name)
		}
	}

	return nil
}

func TestWithFieldsToIgnore(t *testing.T) {
	a := AStruct{}
	if err := FakeData(&a, options.WithFieldsToIgnore("Height", "Name")); err != nil {
		t.Error(err)
	}

	if a.Height != 0 {
		t.Errorf("Height expected to be ignored")
	}
	if a.AnotherStruct.Name != "" {
		t.Errorf("Name expected to be ignored")
	}
	if a.AnotherStruct.Image == "" {
		t.Errorf("other fields are affected")
	}
}

func TestWithFieldProvider(t *testing.T) {
	a := AStruct{}
	const heightVal = int64(123)
	const nameVal = "some string"
	if err := FakeData(&a,
		options.WithCustomFieldProvider("Height", func() (any, error) {
			return heightVal, nil
		}),
		options.WithCustomFieldProvider("Name", func() (any, error) {
			return nameVal, nil
		}),
	); err != nil {
		t.Error(err)
	}

	if a.Height != heightVal {
		t.Errorf("expected Height %d, got %d", heightVal, a.Height)
	}
	if a.AnotherStruct.Name != nameVal {
		t.Errorf("expected Name %q, got %q", nameVal, a.AnotherStruct.Name)
	}

	// when provider fails
	if err := FakeData(&a, options.WithCustomFieldProvider("Height", func() (any, error) {
		return nil, fmt.Errorf("test")
	})); err == nil {
		t.Errorf("expected an error, but got nil")
	}
}

type BinaryTreeNode struct {
	Val   int
	Left  *BinaryTreeNode
	Right *BinaryTreeNode
}

type GeneralTreeNode struct {
	Val      int
	Children []*GeneralTreeNode
}

func TestFakeData_RecursiveType(t *testing.T) {
	flatTree := func(root *BinaryTreeNode) []*BinaryTreeNode {
		if root == nil {
			return nil
		}
		ans := []*BinaryTreeNode{root}
		for i := 0; i < len(ans); i++ {
			if ans[i].Left != nil {
				ans = append(ans, ans[i].Left)
			}
			if ans[i].Right != nil {
				ans = append(ans, ans[i].Right)
			}
		}
		return ans
	}
	// depth 1
	var root *BinaryTreeNode
	if err := FakeData(&root); err != nil {
		t.Errorf("%+v", err)
		t.FailNow()
	}
	nodes := flatTree(root)
	if len(nodes) != 3 {
		t.Errorf("expect 3 node, got %d", len(nodes))
		t.FailNow()
	}
	if root == nil || root.Left == nil || root.Left.Left != nil {
		t.Errorf("expect depth: 1")
		t.FailNow()
	}
	// depth 0
	root = nil
	if err := FakeData(&root, options.WithRecursionMaxDepth(0)); err != nil {
		t.Errorf("%+v", err)
		t.FailNow()
	}
	if root == nil || root.Left != nil || root.Right != nil {
		t.Errorf("expect depth: 0")
		t.FailNow()
	}

	// depth 0
	var root2 *GeneralTreeNode
	if err := FakeData(&root2, options.WithRecursionMaxDepth(0)); err != nil {
		t.Errorf("%+v", err)
		t.FailNow()
	}
	if root2 == nil {
		t.Errorf("empty root")
		t.FailNow()
	}
	for _, child := range root2.Children {
		if child != nil {
			t.Errorf("expect depth: 0")
			t.FailNow()
		}
	}
}

func TestFakeDate_ConcurrentSafe(_ *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1000)
	fmt.Println("Running for loop…")
	for i := range 1000 {
		go func(i int) {
			defer wg.Done()
			_ = i
			_ = FirstName()
			_ = LastName()
		}(i)
	}
	wg.Wait()
}

type StructWithInterfaceContainsMethod struct {
	I Interface
}

type Interface interface {
	test()
}

func TestNonEmptyInterface(t *testing.T) {
	var s StructWithInterfaceContainsMethod

	if err := FakeData(&s, options.WithIgnoreInterface(true)); err != nil {
		t.Errorf("%+v", err)
		t.FailNow()
	}
}

type InterfaceStruct struct {
	A string
	B map[string]any
	C map[string]any
	D Interface
	E any
	F map[any]any
	G map[any]any
	H map[any]any
	I []any
	J [2]any
	K [][]any
	L [][2]any
	M [3][2]any
	N map[any][]any
	O []int
}

func TestWithInterfaceStruct(t *testing.T) {
	var s InterfaceStruct
	if err := FakeData(&s, options.WithIgnoreInterface(true)); err != nil {
		t.Errorf("%+v", err)
		t.FailNow()
	}
}

func TestWithInterfaceStructWithIgnoreFalse(t *testing.T) {
	var s InterfaceStruct
	err := FakeData(&s, options.WithIgnoreInterface(false))
	if err == nil {
		t.Errorf("expect error: but got %v", err)
		t.FailNow()
	}
	if err.Error() != "interface{} not allowed" {
		t.Errorf("expect error: \"interface{} not allowed\" but got %v", err.Error())
		t.FailNow()
	}
}

func BenchmarkRandomString(b *testing.B) {
	opt := options.DefaultOption()
	for i := 0; i < b.N; i++ {
		_, err := randomString(10, *opt)
		if err != nil {
			b.Error("Expected NoError, but Got Err:", err)
		}
	}
}

func TestRandomString(t *testing.T) {
	var (
		count = 1000
		set   = map[string]struct{}{}
		opt   = options.DefaultOption()
	)

	for range count {
		str, err := randomString(20, *opt)
		if err != nil {
			t.Error("Expected NoError, but Got Err:", err)
		}
		set[str] = struct{}{}
	}

	if len(set) != count {
		t.Error("random string in set is duplicate")
	}
}

type RedefinedTime time.Time

func TestStructTypeProvidersToBeFilled(t *testing.T) {
	var s struct {
		T  *RedefinedTime
		RP *big.Rat
		R  big.Rat
	}
	if err := FakeData(&s, options.WithStructTypeProviders(RedefinedTime{}, func() (any, error) {
		return time.Now(), nil
	}), options.WithStructTypeProviders(big.Rat{}, func() (any, error) {
		return *big.NewRat(rand.Int63(), rand.Int63n(1<<63-1)+1), nil
	})); err != nil {
		t.Errorf("%+v", err)
		t.FailNow()
	}
	if s.T == nil || time.Time(*s.T).Equal(time.Time{}) {
		t.Errorf("expect RedefinedTime to be filled")
		t.FailNow()
	}
	if s.RP == nil || s.RP.RatString() == "0" {
		t.Errorf("expect *big.Rat field to be filled")
		t.FailNow()
	}
	if s.R.RatString() == "0" {
		t.Errorf("expect big.Rat field to be filled")
		t.FailNow()
	}
}

type FirstStruct struct {
	OneName *string
	Second  []SecondStruct
}
type SecondStruct struct {
	SecondName *string
	Third      map[string]ThirdStruct
}
type ThirdStruct struct {
	ThirdName *string
	Forth     *ForthStruct
}
type ForthStruct struct {
	ForthName *string
	First     *FirstStruct
}

func TestMaxFieldDepthFirstLevel(t *testing.T) {
	var fs FirstStruct
	err := FakeData(&fs, options.WithRandomMapAndSliceMinSize(2), options.WithRandomMapAndSliceMaxSize(3),
		options.WithMaxFieldDepthOption(1))
	if err != nil {
		t.Errorf("expect error: but got %v", err)
		t.FailNow()
	}
	if fs.OneName == nil || len(fs.Second) == 0 {
		t.Errorf("expect first fields to be filled")
		t.FailNow()
	}
	var second = fs.Second[0]
	if second.SecondName != nil || len(second.Third) > 0 {
		t.Errorf("expect second fields not to be filled")
		t.FailNow()
	}
}

func TestMaxFieldDepthSecondLevel(t *testing.T) {
	var fs FirstStruct
	err := FakeData(&fs, options.WithRandomMapAndSliceMinSize(2), options.WithRandomMapAndSliceMaxSize(3),
		options.WithMaxFieldDepthOption(2))
	if err != nil {
		t.Errorf("expect error: but got %v", err)
		t.FailNow()
	}
	if fs.OneName == nil || len(fs.Second) == 0 {
		t.Errorf("expect first fields to be filled")
		t.FailNow()
	}
	var second = fs.Second[0]
	if second.SecondName == nil || len(second.Third) == 0 {
		t.Errorf("expect second fields to be filled")
		t.FailNow()
	}
	var third ThirdStruct
	for _, v := range second.Third {
		third = v
		break
	}
	if third.ThirdName != nil || third.Forth != nil {
		t.Errorf("expect third fields not to be filled")
		t.FailNow()
	}
}
func TestMaxFieldDepthThirdLevel(t *testing.T) {
	var fs FirstStruct
	err := FakeData(&fs, options.WithRandomMapAndSliceMinSize(2), options.WithRandomMapAndSliceMaxSize(3),
		options.WithMaxFieldDepthOption(3))
	if err != nil {
		t.Errorf("expect error: but got %v", err)
		t.FailNow()
	}
	if fs.OneName == nil || len(fs.Second) == 0 {
		t.Errorf("expect first fields field to be filled")
		t.FailNow()
	}
	var second = fs.Second[0]
	if second.SecondName == nil || len(second.Third) == 0 {
		t.Errorf("expect second fields to be filled")
		t.FailNow()
	}
	var third ThirdStruct
	for _, v := range second.Third {
		third = v
		break
	}
	if third.ThirdName == nil || third.Forth == nil {
		t.Errorf("expect third fields to be filled")
		t.FailNow()
	}
	var forth = third.Forth
	if forth.ForthName != nil || forth.First != nil {
		t.Errorf("expect forth fields not to be filled")
		t.FailNow()
	}
}

func TestWithOnlyZeroFields(t *testing.T) {
	type SomeStruct struct {
		Name        string
		Description string
		Number      int
	}

	preset := SomeStruct{Description: "derp derp"}
	if err := FakeData(&preset,
		options.WithOnlyZeroFields(),
		options.WithRandomIntegerBoundaries(interfaces.RandomIntegerBoundary{Start: 1, End: 100}),
	); err != nil {
		t.Fatal(err)
	}

	if preset.Description != "derp derp" {
		t.Errorf("pre-set Description should not be overwritten, got %q", preset.Description)
	}
	if preset.Name == "" {
		t.Errorf("zero Name should have been populated")
	}
	if preset.Number == 0 {
		t.Errorf("zero Number should have been populated")
	}
}

func TestWithOnlyZeroFieldsAllPreset(t *testing.T) {
	type SomeStruct struct {
		Name   string
		Number int
	}

	preset := SomeStruct{Name: "Alice", Number: 42}
	if err := FakeData(&preset, options.WithOnlyZeroFields()); err != nil {
		t.Fatal(err)
	}

	if preset.Name != "Alice" {
		t.Errorf("pre-set Name should not be overwritten, got %q", preset.Name)
	}
	if preset.Number != 42 {
		t.Errorf("pre-set Number should not be overwritten, got %d", preset.Number)
	}
}

func TestWithOnlyZeroFieldsNestedStruct(t *testing.T) {
	type Inner struct {
		Value string
	}
	type Outer struct {
		Name  string
		Inner Inner
	}

	preset := Outer{Name: "fixed"}
	if err := FakeData(&preset, options.WithOnlyZeroFields()); err != nil {
		t.Fatal(err)
	}

	if preset.Name != "fixed" {
		t.Errorf("pre-set Name should not be overwritten, got %q", preset.Name)
	}
	if preset.Inner.Value == "" {
		t.Errorf("zero Inner.Value should have been populated")
	}
}

// TestFakeDataNoOptionAfterOptionCall verifies that calling FakeData without
// options, then with a per-call option, then without options again behaves
// correctly. The middle call customizes the email domain via a per-call option;
// the final no-option call must produce a default-domain email and must not
// leak the custom domain set by the previous call. This guards the sync.Once
// fast path for the default (no-option) mapperTag population.
func TestFakeDataNoOptionAfterOptionCall(t *testing.T) {
	type EmailStruct struct {
		Email string `faker:"email"`
	}
	const customDomain = "custom-domain-for-test.example"

	// 1. No options: baseline default-domain email.
	var before EmailStruct
	if err := FakeData(&before); err != nil {
		t.Fatalf("FakeData without options failed: %v", err)
	}
	if strings.HasSuffix(before.Email, customDomain) {
		t.Fatalf("baseline email unexpectedly used custom domain: %q", before.Email)
	}

	// 2. With a per-call option that customizes the email domain.
	var withOpt EmailStruct
	if err := FakeData(&withOpt, options.WithCustomDomain(customDomain)); err != nil {
		t.Fatalf("FakeData with custom domain failed: %v", err)
	}
	if !strings.HasSuffix(withOpt.Email, "@"+customDomain) {
		t.Fatalf("expected email with custom domain %q, got %q", customDomain, withOpt.Email)
	}

	// 3. No options again: must revert to a default-domain email and not leak
	// the custom domain from step 2.
	var after EmailStruct
	if err := FakeData(&after); err != nil {
		t.Fatalf("FakeData without options (second call) failed: %v", err)
	}
	if strings.HasSuffix(after.Email, customDomain) {
		t.Fatalf("no-option call leaked custom domain from previous option call: %q", after.Email)
	}
}
