package osmshortlink

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

func Test_CreateOSMShortLinkFull(t *testing.T) {
	type args struct {
		latitude  float64
		longitude float64
		zoom      int
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"null island", args{0, 0, 0}, "https://osm.org/go/wAA--?m"},                   // http://www.salesianer.de/util/osmshortlinks.php
		{"null island", args{0, 0, 1}, "https://osm.org/go/wAA?m"},                     // http://www.salesianer.de/util/osmshortlinks.php
		{"null island", args{0, 0, 19}, "https://osm.org/go/wAAAAAAAA?m"},              // http://www.salesianer.de/util/osmshortlinks.php
		{"OsmAnd 3", args{40.59, -115.213, 9}, "https://osm.org/go/TelHTB--?m"},        // https://github.com/osmandapp/OsmAnd/blob/485ac3690ce832fdd8ff96d303861162cb101570/OsmAnd-java/src/main/java/net/osmand/util/MapUtils.java#L397
		{"Elixir 1", args{51.5110, 0.0550, 9}, "https://osm.org/go/0EEQjE--?m"},        // https://hex.pm/packages/osm_shortlink
		{"Slovenia rough ints", args{46, 14, 9}, "https://osm.org/go/0IO_cI--?m"},      // http://www.salesianer.de/util/osmshortlinks.php
		{"Slovenia rough float", args{46.0, 14.0, 9}, "https://osm.org/go/0IO_cI--?m"}, // http://www.salesianer.de/util/osmshortlinks.php
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Create(tt.args.latitude, tt.args.longitude, tt.args.zoom); got != tt.want {
				t.Errorf("Encode() = %v, want %v", got, tt.want)
				if err != nil {
					t.Errorf("Error: %v", err)
				}
			}
		})
	}
}

func Test_interleaveBits(t *testing.T) {
	type args struct {
		x uint32
		y uint32
	}
	tests := []struct {
		name string
		args args
		want uint64
	}{
		{"zero", args{0, 0}, 0},
		{"one", args{1, 1}, 3},
		{"oneBinary", args{0b1, 0b1}, 0b0000000000000000000000000000000000000000000000000000000000000011},
		{"lastFirst", args{0b00000000000000000000000000000001, 0b10000000000000000000000000000000}, 0b100000000000000000000000000000000000000000000000000000000000010},
		{"firstLast", args{0b10000000000000000000000000000000, 0b00000000000000000000000000000001}, 0b1000000000000000000000000000000000000000000000000000000000000001},
		{"left", args{0b11111111111111111111111111111111, 0}, 0b1010101010101010101010101010101010101010101010101010101010101010},
		{"right", args{0, 0b11111111111111111111111111111111}, 0b0101010101010101010101010101010101010101010101010101010101010101},
		{"both", args{0b11111111111111111111111111111111, 0b11111111111111111111111111111111}, 0b1111111111111111111111111111111111111111111111111111111111111111},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := interleaveBits(tt.args.x, tt.args.y); got != tt.want {
				t.Errorf("interleaveBits() = %v (%b), want %v (%b)", got, got, tt.want, tt.want)
			}
		})
	}
}

// Test_compactBits checks that compactBits takes out again each of the two
// numbers that interleaveBits has combined.
func Test_compactBits(t *testing.T) {
	check := func(x, y uint32) {
		t.Helper()
		c := interleaveBits(x, y)
		if got := compactBits(c >> 1); got != uint64(x) {
			t.Errorf("compactBits(interleaveBits(%#x, %#x) >> 1) = %#x, want %#x", x, y, got, x)
		}
		if got := compactBits(c); got != uint64(y) {
			t.Errorf("compactBits(interleaveBits(%#x, %#x)) = %#x, want %#x", x, y, got, y)
		}
	}
	edges := []uint32{0, 1, 2, 0x55555555, 0xaaaaaaaa, 0x7fffffff, 0x80000000, math.MaxUint32}
	for _, x := range edges {
		for _, y := range edges {
			check(x, y)
		}
	}
	rng := rand.New(rand.NewSource(4))
	for i := 0; i < 10000; i++ {
		check(rng.Uint32(), rng.Uint32())
	}
}

func Fuzz_CreateDecodeShortLink(f *testing.F) {
	f.Add(float64(0), float64(0), 0)
	f.Add(float64(0), float64(0), 1)
	f.Add(float64(-90), float64(0), 15)
	f.Add(float64(90), float64(0), 15)
	f.Add(float64(0), float64(-180), 15)
	f.Add(float64(0), float64(180), 15)
	f.Add(float64(46.05141922831535), float64(14.506048858165741), 19)
	f.Add(float64(46.05141922831535), float64(14.506048858165741), 20)
	f.Add(math.Nextafter(90, 0), float64(0), 15)
	f.Add(float64(0), math.Nextafter(180, 0), 15)
	f.Add(math.NaN(), float64(0), 15)
	f.Add(float64(0), math.NaN(), 15)

	f.Fuzz(func(t *testing.T, origLat, origLon float64, origZoom int) {
		enc, encErr := Encode(origLat, origLon, origZoom)
		if math.IsNaN(origLat) || math.IsNaN(origLon) || origLat > 90 || origLat < -90 || origLon > 180 || origLon < -180 || origZoom > 20 || origZoom < 0 {
			if encErr == nil {
				t.Error("missing an encode error")
			}
			if enc != "" {
				t.Errorf("expected empty result, got %q", enc)
			}
			// return
		} else if encErr != nil {
			// every valid position and zoom has to encode
			t.Errorf("unexpected encode error for valid input: %v", encErr)
		}

		decLat, decLon, decZoom, decErr := Decode(enc)
		if encErr != nil && decErr == nil {
			t.Errorf("missing a decode error after %v", encErr)
		}

		if encErr == nil && decErr != nil {
			t.Errorf("decode error: %v", decErr)
			if decLat != 0 {
				t.Errorf("Lat decode with error should be 0, got after: %f, encoded: %q", decLat, enc)
			}
			if decLon != 0 {
				t.Errorf("Lon decode with error should be 0, got after: %f, encoded: %q", decLon, enc)
			}
			if decZoom != 0 {
				t.Errorf("Zoom decode with error should be 0, got after: %d, encoded: %q", decZoom, enc)
			}
		}

		if encErr == nil && decErr == nil {
			if origZoom != decZoom {
				t.Errorf("Zoom before: %d, after: %d, encoded: %q", origZoom, decZoom, enc)
			}

			// Decode returns the south-west corner of the cell, which has
			// to contain the original position
			const epsilon = 1e-9 // allows for floating point rounding
			cellLon, cellLat := cellSize(origZoom)
			if d := origLat - decLat; d < -epsilon || d >= cellLat+epsilon {
				t.Errorf("Lat before: %v, after: %v, delta %v, zoom %d, cell size %v, encoded: %q", origLat, decLat, d, decZoom, cellLat, enc)
			}
			// longitude 180 is encoded as -180, the same meridian
			wantLon := origLon
			if wantLon == 180 {
				wantLon = -180
			}
			if d := wantLon - decLon; d < -epsilon || d >= cellLon+epsilon {
				t.Errorf("Lon before: %v, after: %v, delta %v, zoom %d, cell size %v, encoded: %q", origLon, decLon, d, decZoom, cellLon, enc)
			}
		}

	})

}

func Test_CreateOSMShortLinkString(t *testing.T) {
	type args struct {
		latitude  float64
		longitude float64
		zoom      int
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"null island", args{0, 0, 0}, "wAA--"},      // http://www.salesianer.de/util/osmshortlinks.php
		{"null island", args{0, 0, 1}, "wAA"},        // http://www.salesianer.de/util/osmshortlinks.php
		{"null island", args{0, 0, 19}, "wAAAAAAAA"}, // http://www.salesianer.de/util/osmshortlinks.php
		// {"OsmAnd 1", args{51.51829, 0.07347, 16}, "0EEQsyfu"},   // https://github.com/osmandapp/OsmAnd/blob/485ac3690ce832fdd8ff96d303861162cb101570/OsmAnd-java/src/main/java/net/osmand/util/MapUtils.java#L395
		{"OsmAnd 2", args{52.30103, 4.862927, 18}, "0E4_JiVhs--"}, // https://github.com/osmandapp/OsmAnd/blob/485ac3690ce832fdd8ff96d303861162cb101570/OsmAnd-java/src/main/java/net/osmand/util/MapUtils.java#L396 (which omits the "--" suffix)
		{"OsmAnd 3", args{40.59, -115.213, 9}, "TelHTB--"},        // https://github.com/osmandapp/OsmAnd/blob/485ac3690ce832fdd8ff96d303861162cb101570/OsmAnd-java/src/main/java/net/osmand/util/MapUtils.java#L397
		{"Elixir 1", args{51.5110, 0.0550, 9}, "0EEQjE--"},        // https://hex.pm/packages/osm_shortlink
		{"Slovenia rough ints", args{46, 14, 9}, "0IO_cI--"},      // http://www.salesianer.de/util/osmshortlinks.php
		{"Slovenia rough float", args{46.0, 14.0, 9}, "0IO_cI--"}, // http://www.salesianer.de/util/osmshortlinks.php
		{"Trg republike", args{46.05, 14.5, 14}, "0Ik1~phl-"},     // http://www.salesianer.de/util/osmshortlinks.php
		// {"Prešernov trg", args{46.05141922831535, 14.506048858165741, 19}, "0Ik3VNupR"}, // http://www.salesianer.de/util/osmshortlinks.php
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Encode(tt.args.latitude, tt.args.longitude, tt.args.zoom); got != tt.want {
				t.Errorf("CreateOSMShortLinkString() = %v, want %v", got, tt.want)
				if err != nil {
					t.Errorf("Error: %v", err)
				}
			}
		})
	}
}

// cellSize returns the extent, in degrees of longitude and latitude, of the
// cell that a short link for the given zoom identifies.
func cellSize(zoom int) (lon float64, lat float64) {
	digits := math.Ceil(float64(zoom+8) / 3)
	lon = 360 / math.Pow(2, 3*digits)
	return lon, lon / 2
}

// Test_EncodePrecision checks that the encoded cell contains the given
// position at every zoom: Decode returns the south-west corner of the cell.
func Test_EncodePrecision(t *testing.T) {
	positions := []struct {
		name      string
		latitude  float64
		longitude float64
	}{
		{"Ljubljana", 46.05141, 14.50604},
		{"London", 51.51829, 0.07347},
		{"Amsterdam", 52.30103, 4.862927},
		{"Nevada", 40.59, -115.213},
		{"Sydney", -33.85678, 151.21529},
		{"Ushuaia", -54.80191, -68.30295},
		// the largest values below the upper bounds must stay in the last cell
		{"just below the north pole", math.Nextafter(90, 0), 10},
		{"just below the antimeridian", 10, math.Nextafter(180, 0)},
		{"north-east corner", math.Nextafter(90, 0), math.Nextafter(180, 0)},
		{"south-west corner", -90, -180},
		// latitude 90 lies on the upper edge of the northernmost cell
		{"north pole", 90, 10},
	}
	const epsilon = 1e-9 // allows for floating point rounding
	for _, p := range positions {
		for zoom := 0; zoom <= 20; zoom++ {
			enc, err := Encode(p.latitude, p.longitude, zoom)
			if err != nil {
				t.Errorf("%s zoom %d: Encode() error: %v", p.name, zoom, err)
				continue
			}
			decLat, decLon, decZoom, err := Decode(enc)
			if err != nil {
				t.Errorf("%s zoom %d: Decode(%q) error: %v", p.name, zoom, enc, err)
				continue
			}
			if decZoom != zoom {
				t.Errorf("%s zoom %d: Decode(%q) zoom = %d", p.name, zoom, enc, decZoom)
			}
			cellLon, cellLat := cellSize(zoom)
			if d := p.latitude - decLat; d < -epsilon || d >= cellLat+epsilon {
				t.Errorf("%s zoom %d: latitude %v is not in the cell of %q, which starts at %v and spans %v", p.name, zoom, p.latitude, enc, decLat, cellLat)
			}
			if d := p.longitude - decLon; d < -epsilon || d >= cellLon+epsilon {
				t.Errorf("%s zoom %d: longitude %v is not in the cell of %q, which starts at %v and spans %v", p.name, zoom, p.longitude, enc, decLon, cellLon)
			}
		}
	}
}

// Test_EncodeUpperBounds checks that latitude 90 and longitude 180, the upper
// bounds of valid coordinates, are accepted: latitude 90 is encoded in the
// northernmost cell and longitude 180 as -180, the same meridian. Anything
// beyond the bounds is still an error.
func Test_EncodeUpperBounds(t *testing.T) {
	for zoom := 0; zoom <= 20; zoom++ {
		got, err := Encode(90, 10, zoom)
		want, _ := Encode(math.Nextafter(90, 0), 10, zoom)
		if err != nil || got != want {
			t.Errorf("zoom %d: Encode(90, 10) = %q, %v, want %q, the northernmost cell", zoom, got, err, want)
		}

		got, err = Encode(46, 180, zoom)
		want, _ = Encode(46, -180, zoom)
		if err != nil || got != want {
			t.Errorf("zoom %d: Encode(46, 180) = %q, %v, want %q, as for longitude -180", zoom, got, err, want)
		}
	}

	// both at once: the last latitude cell and the first longitude cell
	if got, err := Create(90, 180, 15); err != nil || got != "https://osm.org/go/VVVVVVVV--?m" {
		t.Errorf("Create(90, 180, 15) = %q, %v, want %q", got, err, "https://osm.org/go/VVVVVVVV--?m")
	}

	outside := []struct {
		name      string
		latitude  float64
		longitude float64
	}{
		{"latitude above 90", math.Nextafter(90, 91), 10},
		{"latitude below -90", math.Nextafter(-90, -91), 10},
		{"longitude above 180", 46, math.Nextafter(180, 181)},
		{"longitude below -180", 46, math.Nextafter(-180, -181)},
	}
	for _, tt := range outside {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Encode(tt.latitude, tt.longitude, 15); err == nil || got != "" {
				t.Errorf("Encode(%v, %v) = %q, %v, want an error and no result", tt.latitude, tt.longitude, got, err)
			}
		})
	}
}

// Test_EncodeRejectsNonFinite checks that NaN and infinite coordinates return
// an error instead of a link.
func Test_EncodeRejectsNonFinite(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	tests := []struct {
		name      string
		latitude  float64
		longitude float64
	}{
		{"NaN latitude", nan, 14},
		{"NaN longitude", 46, nan},
		{"NaN latitude and longitude", nan, nan},
		{"+Inf latitude", inf, 14},
		{"-Inf latitude", -inf, 14},
		{"+Inf longitude", 46, inf},
		{"-Inf longitude", 46, -inf},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Encode(tt.latitude, tt.longitude, 5); err == nil || got != "" {
				t.Errorf("Encode() = %q, %v, want an error and no result", got, err)
			}
			if got, err := Create(tt.latitude, tt.longitude, 5); err == nil || got != "" {
				t.Errorf("Create() = %q, %v, want an error and no result", got, err)
			}
		})
	}
}

func TestDecodeShortLinkString(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name  string
		args  args
		want  float64
		want1 float64
		want2 int
	}{
		{"null island", args{"wAA--"}, 0, 0, 0},      // http://www.salesianer.de/util/osmshortlinks.php
		{"null island", args{"wAA"}, 0, 0, 1},        // http://www.salesianer.de/util/osmshortlinks.php
		{"null island", args{"wAAAAAAAA"}, 0, 0, 19}, // http://www.salesianer.de/util/osmshortlinks.php
		// {"OsmAnd 1", args{51.51829, 0.07347, 16}, "0EEQsyfu"},   // https://github.com/osmandapp/OsmAnd/blob/485ac3690ce832fdd8ff96d303861162cb101570/OsmAnd-java/src/main/java/net/osmand/util/MapUtils.java#L395
		// {"OsmAnd 2", args{52.30103, 4.862927, 18}, "0E4_JiVhs"}, // https://github.com/osmandapp/OsmAnd/blob/485ac3690ce832fdd8ff96d303861162cb101570/OsmAnd-java/src/main/java/net/osmand/util/MapUtils.java#L396
		// {"OsmAnd 3", args{"TelHTB--"}, 40.59, -115.213, 9},        // https://github.com/osmandapp/OsmAnd/blob/485ac3690ce832fdd8ff96d303861162cb101570/OsmAnd-java/src/main/java/net/osmand/util/MapUtils.java#L397
		// {"Elixir 1", args{"0EEQjE--"}, 51.5110, 0.0550, 9},        // https://hex.pm/packages/osm_shortlink
		// {"Slovenia rough ints", args{"0IO_cI--"}, 46, 14, 9},      // http://www.salesianer.de/util/osmshortlinks.php
		// {"Slovenia rough float", args{"0IO_cI--"}, 46.0, 14.0, 9}, // http://www.salesianer.de/util/osmshortlinks.php
		// {"Trg republike", args{46.05, 14.5, 14}, "http://osm.org/go/0Ik1~phl-"},                              // http://www.salesianer.de/util/osmshortlinks.php
		// {"Prešernov trg", args{46.05141922831535, 14.506048858165741, 19}, "0Ik3VNupR"}, // http://www.salesianer.de/util/osmshortlinks.php

		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, got2, err := Decode(tt.args.s)
			if err != nil {
				t.Errorf("DecodeShortLinkString() got error %v", err)
			}
			if got != tt.want {
				t.Errorf("DecodeShortLinkString() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("DecodeShortLinkString() got1 = %v, want %v", got1, tt.want1)
			}
			if got2 != tt.want2 {
				t.Errorf("DecodeShortLinkString() got2 = %v, want %v", got2, tt.want2)
			}
		})
	}
}

// TestDecodeRejectsMalformedInput checks that a string which is not a short
// link code returns an error and zero values instead of a made-up position.
func TestDecodeRejectsMalformedInput(t *testing.T) {
	tests := []struct {
		name string
		s    string
	}{
		{"empty", ""},
		{"full URL", "https://osm.org/go/0Ik3VNr_A-?m"},
		{"query without a code", "?m"},
		{"no code", "!!!"},
		{"only dashes", "--"},
		{"leading space", " 0Ik3VNr_A-"},
		{"trailing space", "0Ik3VNr_A- "},
		{"percent-encoded digit", "0Ik3VNr_A%7E"},
		{"text after the dashes", "0Ik3VNr_A-x"},
		{"three dashes", "wAA---"},
		{"negative zoom, two digits", "wA"},
		{"negative zoom, three digits and a dash", "wAA-"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lat, lon, zoom, err := Decode(tt.s)
			if err == nil {
				t.Errorf("Decode(%q) = %v, %v, %v, want an error", tt.s, lat, lon, zoom)
			}
			if lat != 0 || lon != 0 || zoom != 0 {
				t.Errorf("Decode(%q) returned %v, %v, %v next to the error, want zero values", tt.s, lat, lon, zoom)
			}
		})
	}
}

// TestDecodeIgnoresQuery checks that a query string after the code, such as
// the "?m" that Create appends, does not change the result.
func TestDecodeIgnoresQuery(t *testing.T) {
	for _, code := range []string{"wAA", "wAA--", "0Ik3VNr_A-", "TelHTB--"} {
		for _, query := range []string{"?m", "?m=&layers=N", "?"} {
			wantLat, wantLon, wantZoom, err := Decode(code)
			if err != nil {
				t.Fatalf("Decode(%q) error: %v", code, err)
			}
			lat, lon, zoom, err := Decode(code + query)
			if err != nil {
				t.Errorf("Decode(%q) error: %v", code+query, err)
			}
			if lat != wantLat || lon != wantLon || zoom != wantZoom {
				t.Errorf("Decode(%q) = %v, %v, %v, want %v, %v, %v", code+query, lat, lon, zoom, wantLat, wantLon, wantZoom)
			}
		}
	}
}

// TestDecodeRejectsOverlongCode checks that a code with more digits than the
// format can hold returns an error instead of overflowing.
func TestDecodeRejectsOverlongCode(t *testing.T) {
	tests := []struct {
		name string
		s    string
	}{
		{"11 digits", "wAAAAAAAAAA"},
		{"11 digits and a dash", "wAAAAAAAAAA-"},
		{"22 digits", strings.Repeat("~", 22)},
		{"400 digits", strings.Repeat("A", 400)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lat, lon, zoom, err := Decode(tt.s)
			if err == nil {
				t.Errorf("Decode(%q) = %v, %v, %v, want an error", tt.s, lat, lon, zoom)
			}
			if lat != 0 || lon != 0 || zoom != 0 {
				t.Errorf("Decode(%q) returned %v, %v, %v next to the error, want zero values", tt.s, lat, lon, zoom)
			}
		})
	}

	// 10 digits is the longest code: 30 of the 32 bits of each coordinate
	lat, lon, zoom, err := Decode("wAAAAAAAAA")
	if err != nil || lat != 0 || lon != 0 || zoom != 22 {
		t.Errorf("Decode() of 10 digits = %v, %v, %v, %v, want 0, 0, 22 and no error", lat, lon, zoom, err)
	}
}

// TestDecodeEqualsSuffix checks that "=" after the code adjusts the zoom the
// same way as "-": the OSM website accepts both.
func TestDecodeEqualsSuffix(t *testing.T) {
	tests := []struct {
		s    string
		same string
	}{
		{"0Ik3VNr_A=", "0Ik3VNr_A-"},
		{"wAA==", "wAA--"},
		{"wAA-=", "wAA--"},
		{"wAA=-", "wAA--"},
		{"TelHTB==?m", "TelHTB--"},
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			wantLat, wantLon, wantZoom, err := Decode(tt.same)
			if err != nil {
				t.Fatalf("Decode(%q) error: %v", tt.same, err)
			}
			lat, lon, zoom, err := Decode(tt.s)
			if err != nil {
				t.Errorf("Decode(%q) error: %v", tt.s, err)
			}
			if lat != wantLat || lon != wantLon || zoom != wantZoom {
				t.Errorf("Decode(%q) = %v, %v, %v, want %v, %v, %v as for %q", tt.s, lat, lon, zoom, wantLat, wantLon, wantZoom, tt.same)
			}
		})
	}
}

// TestDecodeAtSign checks that "@" in a code means the same as "~": links
// made before the alphabet changed have it.
func TestDecodeAtSign(t *testing.T) {
	tests := []struct {
		s    string
		same string
	}{
		{"0Ik3VNr@A-", "0Ik3VNr~A-"},
		{"@@@@@@@@", "~~~~~~~~"},
		{"w@A--", "w~A--"},
		{"@AA", "~AA"},
		{"Te@HTB@=?m", "Te~HTB~-"},
		// in a query string it means nothing
		{"wAA--?@", "wAA--"},
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			wantLat, wantLon, wantZoom, err := Decode(tt.same)
			if err != nil {
				t.Fatalf("Decode(%q) error: %v", tt.same, err)
			}
			lat, lon, zoom, err := Decode(tt.s)
			if err != nil {
				t.Errorf("Decode(%q) error: %v", tt.s, err)
			}
			if lat != wantLat || lon != wantLon || zoom != wantZoom {
				t.Errorf("Decode(%q) = %v, %v, %v, want %v, %v, %v as for %q", tt.s, lat, lon, zoom, wantLat, wantLon, wantZoom, tt.same)
			}
		})
	}
}
