// Package command runs CLI tools without mixing diagnostics into response data.
package command

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

// Output returns standard output and sends diagnostics directly to standard error.
func Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return data, nil
}
