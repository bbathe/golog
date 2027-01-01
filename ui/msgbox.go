package ui

import (
	"log"

	"github.com/tailscale/walk"
	"github.com/tailscale/win"
)

func showTaskDialog(p walk.Form, content string, icon walk.TaskDialogSystemIcon) {
	_, err := walk.NewTaskDialog().Show(walk.TaskDialogOpts{
		Owner:         p,
		Title:         appName,
		Content:       content,
		IconSystem:    icon,
		CommonButtons: win.TDCBF_OK_BUTTON,
	})
	if err != nil {
		log.Printf("%+v", err)
	}
}

// MsgError displays dialog to user with error details
func MsgError(p walk.Form, err error) {
	showTaskDialog(p, err.Error(), walk.TaskDialogSystemIconError)
}

// MsgInformation displays dialog to user with non-error information
func MsgInformation(p walk.Form, info string) {
	showTaskDialog(p, info, walk.TaskDialogSystemIconInformation)
}

// MsgYesNo asks a yes or no question and reports whether the user chose Yes.
func MsgYesNo(p walk.Form, instruction, content string) bool {
	yes := false

	opts := walk.TaskDialogOpts{
		Owner:         p,
		Title:         appName,
		Instruction:   instruction,
		Content:       content,
		IconSystem:    walk.TaskDialogSystemIconWarning,
		CommonButtons: win.TDCBF_YES_BUTTON | win.TDCBF_NO_BUTTON,
		DefaultButton: walk.TaskDialogDefaultButtonNo,
	}
	if ev := opts.CommonButtonClicked(win.TDCBF_YES_BUTTON); ev != nil {
		ev.Attach(func() bool {
			yes = true
			// walk treats true as "keep the dialog open"
			return false
		})
	}

	_, err := walk.NewTaskDialog().Show(opts)
	if err != nil {
		log.Printf("%+v", err)
		return false
	}

	return yes
}
