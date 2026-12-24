//go:build !unix

package cmd

import "errors"

// The queue rests on flock; released binaries are macOS and Linux only.
var errCheckUnsupported = errors.New("bbs check needs macOS or Linux; run the command directly")

func lockCheckKey(string) (func(), error) { return nil, errCheckUnsupported }

func checkAlive(string) bool { return false }

var startCheckWorker = func(string) error { return errCheckUnsupported }

func runCheckWorker(string) error { return errCheckUnsupported }

func stopChecks([]string) (int, error) { return 2, errCheckUnsupported }
