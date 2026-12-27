//go:build darwin && cgo

package window

// These tests reach the Cocoa bridge's callbacks, which exist only in the
// macOS build (manager_darwin.go).

import (
	"sync/atomic"
	"testing"
)

// Tier 1 & 4: Static Bridge Functions and Collapse Handler
func TestWindowBridgeHelpersAndCollapse(t *testing.T) {
	// Mouse detection
	_ = IsMouseInside()

	// WebKit visibility toggles
	SetMobileWebViewVisible(true, 780, 580)
	SetMobileWebViewVisible(false, 32, 224)

	// Mobile ticket loading
	LoadMobileTicketView("https://avono.atlassian.net/browse/AVN-101")
	LoadMobileTicketHTML("<html><body><h1>Ticket Details</h1></body></html>", "https://avono.atlassian.net")
	LoadMobileTicketHTML("<html><body>Empty Base</body></html>", "")

	// Collapse handler registration and execution
	var collapseCalled int32
	RegisterCollapseHandler(func() {
		atomic.AddInt32(&collapseCalled, 1)
	})

	// Invoke registered callback
	collapseMu.Lock()
	cb := collapseCallback
	collapseMu.Unlock()
	if cb != nil {
		cb()
	}

	// Dock change callback registration and execution
	var dockChangedCalled int32
	RegisterDockChangeHandler(func(side DockSide, monitorIndex int, posYRatio float64) {
		atomic.AddInt32(&dockChangedCalled, 1)
	})

	dockChangeMu.Lock()
	dcb := dockChangeCallback
	dockChangeMu.Unlock()
	if dcb != nil {
		dcb(DockSideLeft, 0, 0.5)
	}

	if atomic.LoadInt32(&dockChangedCalled) != 1 {
		t.Errorf("expected dock change callback to be called once, got %d", dockChangedCalled)
	}

	// Native clipboard
	NativeCopyText("test-clipboard-key-123")
	txt, ok := NativePasteText()
	if ok && txt != "test-clipboard-key-123" {
		t.Logf("clipboard content: %s", txt)
	}
}

func TestCollapseCallbackInvoked(t *testing.T) {
	invoked := false
	RegisterCollapseHandler(func() {
		invoked = true
	})
	goCollapseCallback()
	if !invoked {
		t.Fatalf("expected collapseCallback to be invoked")
	}
}
