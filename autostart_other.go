//go:build !windows

package main

func autostartState() string     { return "missing" }
func autostartSet(on bool) error { return nil }