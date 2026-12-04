package ui

import (
	"errors"
	"fmt"

	"github.com/gdamore/tcell/v2"
	"sqlterm/internal/clipboardtext"
	"sqlterm/internal/config"
	"sqlterm/internal/nvim"
)

// NewWithNeovim conserva la interfaz SQLTerm y usa un hijo aislado por pestaña SQL.
func NewWithNeovim(path string, cfg config.Config) (*UI, error) {
	u := New(path, cfg)
	u.nativeEditors = true
	for _, tab := range u.tabs {
		if err := u.activateNeovim(tab); err != nil {
			u.cancel()
			for _, open := range u.tabs {
				u.dispose(open)
			}
			u.nativeWG.Wait()
			return nil, err
		}
	}
	return u, nil
}

func (u *UI) activateNeovim(t *Tab) error {
	t.Editor.OnError = func(err error) {
		t.Status = fmt.Sprintf("Neovim: %v", err)
		u.refreshBars()
	}
	t.Editor.OnRedraw = func() {
		select {
		case <-u.ctx.Done():
			return
		default:
		}
		if !u.nativeEventPending.CompareAndSwap(false, true) {
			return
		}
		u.app.QueueEvent(tcell.NewEventInterrupt(nil))
	}
	// El puente de copia captura el escritor aquí, en el hilo de la interfaz,
	// para que el aviso de Neovim nunca lea campos de la interfaz en carrera.
	writer := u.writeClipboard
	t.Editor.OnYank = func(text string, regtype string) {
		select {
		case <-u.ctx.Done():
			return
		default:
		}
		// El aviso llega desde el hilo RPC de Neovim: todo lo que toca estado de
		// la interfaz se reencola con u.post, y el Add del WaitGroup solo ocurre
		// en ese hilo y protegido por closing, nunca concurrente con Wait.
		u.post(func() {
			if u.closing {
				return
			}
			u.wg.Add(1)
			go func() {
				defer u.wg.Done()
				_, err := clipboardtext.Write(writer, text)
				u.post(func() {
					if u.closing || err == nil {
						return
					}
					for _, current := range u.tabs {
						if current == t {
							current.Status = fmt.Sprintf(u.tr("Could not copy SQL: %s"), err.Error())
							u.refreshBars()
							return
						}
					}
				})
			}()
		})
	}
	// gd en modo Normal abre la definición sin depender de que el terminal
	// distinga Ctrl+.; el aviso llega del hilo RPC y se reencola en la interfaz.
	t.Editor.OnGoDefinition = func() {
		u.post(func() {
			if u.closing {
				return
			}
			u.goToDefinition()
		})
	}
	if err := t.Editor.EnableNeovim(nvim.Options{Width: 80, Height: 20}); err != nil {
		return err
	}
	// Cada pestaña es un hijo aislado sin registros compartidos: siembra el
	// registro sin nombre desde el portapapeles sin bloquear la activación.
	reader := u.readClipboard
	select {
	case <-u.ctx.Done():
		return nil
	default:
	}
	u.wg.Add(1)
	go func() {
		defer u.wg.Done()
		text, err := reader()
		if err != nil || text == "" {
			return
		}
		_ = t.Editor.SeedClipboard(text)
	}()
	return t.Editor.SetNeovimTheme(u.palette.neovimTheme())
}

func (p Palette) neovimTheme() nvim.Theme {
	return nvim.Theme{
		Foreground: p.Foreground.Hex(), Background: p.Background.Hex(), Surface: p.Surface.Hex(),
		Muted: p.Muted.Hex(), Accent: p.Accent.Hex(), Selection: p.Selection.Hex(), SelectedText: p.SelectedText.Hex(),
		Keyword: p.Syntax.Keyword.Hex(), String: p.Syntax.String.Hex(), Number: p.Syntax.Number.Hex(),
	}
}

func (u *UI) editorReady(t *Tab) bool {
	if err := t.Editor.Refresh(); err != nil {
		t.Status = fmt.Sprintf("Neovim: %v", err)
		u.refreshBars()
		return false
	}
	if err := t.Editor.SelectionError(); err != nil {
		u.message(u.selectionWarning(err))
		return false
	}
	return true
}

// selectionWarning explica por qué una selección no se puede usar, sin tratarla
// como un fallo de Neovim.
func (u *UI) selectionWarning(err error) string {
	if errors.Is(err, nvim.ErrBlockSelection) {
		return u.tr("Blockwise selection is not supported for execution; use v or V")
	}
	return u.tr("Selection is not a contiguous text range; use v or V")
}
