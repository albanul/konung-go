//go:build !windows

package main

import "log"

// fatal reports err and ends the program.
func fatal(err error) { log.Fatal(err) }
