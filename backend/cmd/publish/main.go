package main

import (
	"airlock/internal/release"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "publish":
		err = runPublish(os.Args[2:])
	case "promote":
		err = runPromote(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  airlockctl publish -bin FILE -version X.Y.Z -hardware NAME [-root DIR]")
	fmt.Fprintln(os.Stderr, "  airlockctl promote -version X.Y.Z [-root DIR]")
}

func runPublish(args []string) error {
	flags := flag.NewFlagSet("publish", flag.ExitOnError)
	root := flags.String("root", "releases", "folder containing the releases")
	bin := flags.String("bin", "", "path to the firmware image")
	version := flags.String("version", "", "version to publish, e.g. 0.1.1")
	hardware := flags.String("hardware", "", "hardware the image is built for")
	flags.Parse(args)

	if *bin == "" || *version == "" || *hardware == "" {
		flags.Usage()
		return errors.New("publish needs -bin, -version and -hardware")
	}

	m, err := release.Publish(*root, *bin, *version, *hardware)
	if err != nil {
		return err
	}

	fmt.Printf("published %s (%d bytes, sha256 %s)\n", m.Version, m.Size, m.SHA256)
	fmt.Printf("not live yet, run: airlockctl promote -version %s\n", m.Version)
	return nil
}

func runPromote(args []string) error {
	flags := flag.NewFlagSet("promote", flag.ExitOnError)
	root := flags.String("root", "releases", "folder containing the releases")
	version := flags.String("version", "", "version to make live, e.g. 0.1.1")
	flags.Parse(args)

	if *version == "" {
		flags.Usage()
		return errors.New("promote needs -version")
	}

	previous := "(none)"
	if current, err := release.LoadCurrent(*root); err == nil {
		previous = current.Version
	} else if !errors.Is(err, fs.ErrNotExist) {
		previous = "(unreadable)"
		fmt.Fprintln(os.Stderr, "warning:", err)
	}

	if err := release.Promote(*root, *version); err != nil {
		return err
	}

	fmt.Printf("live release: %s -> %s\n", previous, *version)
	return nil
}
