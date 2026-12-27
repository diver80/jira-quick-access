package window

import (
	"sync"
	"testing"
)

// Tier 1 & 4: WindowManager Interface & Lifecycle
func TestWindowManagerInterfaceAndLifecycle(t *testing.T) {
	if DefaultManager == nil {
		t.Fatalf("DefaultManager should be initialized")
	}

	// 1. InitEdgeRail
	if err := DefaultManager.InitEdgeRail(32, 224); err != nil {
		t.Errorf("InitEdgeRail returned error: %v", err)
	}

	// 2. SetState transitions across all 3 lifecycle states
	states := []struct {
		state  WindowState
		width  int
		height int
	}{
		{StateRest, 32, 224},
		{StateFan, 120, 450},
		{StateExpanded, 780, 580},
		{StateFan, 120, 300},
		{StateRest, 32, 224},
	}

	for _, s := range states {
		DefaultManager.SetState(s.state, s.width, s.height)
	}

	// 3. DockToRightEdge & Dock
	DefaultManager.DockToRightEdge(32, 224)
	DefaultManager.DockToRightEdge(120, 500)
	DefaultManager.DockToRightEdge(780, 580)
	DefaultManager.Dock(32, 224)

	// 4. DockSide Left / Right
	DefaultManager.SetDockSide(DockSideLeft)
	if side := DefaultManager.GetDockSide(); side != DockSideLeft {
		t.Errorf("expected DockSideLeft, got %v", side)
	}
	if DefaultManager.GetDockSide().String() != "Left" {
		t.Errorf("expected string Left, got %v", DefaultManager.GetDockSide().String())
	}
	DefaultManager.SetDockSide(DockSideRight)
	if side := DefaultManager.GetDockSide(); side != DockSideRight {
		t.Errorf("expected DockSideRight, got %v", side)
	}
	if DefaultManager.GetDockSide().String() != "Right" {
		t.Errorf("expected string Right, got %v", DefaultManager.GetDockSide().String())
	}

	// 5. Monitor enumeration & selection
	monitors := DefaultManager.GetMonitors()
	if len(monitors) == 0 {
		t.Errorf("expected at least 1 monitor, got %d", len(monitors))
	}
	DefaultManager.SetMonitor(0)
	if idx := DefaultManager.GetSelectedMonitor(); idx != 0 {
		t.Errorf("expected monitor 0, got %d", idx)
	}

	// 6. Position ratio
	DefaultManager.SetPositionRatio(0.25)
	if ratio := DefaultManager.GetPositionRatio(); ratio != 0.25 {
		t.Errorf("expected position ratio 0.25, got %f", ratio)
	}
	DefaultManager.SetPositionRatio(0.5)

	// 7. Window drag trigger
	DefaultManager.StartWindowDrag()

	// 8. OpenTicketURL
	_ = DefaultManager.OpenTicketURL("https://jira.example.com/browse/PROJ-102")

	// 9. AlwaysOnTop and AutoHide
	DefaultManager.SetAlwaysOnTop(true)
	if !DefaultManager.GetAlwaysOnTop() {
		t.Errorf("expected GetAlwaysOnTop true")
	}
	DefaultManager.SetAutoHide(true)
	if got := DefaultManager.GetAutoHide(); got != nativeEdgeWindow {
		t.Errorf("GetAutoHide() = %v after SetAutoHide(true), want %v (auto-hide is macOS only)", got, nativeEdgeWindow)
	}
	DefaultManager.SetTucked(true, 32, 224)
	DefaultManager.SetTucked(false, 32, 224)
	DefaultManager.SetAutoHide(false)
	SetAlwaysOnTop(true)
	SetAutoHide(false)
	SetTucked(false, 32, 224)
}

func TestWindowManagerConcurrencyRace(t *testing.T) {
	const numGoroutines = 25
	const iterations = 40
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for g := 0; g < numGoroutines; g++ {
		gid := g
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				switch gid % 6 {
				case 0:
					st := WindowState(i % 3)
					DefaultManager.SetState(st, 100+(i*10), 200+(i*10))
				case 1:
					DefaultManager.DockToRightEdge(32, 224)
				case 2:
					_ = IsMouseInside()
				case 3:
					SetMobileWebViewVisible(i%2 == 0, 780, 580)
				case 4:
					LoadMobileTicketView("https://jira.test/browse/TICK-1")
				case 5:
					RegisterCollapseHandler(func() {})
				}
			}
		}()
	}

	wg.Wait()
}

type mockManager struct {
	WindowManager
	tooltip string
}

func (m *mockManager) SetToolTip(tooltip string) {
	m.tooltip = tooltip
}

func TestManagerSetToolTip(t *testing.T) {
	mgr := &mockManager{}
	var wm WindowManager = mgr
	wm.SetToolTip("PROJ-102: Implement OAuth Flow")
	if mgr.tooltip != "PROJ-102: Implement OAuth Flow" {
		t.Errorf("expected tooltip to be set, got %q", mgr.tooltip)
	}
	mgr.SetToolTip("")
	if mgr.tooltip != "" {
		t.Errorf("expected tooltip to be cleared, got %q", mgr.tooltip)
	}

	// Also verify package-level helper does not panic when DefaultManager is nil or set
	orig := DefaultManager
	defer func() { DefaultManager = orig }()
	if orig != nil {
		orig.SetToolTip("test platform tooltip")
		orig.SetToolTip("")
	}
	DefaultManager = nil
	SetToolTip("SHOULD_NOT_PANIC")
	DefaultManager = mgr
	SetToolTip("TEST-1")
	if mgr.tooltip != "TEST-1" {
		t.Errorf("expected package-level SetToolTip to update manager, got %q", mgr.tooltip)
	}
}

func TestOpenURLRejectsNonHTTPSchemes(t *testing.T) {
	for _, u := range []string{"file:///Applications/Calculator.app", "javascript:alert(1)", "smb://host/share", "", "https://"} {
		if err := OpenURL(u); err == nil {
			t.Errorf("OpenURL(%q) should be rejected", u)
		}
	}
}
