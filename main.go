package main

import (
	"fmt"
	"os"
	"strings"

	"macaddr/internal/format"
	"macaddr/internal/oui"
	"macaddr/internal/parse"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: macaddr <command> [args]")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  parse  <ADDR>                  canonical aa:bb:cc:dd:ee:ff")
	fmt.Fprintln(os.Stderr, "  vendor <ADDR>                  OUI vendor lookup")
	fmt.Fprintln(os.Stderr, "  fmt    <ADDR> [style] [upper]  colon|hyphen|plain|cisco")
	fmt.Fprintln(os.Stderr, "  info   <ADDR>                  vendor + multicast/local bits")
}

// reorderArgs moves every flag (tokens starting with '-') to the front.
func reorderArgs(args []string) []string {
	var flags, pos []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	cmd := args[0]
	rest := reorderArgs(args[1:])
	var err error
	switch cmd {
	case "parse":
		err = cmdParse(rest)
	case "vendor":
		err = cmdVendor(rest)
	case "fmt":
		err = cmdFmt(rest)
	case "info":
		err = cmdInfo(rest)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdParse(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: macaddr parse <ADDR>")
	}
	m, err := parse.Parse(rest[0])
	if err != nil {
		return err
	}
	fmt.Println(m.String())
	return nil
}

func cmdVendor(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: macaddr vendor <ADDR>")
	}
	m, err := parse.Parse(rest[0])
	if err != nil {
		return err
	}
	v, ok := oui.Lookup(m)
	if !ok {
		fmt.Println("unknown")
		return nil
	}
	fmt.Printf("%s\t%s\n", v.OUI, v.Name)
	return nil
}

func cmdFmt(rest []string) error {
	if len(rest) < 1 {
		return fmt.Errorf("usage: macaddr fmt <ADDR> [colon|hyphen|plain|cisco] [upper]")
	}
	style := "colon"
	upper := false
	if len(rest) >= 2 {
		style = rest[1]
	}
	if len(rest) >= 3 && strings.EqualFold(rest[2], "upper") {
		upper = true
	}
	m, err := parse.Parse(rest[0])
	if err != nil {
		return err
	}
	fmt.Println(format.Format(m, style, upper))
	return nil
}

func cmdInfo(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: macaddr info <ADDR>")
	}
	m, err := parse.Parse(rest[0])
	if err != nil {
		return err
	}
	v, ok := oui.Lookup(m)
	vendor := "unknown"
	if ok {
		vendor = v.Name
	}
	fmt.Printf("%s\n", m.String())
	fmt.Printf("vendor:        %s\n", vendor)
	fmt.Printf("multicast:     %v\n", oui.IsMulticast(m))
	fmt.Printf("local-admin:   %v\n", oui.IsLocallyAdministered(m))
	return nil
}
