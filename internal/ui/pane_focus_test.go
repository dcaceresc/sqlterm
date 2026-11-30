package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"sqlterm/internal/config"
)

func sendWorkspaceKey(u *UI, key tcell.Key, r rune, mods tcell.ModMask) {
	if event := u.app.GetInputCapture()(tcell.NewEventKey(key, r, mods)); event != nil {
		u.pages.InputHandler()(event, func(p tview.Primitive) { u.app.SetFocus(p) })
	}
	u.app.ForceDraw()
}

func checkWorkspaceFocus(t *testing.T, u *UI, key tcell.Key, mods tcell.ModMask, want tview.Primitive) {
	t.Helper()
	sendWorkspaceKey(u, key, 0, mods)
	if got := u.app.GetFocus(); got != want {
		t.Fatalf("%s: focus = %T (%p), want %T (%p)", tcell.NewEventKey(key, 0, mods).Name(), got, got, want, want)
	}
}

func TestWorkspaceTabCyclesVisiblePanes(t *testing.T) {
	u, _ := modeTestUI(t)
	e := u.active().Editor
	e.SetText("SELECT 1;")
	u.app.ForceDraw()
	for _, next := range []tview.Primitive{u.table, u.search, u.kind, u.objects, e.Area} {
		checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, next)
	}
	for _, next := range []tview.Primitive{u.objects, u.kind, u.search, u.table, e.Area} {
		checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModShift, next)
	}
	if e.Area.GetText() != "SELECT 1;" || e.Mode != "NORMAL" || len(u.tabs) != 1 {
		t.Fatal("pane navigation altered the SQL, mode, or session tabs")
	}
}

func TestWorkspaceTabSkipsHiddenPanes(t *testing.T) {
	t.Run("hidden catalog", func(t *testing.T) {
		u, _ := modeTestUI(t)
		e := u.active().Editor.Area
		u.saveLayout(config.Layout{HideCatalog: true})
		u.app.ForceDraw()
		checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, u.table)
		checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, e)
		checkWorkspaceFocus(t, u, tcell.KeyBacktab, tcell.ModNone, u.table)
		checkWorkspaceFocus(t, u, tcell.KeyBacktab, tcell.ModNone, e)
	})
	for _, pane := range []string{"editor", "results"} {
		t.Run("maximize "+pane, func(t *testing.T) {
			u, _ := modeTestUI(t)
			var want tview.Primitive = u.active().Editor.Area
			if pane == "results" {
				want = u.table
			}
			u.saveLayout(config.Layout{HideCatalog: true, Maximized: pane})
			u.app.ForceDraw()
			checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, want)
			checkWorkspaceFocus(t, u, tcell.KeyBacktab, tcell.ModNone, want)
		})
	}
	for _, size := range []struct {
		name          string
		width, height int
	}{{"narrow", 80, 35}, {"short", 120, 24}} {
		t.Run(size.name+" terminal", func(t *testing.T) {
			u, screen := modeTestUI(t)
			screen.SetSize(size.width, size.height)
			u.app.ForceDraw()
			e := u.active().Editor.Area
			checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, e)
			checkWorkspaceFocus(t, u, tcell.KeyBacktab, tcell.ModNone, e)
			checkWorkspaceFocus(t, u, tcell.KeyF8, tcell.ModNone, u.table)
			checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, u.table)
			checkWorkspaceFocus(t, u, tcell.KeyBacktab, tcell.ModNone, u.table)
			checkWorkspaceFocus(t, u, tcell.KeyF6, tcell.ModNone, u.search)
			for _, next := range []tview.Primitive{u.kind, u.objects, u.search} {
				checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, next)
			}
			checkWorkspaceFocus(t, u, tcell.KeyBacktab, tcell.ModNone, u.objects)
			checkWorkspaceFocus(t, u, tcell.KeyF7, tcell.ModNone, e)
		})
	}
}

func TestWorkspaceTabPreservesEditorAndModifiedKeys(t *testing.T) {
	u, _ := modeTestUI(t)
	e := u.active().Editor
	u.app.ForceDraw()
	capture := u.app.GetInputCapture()
	for _, key := range []tcell.Key{tcell.KeyTab, tcell.KeyBacktab} {
		for _, mods := range []tcell.ModMask{tcell.ModCtrl, tcell.ModAlt, tcell.ModMeta, tcell.ModShift | tcell.ModCtrl} {
			event := tcell.NewEventKey(key, 0, mods)
			if capture(event) != event || u.app.GetFocus() != e.Area {
				t.Errorf("pane navigation intercepted %s", event.Name())
				u.app.SetFocus(e.Area)
			}
		}
	}
	e.Mode = "INSERT"
	checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, e.Area)
	if e.Area.GetText() != "\t" || e.Mode != "INSERT" {
		t.Fatalf("INSERT Tab: text = %q, mode = %s", e.Area.GetText(), e.Mode)
	}
	event := tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone)
	if capture(event) != event || u.app.GetFocus() != e.Area {
		t.Fatal("pane navigation intercepted INSERT Shift+Tab")
	}
}

func TestWorkspaceTabPreservesPopups(t *testing.T) {
	t.Run("explicit completion", func(t *testing.T) {
		u, _ := modeTestUI(t)
		e := u.active().Editor
		e.SetText("SE")
		e.Area.Select(2, 2)
		u.app.ForceDraw()
		for _, key := range []tcell.Key{tcell.KeyBacktab, tcell.KeyTab} {
			checkWorkspaceFocus(t, u, tcell.KeyCtrlSpace, tcell.ModNone, e.Area)
			if u.suggestions == nil {
				t.Fatal("Ctrl+Space did not open completion")
			}
			checkWorkspaceFocus(t, u, key, tcell.ModNone, e.Area)
			want := "SE"
			if key == tcell.KeyTab {
				want = "SELECT"
			}
			if e.Area.GetText() != want || e.Mode != "NORMAL" || u.suggestions != nil {
				t.Fatalf("completion: text = %q, mode = %s, open = %t", e.Area.GetText(), e.Mode, u.suggestions != nil)
			}
		}
	})
	t.Run("catalog type menu", func(t *testing.T) {
		u, _ := modeTestUI(t)
		u.app.ForceDraw()
		checkWorkspaceFocus(t, u, tcell.KeyF6, tcell.ModNone, u.search)
		checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, u.kind)
		for _, key := range []tcell.Key{tcell.KeyTab, tcell.KeyBacktab} {
			sendWorkspaceKey(u, tcell.KeyEnter, 0, tcell.ModNone)
			if !u.kind.IsOpen() || u.app.GetFocus() == u.kind {
				t.Fatal("type menu did not open")
			}
			checkWorkspaceFocus(t, u, key, tcell.ModNone, u.kind)
			if u.kind.IsOpen() {
				t.Fatal("type menu did not close")
			}
		}
		checkWorkspaceFocus(t, u, tcell.KeyTab, tcell.ModNone, u.objects)
	})
	t.Run("help dialog", func(t *testing.T) {
		u, _ := modeTestUI(t)
		u.app.ForceDraw()
		sendWorkspaceKey(u, tcell.KeyF1, 0, tcell.ModNone)
		sendWorkspaceKey(u, tcell.KeyTab, 0, tcell.ModNone)
		filter, ok := u.app.GetFocus().(*tview.InputField)
		if !ok || filter == u.search || filter.GetLabel() != "Search help: " {
			t.Fatalf("Tab did not reach the help filter: %T", u.app.GetFocus())
		}
		checkWorkspaceFocus(t, u, tcell.KeyEscape, tcell.ModNone, u.active().Editor.Area)
	})
}
