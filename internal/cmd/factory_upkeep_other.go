//go:build !unix

package cmd

// Upkeep needs macOS or Linux; these keep other builds compiling.

import (
	"context"
	"errors"

	"github.com/2found/2build/internal/agent"
)

var errUpkeepUnsupported = errors.New(upkeepUnsupported)

func upkeepLock(string) (func(), error) { return nil, errUpkeepUnsupported }

func upkeepRunning(string) bool { return false }

func upkeepAgentRun(context.Context, agent.Profile, string, []string) error {
	return errUpkeepUnsupported
}

var upkeepDetach = func(string, ...string) error { return errUpkeepUnsupported }
