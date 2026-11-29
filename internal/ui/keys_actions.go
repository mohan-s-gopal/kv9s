package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/rivo/tview"
)

// SetPages sets the page stack used to show edit, delete and TTL dialogs.
func (v *KeysView) SetPages(pages *tview.Pages) {
	v.pages = pages
}

// SetRedrawCallback sets a function that repaints the screen. loadKeys runs on
// a background goroutine, and tview only repaints on its own events.
func (v *KeysView) SetRedrawCallback(fn func()) {
	v.onRedraw = fn
}

func (v *KeysView) requestRedraw() {
	if v.onRedraw != nil {
		v.onRedraw()
	}
}

// notice shows a short message in the details pane.
func (v *KeysView) notice(msg string) {
	v.keyDetail.SetText("[yellow]" + tview.Escape(msg))
}

// writeAllowed reports whether a write action can start, explaining why not otherwise.
func (v *KeysView) writeAllowed() bool {
	if v.redis.ReadOnly() {
		v.notice("Read-only mode is on. Press m to switch to read-write.")
		return false
	}
	if v.selectedKey == "" || v.pages == nil {
		v.notice("Select a key first.")
		return false
	}
	return true
}

// openModal shows a dialog above the main screen and moves focus into it.
func (v *KeysView) openModal(dialog tview.Primitive, focus tview.Primitive) {
	v.pages.AddPage(keysModalPage, dialog, true, true)
	if v.onFocusChange != nil {
		v.onFocusChange(focus)
	}
}

// closeModal removes the dialog and returns focus to the key table.
func (v *KeysView) closeModal() {
	v.pages.RemovePage(keysModalPage)
	v.setFocus(0)
}

// centered wraps a primitive in a fixed-size, centered box.
func centered(p tview.Primitive, width, height int) tview.Primitive {
	return tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, height, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)
}

// reloadSelected re-reads one key's metadata after an edit and redraws the list.
func (v *KeysView) reloadSelected(name string) {
	info, err := v.redis.GetKeyInfo(name)
	if err != nil {
		v.notice(fmt.Sprintf("Saved, but could not reload key: %v", err))
		return
	}
	for i, k := range v.keys {
		if k.Name == name {
			v.keys[i] = info
			break
		}
	}
	v.applyFilter(v.filterText)
}

// confirmDelete asks for confirmation, then deletes the selected key.
func (v *KeysView) confirmDelete() {
	if !v.writeAllowed() {
		return
	}
	key := v.selectedKey

	modal := tview.NewModal().
		SetText(fmt.Sprintf("Delete key '%s'?\n\nThis cannot be undone.", tview.Escape(key))).
		AddButtons([]string{"Cancel", "Delete"}). // Cancel first so Enter is the safe choice
		SetDoneFunc(func(_ int, label string) {
			v.closeModal()
			if label != "Delete" {
				return
			}
			if err := v.redis.DeleteKey(key); err != nil {
				v.notice(fmt.Sprintf("Delete failed: %v", err))
				return
			}
			v.selectedKey = ""
			go v.loadKeys()
		})
	v.openModal(modal, modal)
}

// editSelected opens an editor for the selected string key.
func (v *KeysView) editSelected() {
	if !v.writeAllowed() {
		return
	}
	key := v.selectedKey

	info, err := v.redis.GetKeyInfo(key)
	if err != nil {
		v.notice(fmt.Sprintf("Cannot read key: %v", err))
		return
	}
	if info.Type != "string" {
		v.notice(fmt.Sprintf("Editing supports string keys only (this is a %s). Use the CLI view for other types.", info.Type))
		return
	}
	current, err := v.redis.GetValue(key)
	if err != nil {
		v.notice(fmt.Sprintf("Cannot read value: %v", err))
		return
	}

	form := tview.NewForm()
	form.AddTextArea("Value", current, 0, 8, 0, nil)
	form.AddButton("Save", func() {
		area, _ := form.GetFormItemByLabel("Value").(*tview.TextArea)
		if area == nil {
			return
		}
		err := v.redis.SetValue(key, area.GetText())
		v.closeModal()
		if err != nil {
			v.notice(fmt.Sprintf("Save failed: %v", err))
			return
		}
		v.reloadSelected(key)
	})
	form.AddButton("Cancel", v.closeModal)
	form.SetCancelFunc(v.closeModal)
	form.SetBorder(true).SetTitle(" Edit '" + tview.Escape(key) + "' (TTL is kept) ")

	v.openModal(centered(form, 76, 16), form)
}

// editTTL opens a dialog to set or remove the selected key's expiry.
func (v *KeysView) editTTL() {
	if !v.writeAllowed() {
		return
	}
	key := v.selectedKey

	info, err := v.redis.GetKeyInfo(key)
	if err != nil {
		v.notice(fmt.Sprintf("Cannot read key: %v", err))
		return
	}
	current := "0"
	if info.TTL > 0 {
		current = strconv.FormatInt(int64(info.TTL.Seconds()), 10)
	}

	form := tview.NewForm()
	form.AddInputField("Seconds (0 = never expires)", current, 20, tview.InputFieldInteger, nil)
	form.AddButton("Save", func() {
		field, _ := form.GetFormItemByLabel("Seconds (0 = never expires)").(*tview.InputField)
		if field == nil {
			return
		}
		text := strings.TrimSpace(field.GetText())
		seconds, convErr := strconv.ParseInt(text, 10, 64)
		if text == "" || convErr != nil || seconds < 0 {
			form.SetTitle(" TTL must be a whole number >= 0 ")
			return
		}
		err := v.redis.SetTTL(key, time.Duration(seconds)*time.Second)
		v.closeModal()
		if err != nil {
			v.notice(fmt.Sprintf("TTL change failed: %v", err))
			return
		}
		v.reloadSelected(key)
	})
	form.AddButton("Cancel", v.closeModal)
	form.SetCancelFunc(v.closeModal)
	form.SetBorder(true).SetTitle(" TTL for '" + tview.Escape(key) + "' ")

	v.openModal(centered(form, 60, 9), form)
}
