package faker

import (
	"fmt"
	"io"
	"reflect"
	"time"

	"github.com/go-faker/faker/v4/pkg/options"
)

// GetIdentifier returns a new Identifier
func GetIdentifier() Identifier {
	return &UUID{}
}

// Identifier ...
type Identifier interface {
	Digit(v reflect.Value) (any, error)
	Hyphenated(v reflect.Value) (any, error)
}

// UUID struct
type UUID struct{}

// createUUID returns 16 random bytes with the RFC 9562 variant and the given version set
func createUUID(version byte) ([]byte, error) {
	b := make([]byte, 16)
	_, err := io.ReadFull(crypto, b)
	if err != nil {
		return b, err
	}
	// variant bits; see section 4.1.1
	b[8] = b[8]&^0xc0 | 0x80
	// version 4 (random) or 7 (unix time ordered); see section 4.1.3
	b[6] = b[6]&^0xf0 | version<<4
	if version == 7 {
		// 48-bit big-endian unix timestamp in milliseconds; see section 5.7
		ms := uint64(time.Now().UnixMilli())
		for i := range 6 {
			b[i] = byte(ms >> (40 - 8*i))
		}
	}
	return b, nil
}

func (u UUID) hyphenated(version byte) (string, error) {
	b, err := createUUID(version)
	if err != nil {
		return "", err
	}
	uuid := fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
	return uuid, err
}

// Hyphenated returns a 36 byte hyphenated version 4 (random) UUID.
// Use V7 for a time-ordered UUID.
func (u UUID) Hyphenated(v reflect.Value) (any, error) {
	return u.hyphenated(4)
}

// UUIDHyphenated get fake Hyphenated version 4 (random) UUID.
// Use UUIDV7 for a time-ordered UUID.
func UUIDHyphenated(opts ...options.OptionFunc) string {
	return singleFakeData(HyphenatedID, func() any {
		u := UUID{}
		res, _ := u.hyphenated(4)
		return res
	}, opts...).(string)
}

func (u UUID) digit() (string, error) {
	b, err := createUUID(4)
	if err != nil {
		return "", err
	}
	uuid := fmt.Sprintf("%x", b)
	return uuid, err
}

// Digit returns a 32 byte version 4 (random) UUID without hyphens
func (u UUID) Digit(v reflect.Value) (any, error) {
	return u.digit()
}

// UUIDDigit get fake Digit version 4 (random) UUID without hyphens
func UUIDDigit(opts ...options.OptionFunc) string {
	return singleFakeData(ID, func() any {
		u := UUID{}
		res, _ := u.digit()
		return res
	}, opts...).(string)
}

// V7 returns a 36 byte hyphenated version 7 UUID (RFC 9562) for the current time
func (u UUID) V7(v reflect.Value) (any, error) {
	return u.hyphenated(7)
}

// UUIDV7 get fake hyphenated version 7 UUID
func UUIDV7(opts ...options.OptionFunc) string {
	return singleFakeData(UUIDV7Tag, func() any {
		u := UUID{}
		res, _ := u.hyphenated(7)
		return res
	}, opts...).(string)
}
