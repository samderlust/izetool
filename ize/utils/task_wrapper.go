package utils

import (
	"fmt"
	"time"

	"github.com/briandowns/spinner"
)

// TaskWrapper runs task behind a spinner and reports whether it succeeded.
// The task's error is returned, wrapped with taskName.
func TaskWrapper(taskName string, task func() error) error {
	s := spinner.New(spinner.CharSets[33], 100*time.Millisecond)
	s.Prefix = fmt.Sprintf("▶️  %s: RUNNING ", taskName)
	s.Start()

	if err := task(); err != nil {
		s.FinalMSG = fmt.Sprintf("🚫  %s: FAILED\n", taskName)
		s.Stop()
		return fmt.Errorf("%s: %w", taskName, err)
	}

	s.FinalMSG = fmt.Sprintf("✅  %s: COMPLETED\n", taskName)
	s.Stop()
	return nil
}
