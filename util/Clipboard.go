package util

import (
	"bytes"
	"fmt"
	"os/exec"
)

func CpToClipboard(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = bytes.NewReader([]byte(text))

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting pbcopy: %w", err)
	}

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("running pbcopy: %w", err)
	}

	return nil
	
}
