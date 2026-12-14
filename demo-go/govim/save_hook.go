package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Hooks are configured only by the command line, never by document content.
// They run after atomic save; failure prevents :wq from silently exiting.
func runSaveHook(command, path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", command)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GOVIM_SAVED_PATH=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GOVIM_SAVED_PATH="+path)
	return cmd.Run()
}
