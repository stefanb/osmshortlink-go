package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/stefanb/osmshortlink-go"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "Usage: osmshortlink [latitude] [longitude] [zoom]")
		os.Exit(1)
	}

	lat, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid latitude %q: %s\n", os.Args[1], err.Error())
		os.Exit(1)
	}

	lon, err := strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid longitude %q: %s\n", os.Args[2], err.Error())
		os.Exit(1)
	}

	zoom, err := strconv.ParseUint(os.Args[3], 10, 5)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid zoom %q: %s\n", os.Args[3], err.Error())
		os.Exit(1)
	}

	shortlink, err := osmshortlink.Create(lat, lon, int(zoom))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error generating short link:", err.Error())
		os.Exit(1)
	}
	fmt.Println(shortlink)
}
