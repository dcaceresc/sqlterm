package ui

import (
	"context"
	"slices"
	"strings"
	"time"

	"sqlterm/internal/completion"
)

func (u *UI) goToDefinition() {
	source := u.active()
	if source.Session == nil || source.SelectingDatabase {
		u.message(u.tr("Connect first"))
		return
	}
	if !u.editorReady(source) {
		return
	}
	profile, password := source.Session.Profile, source.Password
	matches := completion.DefinitionsAt(source.Editor.Area.GetText(), source.Editor.Cursor(), source.Editor.Mode == "INSERT", source.Session.Adapter.Engine(), profile.Database, source.Catalog)
	switch len(matches) {
	case 0:
		u.message(u.tr("No catalog definition at the cursor"))
		return
	case 1:
	default:
		u.message(u.tr("Multiple definitions match; use a schema-qualified name"))
		return
	}

	o := matches[0]
	catalog := slices.Clone(source.Catalog)
	u.newTab(nil)
	target := u.active()
	target.Profile, target.Password = profile, password
	u.task(target, "Read definition", func(operation context.Context) (func(), error) {
		ctx, cancel := context.WithTimeout(operation, 30*time.Second)
		defer cancel()
		session, err := u.openSession(ctx, profile, password)
		if err != nil {
			return nil, err
		}
		text, err := session.Adapter.Definition(ctx, session.Conn, o)
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			session.Close()
			return nil, err
		}
		text = strings.ReplaceAll(text, "\r\n", "\n")
		return func() {
			if err := operation.Err(); err != nil {
				session.Close()
				target.Status = err.Error()
				return
			}
			if !u.editorReady(target) {
				session.Close()
				return
			}
			if target.Editor.Area.GetText() != "" || target.Path != "" {
				session.Close()
				target.Status = u.tr("Definition not opened because the new tab was edited")
				return
			}
			if err := target.Editor.SetText(text); err != nil {
				session.Close()
				target.Status = err.Error()
				return
			}
			target.Session = session
			target.Profile = session.Profile
			target.Catalog = catalog
			target.Saved, target.Original = text, text
			if o.Kind != "table" {
				target.Object = &o
			}
			target.Status += " · " + o.Label()
			if u.active() == target {
				u.filterObjects()
			}
		}, nil
	})
}
