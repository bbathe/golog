package ui

import (
	"log"
	"os/exec"
	"strings"
	"unsafe"

	"github.com/tailscale/walk"
	"github.com/tailscale/win"
)

// runOnUI queues fn on the main window thread.
// Events that arrive before the window exists are dropped; the caller refreshes once the window is up.
func runOnUI(fn func()) {
	mw := mainWin
	if mw == nil || mw.Handle() == 0 {
		return
	}
	walk.App().Synchronize(fn)
}

// drawCellStyles paints the tableview cells how we want
func drawCellStyles(tv *walk.TableView, style *walk.CellStyle, sb walk.SorterBase) {
	// draw header cells ourselves
	if style.Row() == -1 {
		canvas := style.Canvas()
		cols := tv.Columns()
		col := style.Col()
		dpi := canvas.DPI()
		bounds := style.Bounds()

		// brush for cell background
		brush, err := walk.NewSolidColorBrush(walk.RGB(200, 200, 200))
		if err != nil {
			log.Printf("%+v", err)
			return
		}
		defer brush.Dispose()

		// theres some rounding issue with setting columns widths and drawing
		// so we jigger around with x & width so we don't get spaces between the columns
		b := walk.RectangleFrom96DPI(walk.Rectangle{
			X:      bounds.X - 1,
			Y:      bounds.Y,
			Width:  bounds.Width + 2,
			Height: bounds.Height,
		}, dpi)

		err = canvas.FillRectanglePixels(brush, b)
		if err != nil {
			log.Printf("%+v", err)
			return
		}

		// draw a separator at left edge of column
		brush, err = walk.NewSolidColorBrush(walk.RGB(190, 190, 190))
		if err != nil {
			log.Printf("%+v", err)
			return
		}
		defer brush.Dispose()

		b = walk.RectangleFrom96DPI(walk.Rectangle{
			X:      bounds.X,
			Y:      bounds.Y,
			Width:  1,
			Height: bounds.Height,
		}, dpi)

		err = canvas.FillRectanglePixels(brush, b)
		if err != nil {
			log.Printf("%+v", err)
			return
		}

		// font for header text
		f := tv.Font()
		font, err := walk.NewFont(f.Family(), f.PointSize(), walk.FontBold)
		if err != nil {
			log.Printf("%+v", err)
			return
		}

		b = walk.RectangleFrom96DPI(walk.Rectangle{
			X:      bounds.X + 4,
			Y:      bounds.Y + 1,
			Width:  bounds.Width - 8,
			Height: bounds.Height - 1,
		}, dpi)

		err = canvas.DrawTextPixels(cols.At(col).Title(), font, 0, b, walk.TextLeft)
		if err != nil {
			log.Printf("%+v", err)
			return
		}

		// draw sort indicator
		if sb.SortedColumn() == col {
			c := "\u2BC5"
			if sb.SortOrder() == walk.SortDescending {
				c = "\u2BC6"
			}
			err = canvas.DrawTextPixels(c, font, 0, b, walk.TextRight)
			if err != nil {
				log.Printf("%+v", err)
				return
			}
		}
	}
}

// capAdjacentButtonRows keeps a button that sits next to a LineEdit at the field height.
// GrowableVert stretches the button to its row, and that flag also lets parent rows grow,
// so the field-and-button row is capped to the field height.
func capAdjacentButtonRows(w walk.Window) {
	if w == nil {
		return
	}

	if tw, ok := w.(*walk.TabWidget); ok {
		pages := tw.Pages()
		for i := 0; i < pages.Len(); i++ {
			capAdjacentButtonRows(pages.At(i))
		}
		return
	}

	c, ok := w.(walk.Container)
	if !ok {
		return
	}
	children := c.Children()
	if children == nil {
		return
	}

	if children.Len() == 2 {
		field, fieldOK := children.At(0).(*walk.LineEdit)
		_, buttonOK := children.At(1).(*walk.PushButton)
		if fieldOK && buttonOK {
			h := field.HeightPixels()
			if h <= 0 {
				h = field.SizeHint().Height
			}
			if h > 0 {
				cb := c.AsContainerBase()
				max := cb.MaxSizePixels()
				if max.Height != h {
					max.Height = h
					if err := cb.SetMinMaxSizePixels(cb.MinSizePixels(), max); err != nil {
						log.Printf("%+v", err)
					} else {
						cb.RequestLayout()
					}
				}
				if widget, ok := c.(walk.Widget); ok {
					if parent, ok := widget.Parent().(walk.Widget); ok {
						if err := parent.SetAlignment(walk.AlignHNearVNear); err != nil {
							log.Printf("%+v", err)
						}
					}
				}
			}
			return
		}
	}

	for i := 0; i < children.Len(); i++ {
		capAdjacentButtonRows(children.At(i))
	}
}

// launchQRZPage opens the users default web browser to the qso partners QRZ.com page
func launchQRZPage(call string) error {
	u := "https://www.qrz.com"
	if call != "" {
		u += "/db/" + strings.ReplaceAll(call, "%", "")
	}

	err := exec.Command(runDll32, "url.dll,FileProtocolHandler", u).Start()
	if err != nil {
		log.Printf("%+v", err)
		return err
	}

	return nil
}

// copyToClipboard populates the clipboard with text txt
func copyToClipboard(txt string) error {
	// clear what's in there (if not then what we copy only occupies the plain text clipboard)
	err := walk.Clipboard().Clear()
	if err != nil {
		log.Printf("%+v", err)
		return err
	}

	err = walk.Clipboard().SetText(txt)
	if err != nil {
		log.Printf("%+v", err)
		return err
	}

	return nil
}

func flashWindow(parent *walk.MainWindow, times uint32) {
	if parent == nil {
		return
	}

	type flashwinfo struct {
		CbSize    uint32
		Hwnd      win.HWND
		DwFlags   uint32
		UCount    uint32
		DwTimeout uint32
	}

	// flash both the window caption and taskbar button
	fw := flashwinfo{
		Hwnd:    parent.Handle(),
		DwFlags: 0x00000003,
		UCount:  times,
	}
	fw.CbSize = uint32(unsafe.Sizeof(fw))

	// flash continuously until the window comes to the foreground?
	if times == 0 {
		fw.DwFlags |= 0x0000000C
	}

	_, _, _ = flashWindowEx.Call(uintptr(unsafe.Pointer(&fw)))

	// now beep
	_ = win.MessageBeep(win.MB_OK)
}
