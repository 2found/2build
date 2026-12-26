//go:build !unix

package cmd

// Only a Homebrew install updates itself, and there is none here.
func startAutoUpdate() bool { return false }

func runAutoUpdate() error { return nil }
