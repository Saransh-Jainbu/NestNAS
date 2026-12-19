//go:build !linux

package main

// Elsewhere `nestnas service install` starts NestNAS at login.
const autostartSupported = false

func autostartOn() bool       { return false }
func setAutostart(bool) error { return nil }
