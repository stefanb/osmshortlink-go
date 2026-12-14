package osmshortlink

import "testing"

// benchCases cover the code lengths: 4 digits with 2 dashes, 8 digits, and
// 10 digits with a dash.
var benchCases = []struct {
	name string
	zoom int
}{
	{"zoom3", 3},
	{"zoom16", 16},
	{"zoom20", 20},
}

// The position is in variables, and the results go to variables, so that the
// compiler can neither compute a call in advance nor drop it.
var (
	benchLat = 46.05141
	benchLon = 14.50604

	benchString string
	benchFloat  float64
	benchInt    int
)

func BenchmarkEncode(b *testing.B) {
	for _, c := range benchCases {
		zoom := c.zoom
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchString, _ = Encode(benchLat, benchLon, zoom)
			}
		})
	}
}

func BenchmarkCreate(b *testing.B) {
	for _, c := range benchCases {
		zoom := c.zoom
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchString, _ = Create(benchLat, benchLon, zoom)
			}
		})
	}
}

func BenchmarkDecode(b *testing.B) {
	for _, c := range benchCases {
		code, err := Encode(benchLat, benchLon, c.zoom)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchFloat, _, benchInt, _ = Decode(code)
			}
		})
	}
}
