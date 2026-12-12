package osmshortlink_test

import (
	"fmt"

	"github.com/stefanb/osmshortlink-go"
)

func ExampleCreate() {
	shortLink, err := osmshortlink.Create(46.05141, 14.50604, 17)
	if err != nil {
		panic(err)
	}
	fmt.Println(shortLink)
	// Output: https://osm.org/go/0Ik3VNr8a-?m
}

func ExampleEncode() {
	shortLink, err := osmshortlink.Encode(46.05141, 14.50604, 17)
	if err != nil {
		panic(err)
	}
	fmt.Println(shortLink)
	// Output: 0Ik3VNr8a-
}

func ExampleDecode() {
	latitude, longitude, zoom, err := osmshortlink.Decode("0Ik3VNr8a-")
	if err != nil {
		panic(err)
	}
	fmt.Println(latitude, longitude, zoom)
	// Output: 46.0514098405838 14.506038129329681 17
}
