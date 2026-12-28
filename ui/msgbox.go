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
