package osmshortlink

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"
)

// The ref functions are the implementations as of v0.1.0, kept unchanged.
// The tests below require Encode, Create, Decode and interleaveBits to return
// what they return, so that a faster implementation cannot change a result.

var refIntToBase64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_~"

func refCreate(latitude float64, longitude float64, zoom int) (string, error) {
	s, err := refEncode(latitude, longitude, zoom)
	if err != nil {
		return "", err
	}
	return BASE_SHORT_OSM_URL + s + "?m", nil
}

func refEncode(latitude float64, longitude float64, zoom int) (string, error) {
	if zoom < 0 || zoom > 20 {
		return "", fmt.Errorf("invalid zoom %d", zoom)
	}
	if math.IsNaN(latitude) || latitude < -90 || latitude > 90 {
		return "", fmt.Errorf("invalid latitude %v", latitude)
	}
	if math.IsNaN(longitude) || longitude < -180 || longitude > 180 {
		return "", fmt.Errorf("invalid longitude %v", longitude)
	}
	if longitude == 180 {
		longitude = -180
	}
	lat := refToUint32((latitude + 90) / 180 * (1 << 32))
	lon := refToUint32((longitude + 180) / 360 * (1 << 32))

	code := refInterleaveBits(lon, lat)
	var str strings.Builder
	for i := 0; i < int(math.Ceil((float64(zoom+8))/3)); i++ {
		str.WriteString(string(refIntToBase64[int((code >> (58 - 6*i) & 0x3f))]))
	}
	for j := 0; j < (zoom+8)%3; j++ {
		str.WriteString("-")
	}

	return str.String(), nil
}

func refToUint32(scaled float64) uint32 {
	if scaled >= 1<<32 {
		return math.MaxUint32
	}
	return uint32(scaled)
}

func refInterleaveBits(x uint32, y uint32) uint64 {
	var c uint64 = 0
	for b := 31; b >= 0; b-- {
		c = c<<1 | uint64(x)>>b&1
		c = c<<1 | uint64(y)>>b&1
	}
	return c
}

func refDecode(s string) (float64, float64, int, error) {
	if len(s) < 1 {
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q", s)
	}
	const maxDigits = 10
	orig := s
	s = strings.ReplaceAll(s, "@", "~")
	var i int
	var x int64 = 0
	var y int64 = 0
	var z = -8
	for i = 0; i < len(s); i++ {
		var digit = -1
		var c = s[i]
		for j := 0; j < len(refIntToBase64); j++ {
			if c == refIntToBase64[j] {
				digit = j
				break
			}
		}
		if digit < 0 {
			break
		}
		if i == maxDigits {
			return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: more than %d digits", orig, maxDigits)
		}
		x <<= 3
		y <<= 3
		for j := 2; j >= 0; j-- {
			x |= ((map[bool]int64{true: 0, false: (1 << j)})[(digit&(1<<(j+j+1))) == 0])
			y |= ((map[bool]int64{true: 0, false: (1 << j)})[(digit&(1<<(j+j))) == 0])

		}
		z += 3
	}
	if i == 0 {
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: no code at the start", orig)
	}

	var lon = float64(x)*math.Pow(float64(2), float64(2-3*i))*90.0 - float64(180)
	var lat = float64(y)*math.Pow(float64(2), float64(2-3*i))*45.0 - float64(90)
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
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: more than two dashes after the code", orig)
	}
	if rest := s[i+dashes:]; rest != "" && rest[0] != '?' {
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: unexpected %q after the code", orig, rest)
	}
	if z < 0 {
		return 0, 0, 0, fmt.Errorf("invalid osm short link string %q: zoom %d is negative", orig, z)
	}
	return lat, lon, z, nil
}

// errText returns the message of an error, or "" for none.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func Test_EncodeMatchesReference(t *testing.T) {
	check := func(lat, lon float64, zoom int) {
		t.Helper()
		got, gotErr := Encode(lat, lon, zoom)
		want, wantErr := refEncode(lat, lon, zoom)
		if got != want || errText(gotErr) != errText(wantErr) {
			t.Errorf("Encode(%v, %v, %d) = %q, %v; reference %q, %v", lat, lon, zoom, got, gotErr, want, wantErr)
		}
		got, gotErr = Create(lat, lon, zoom)
		want, wantErr = refCreate(lat, lon, zoom)
		if got != want || errText(gotErr) != errText(wantErr) {
			t.Errorf("Create(%v, %v, %d) = %q, %v; reference %q, %v", lat, lon, zoom, got, gotErr, want, wantErr)
		}
	}

	// the bounds, their neighbours on both sides, and values that are no position
	edges := []float64{
		-180, -90, 0, 90, 180,
		math.Copysign(0, -1), math.SmallestNonzeroFloat64, 46.05141, 14.50604, -45, 135,
		math.Nextafter(-180, 0), math.Nextafter(-180, -181),
		math.Nextafter(-90, 0), math.Nextafter(-90, -91),
		math.Nextafter(90, 0), math.Nextafter(90, 91),
		math.Nextafter(180, 0), math.Nextafter(180, 181),
		math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64,
	}
	rng := rand.New(rand.NewSource(1))
	// one zoom too low and one too high are included
	for zoom := -1; zoom <= 21; zoom++ {
		for _, lat := range edges {
			for _, lon := range edges {
				check(lat, lon, zoom)
			}
		}
		for i := 0; i < 2000; i++ {
			check(rng.Float64()*180-90, rng.Float64()*360-180, zoom)
		}
	}
}

// checkDecodeMatchesReference fails the test if Decode and refDecode differ
// for s.
func checkDecodeMatchesReference(t *testing.T, s string) {
	t.Helper()
	gotLat, gotLon, gotZoom, gotErr := Decode(s)
	wantLat, wantLon, wantZoom, wantErr := refDecode(s)
	// the coordinates have to be the same to the last bit
	if math.Float64bits(gotLat) != math.Float64bits(wantLat) ||
		math.Float64bits(gotLon) != math.Float64bits(wantLon) ||
		gotZoom != wantZoom || (gotErr == nil) != (wantErr == nil) {
		t.Errorf("Decode(%q) = %v, %v, %d, %v; reference %v, %v, %d, %v",
			s, gotLat, gotLon, gotZoom, gotErr, wantLat, wantLon, wantZoom, wantErr)
		return
	}
	// The reference replaces "@" before it reports what follows a code, so
	// the two messages may differ in that character and in nothing else.
	normalize := func(err error) string { return strings.ReplaceAll(errText(err), "@", "~") }
	if normalize(gotErr) != normalize(wantErr) {
		t.Errorf("Decode(%q) error %q; reference %q", s, gotErr, wantErr)
	}
}

// decodeSuffixes are what may, and what may not, follow the digits of a code.
var decodeSuffixes = []string{
	"", "-", "--", "---", "=", "==", "-=", "=-", "===",
	"?m", "-?m", "--?m", "=?m", "?", "?mlat=1&mlon=2", "?@", "-?@",
	"/", "-/", " ", "!", "%7E", "/@", "-/@x", "\x00", "\xff",
}

func Test_DecodeMatchesReference(t *testing.T) {
	// "@" is what older links have in place of "~"
	const digits = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_~@"
	rng := rand.New(rand.NewSource(2))

	// codes of every length, also longer than the 10 digits that fit
	for n := 0; n <= 12; n++ {
		for i := 0; i < 300; i++ {
			code := make([]byte, n)
			for j := range code {
				code[j] = digits[rng.Intn(len(digits))]
			}
			for _, suffix := range decodeSuffixes {
				checkDecodeMatchesReference(t, string(code)+suffix)
			}
		}
	}

	// strings of any bytes, with those that mean something more likely
	const special = "-=?@~_/ "
	for i := 0; i < 20000; i++ {
		s := make([]byte, rng.Intn(15))
		for j := range s {
			switch rng.Intn(4) {
			case 0:
				s[j] = byte(rng.Intn(256))
			case 1:
				s[j] = special[rng.Intn(len(special))]
			default:
				s[j] = digits[rng.Intn(len(digits))]
			}
		}
		checkDecodeMatchesReference(t, string(s))
	}

	// what Encode returns, for every zoom
	for zoom := 0; zoom <= 20; zoom++ {
		for i := 0; i < 500; i++ {
			code, err := Encode(rng.Float64()*180-90, rng.Float64()*360-180, zoom)
			if err != nil {
				t.Fatal(err)
			}
			checkDecodeMatchesReference(t, code)
			checkDecodeMatchesReference(t, code+"?m")
		}
	}
}

func Fuzz_DecodeMatchesReference(f *testing.F) {
	for _, s := range []string{"", "0Ik3VNr8a-", "0Ik3VNr8ai-?m", "~~~~~~~~--", "@@@@@@@@==", "AAAAAAAAAAA", "A---", "A/@", "-"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkDecodeMatchesReference(t, s)
	})
}

func Test_interleaveBitsMatchesReference(t *testing.T) {
	check := func(x, y uint32) {
		t.Helper()
		if got, want := interleaveBits(x, y), refInterleaveBits(x, y); got != want {
			t.Errorf("interleaveBits(%#x, %#x) = %#x; reference %#x", x, y, got, want)
		}
	}
	edges := []uint32{0, 1, 2, 0x55555555, 0xaaaaaaaa, 0x7fffffff, 0x80000000, 0xfffffffe, math.MaxUint32}
	for _, x := range edges {
		for _, y := range edges {
			check(x, y)
		}
	}
	rng := rand.New(rand.NewSource(3))
	for i := 0; i < 100000; i++ {
		check(rng.Uint32(), rng.Uint32())
	}
}
