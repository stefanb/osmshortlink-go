// Creating OpenStreetMap short links, see https://wiki.openstreetmap.org/wiki/Shortlink
package osmshortlink

import (
	"fmt"
	"math"
	"strings"
)

const (
	BASE_SHORT_OSM_URL = "https://osm.org/go/"
)

// intToBase64 is a lookup table that translates 6-bit positive integer
// index values into their "Base64 Alphabet" equivalents as specified
// in Table 1 of RFC 2045.
var intToBase64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_~"

// Create a short link to OSM map with marker at the given position and zoom.
//
// It accepts the same values as Encode and returns an error for any other.
func Create(latitude float64, longitude float64, zoom int) (string, error) {
	s, err := Encode(latitude, longitude, zoom)
	if err != nil {
		return "", err
	}
	return BASE_SHORT_OSM_URL + s + "?m", nil
}

// Encode a location and zoom, return a short string representing it.
//
// Latitude has to be from -90 to 90, longitude from -180 to 180 and zoom
// from 0 to 20, all inclusive. An error is returned for any other value,
// including NaN.
//
// The result identifies a cell of the map, smaller at higher zoom, and not
// the exact position. Latitude 90 is encoded as the northernmost cell, and
// longitude 180 as -180, which is the same meridian.
func Encode(latitude float64, longitude float64, zoom int) (string, error) {
	if zoom < 0 || zoom > 20 {
		return "", fmt.Errorf("invalid zoom %d", zoom)
	}
	// NaN compares false with everything, so it needs its own check
	if math.IsNaN(latitude) || latitude < -90 || latitude > 90 {
		return "", fmt.Errorf("invalid latitude %v", latitude)
	}
	if math.IsNaN(longitude) || longitude < -180 || longitude > 180 {
		return "", fmt.Errorf("invalid longitude %v", longitude)
	}
	// 180 is the same meridian as -180, where the encoding starts
	if longitude == 180 {
		longitude = -180
	}
	lat := toUint32((latitude + 90) / 180 * (1 << 32))
	lon := toUint32((longitude + 180) / 360 * (1 << 32))

	code := interleaveBits(lon, lat)
	var str strings.Builder
	for i := 0; i < int(math.Ceil((float64(zoom+8))/3)); i++ {
		str.WriteString(string(intToBase64[int((code >> (58 - 6*i) & 0x3f))]))
	}
	for j := 0; j < (zoom+8)%3; j++ {
		str.WriteString("-")
	}

	return str.String(), nil
}

// toUint32 converts a scaled coordinate to an integer. Latitude 90, and the
// largest coordinates below the upper bounds, come out as exactly 2^32 when
// scaled, which does not fit: keep them in the last cell instead of wrapping
// around to the first one.
func toUint32(scaled float64) uint32 {
	if scaled >= 1<<32 {
		return math.MaxUint32
	}
	return uint32(scaled)
}

// interleaveBits combines two 32-bit integers into a 64-bit integer
func interleaveBits(x uint32, y uint32) uint64 {
	var c uint64 = 0
	for b := 31; b >= 0; b-- {
		c = c<<1 | uint64(x)>>b&1
		c = c<<1 | uint64(y)>>b&1
	}
	return c
}

// digitValue maps a character of a code to the 6 bits it stands for, and
// every other byte to -1. Links made before the alphabet changed have "@"
// where the current ones have "~".
var digitValue = func() (table [256]int8) {
	for i := range table {
		table[i] = -1
	}
	for i := 0; i < len(intToBase64); i++ {
		table[intToBase64[i]] = int8(i)
	}
	table['@'] = table['~']
	return table
}()

// compactBits collects every second bit of v, starting with the lowest, in
// the low half of the result. It takes one coordinate back out of what
// interleaveBits returns.
func compactBits(v uint64) uint64 {
	v &= 0x5555555555555555
	v = (v | v>>1) & 0x3333333333333333
	v = (v | v>>2) & 0x0f0f0f0f0f0f0f0f
	v = (v | v>>4) & 0x00ff00ff00ff00ff
	v = (v | v>>8) & 0x0000ffff0000ffff
	v = (v | v>>16) & 0x00000000ffffffff
	return v
}

// Decode a short string into a location and zoom.
//
// The string is the code of a short link, as returned by Encode. A query
// string after the code, such as the "?m" that Create appends, is ignored.
// Anything else that is not part of a code is an error.
func Decode(s string) (float64, float64, int, error) {
	if len(s) < 1 {
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q", s)
	}
	// each digit carries 3 bits of each 32-bit coordinate, so an 11th does not fit
	const maxDigits = 10
	var i int
	// the digits read so far, 6 bits each
	var code uint64
	for i = 0; i < len(s); i++ {
		digit := digitValue[s[i]]
		if digit < 0 {
			break
		}
		if i == maxDigits {
			return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: more than %d digits", s, maxDigits)
		}
		code = code<<6 | uint64(digit)
	}
	if i == 0 {
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: no code at the start", s)
	}
	// the bits of the longitude and of the latitude alternate in the code,
	// and those of the longitude come first
	x := compactBits(code >> 1)
	y := compactBits(code)
	z := 3*i - 8

	// i digits hold 3*i bits of each coordinate. Dividing by that power of
	// two is exact, and brings x and y into the range from 0 to 4.
	scale := 4 / float64(uint64(1)<<(3*uint(i)))
	var lon = float64(x)*scale*90.0 - float64(180)
	var lat = float64(y)*scale*45.0 - float64(90)
	// adjust z by the dashes that follow the code; the OSM website accepts
	// "=" in their place too
	dashes := 0
	for i+dashes < len(s) && (s[i+dashes] == '-' || s[i+dashes] == '=') {
		dashes++
	}
	switch dashes {
	case 0:
	case 1:
		z -= 2
	case 2:
		z--
	default:
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: more than two dashes after the code", s)
	}
	// only a query string may follow
	if rest := s[i+dashes:]; rest != "" && rest[0] != '?' {
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: unexpected %q after the code", s, rest)
	}
	if z < 0 {
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: zoom %d is negative", s, z)
	}
	// return new GeoParsedPoint(lat, lon, z);
	return lat, lon, z, nil
}
