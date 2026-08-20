package runner

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

type SudoSession struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup
	active bool
	stderr io.Writer
}

func Authenticate(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer) (*SudoSession, error) {
	if os.Geteuid() == 0 {
		return &SudoSession{}, nil
	}
	if _, err := exec.LookPath("sudo"); err != nil {
		return nil, fmt.Errorf("sudo is required for this plan")
	}
	command := exec.CommandContext(ctx, "sudo", "-v")
	command.Stdin = stdin
	command.Stdout = stdout
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("sudo authentication failed: %w", err)
	}

	keepContext, cancel := context.WithCancel(context.Background())
	session := &SudoSession{cancel: cancel, active: true, stderr: stderr}
	session.wg.Add(1)
	go func() {
		defer session.wg.Done()
		ticker := time.NewTicker(45 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-keepContext.Done():
				return
			case <-ticker.C:
				refresh := exec.Command("sudo", "-n", "-v")
				if err := refresh.Run(); err != nil {
					fmt.Fprintf(session.stderr, "warning: sudo credential refresh failed: %v\n", err)
				}
			}
		}
	}()
	return session, nil
}

func (s *SudoSession) Close() {
	if !s.active {
		return
	}
	s.cancel()
	s.wg.Wait()
	_ = exec.Command("sudo", "-k").Run()
	s.active = false
}
