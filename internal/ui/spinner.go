package ui

import (
	"fmt"
	"os"
	"sync"
	"time"

	"golang.org/x/term"
)

const (
	// SpinnerTick is the duration between spinner frame updates
	SpinnerTick = 80 * time.Millisecond
)

var (
	// SpinnerFrames contains the animation frames for the spinner
	SpinnerFrames = []string{"-", "\\", "|", "/"}
)

// Spinner provides a terminal loading animation
type Spinner struct {
	label   string
	frames  []string
	stopCh  chan struct{}
	doneCh  chan struct{}
	mu      sync.Mutex
	running bool
}

// NewSpinner creates a new spinner with the given label
func NewSpinner(label string) *Spinner {
	return &Spinner{
		label:  label,
		frames: SpinnerFrames,
	}
}

// Start begins the spinner animation
func (s *Spinner) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	// Don't start if not a terminal
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return
	}
	s.stopCh = make(chan struct{})
	s.doneCh = make(chan struct{})
	s.running = true
	go s.loop()
}

// Stop stops the spinner animation and clears the line
func (s *Spinner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	close(s.stopCh)
	<-s.doneCh
	s.running = false
}

func (s *Spinner) loop() {
	ticker := time.NewTicker(SpinnerTick)
	defer ticker.Stop()
	frame := 0
	for {
		select {
		case <-s.stopCh:
			fmt.Printf("\r%*s\r", len(s.label)+2, "")
			close(s.doneCh)
			return
		case <-ticker.C:
			fmt.Printf("\r%s %s", s.label, s.frames[frame%len(s.frames)])
			frame++
		}
	}
}
