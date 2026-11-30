package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func containsFlexItem(flex *tview.Flex, item tview.Primitive) bool {
	for i := 0; i < flex.GetItemCount(); i++ {
		if flex.GetItem(i) == item {
			return true
		}
	}
	return false
}

func (u *UI) cycleWorkspaceFocus(k *tcell.EventKey) bool {
	step := 1
	switch {
	case k.Key() == tcell.KeyTab && k.Modifiers() == tcell.ModNone:
	case k.Key() == tcell.KeyBacktab && k.Modifiers()&^tcell.ModShift == 0:
		step = -1
	default:
		return false
	}

	e := u.active().Editor
	focus := u.app.GetFocus()
	if focus == e.Area && e.Mode == "INSERT" {
		return false
	}

	// Usa la distribución dibujada: en pantallas pequeñas el panel visible
	// depende del foco, y un panel oculto puede abrirse con F6, F7 o F8.
	inCenter := containsFlexItem(u.body, u.center)
	panes := make([]tview.Primitive, 0, 5)
	if containsFlexItem(u.body, u.editorHost) || (inCenter && containsFlexItem(u.center, u.editorHost)) {
		panes = append(panes, e.Area)
	}
	if containsFlexItem(u.body, u.resultsHost) || (inCenter && containsFlexItem(u.center, u.resultsHost)) {
		panes = append(panes, u.table)
	}
	if containsFlexItem(u.body, u.sidebar) {
		panes = append(panes, u.search, u.kind, u.objects)
	}

	for i, pane := range panes {
		if focus == pane {
			next := panes[(i+step+len(panes))%len(panes)]
			if next != focus {
				u.app.SetFocus(next)
			}
			return true
		}
	}
	return false
}
