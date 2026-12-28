package ui

import (
	"log"

	"github.com/tailscale/walk"
)

// runDialog shows dlg centered on owner and kept inside that monitor's work area.
// Walk places a dialog before layout gives it its real height, so Run would leave
// a tall dialog partly off the screen when the owner sits near the bottom.
func runDialog(dlg *walk.Dialog, owner walk.Form) {
	dlg.Show()
	placeDialogOnOwner(dlg, owner)
	walk.App().RunModal(dlg)
}

func placeDialogOnOwner(dlg *walk.Dialog, owner walk.Form) {
	if owner == nil {
		return
	}

	ob := owner.BoundsPixels()
	db := dlg.BoundsPixels()
	r := walk.Rectangle{
		X:      ob.X + (ob.Width-db.Width)/2,
		Y:      ob.Y + (ob.Height-db.Height)/2,
		Width:  db.Width,
		Height: db.Height,
	}

	work := owner.Monitor().WorkArea()
	if r.Width > work.Width {
		r.X = work.X
	} else {
		if r.X < work.X {
			r.X = work.X
		}
		if r.X+r.Width > work.X+work.Width {
			r.X = work.X + work.Width - r.Width
		}
	}
	if r.Height > work.Height {
		r.Y = work.Y
	} else {
		if r.Y < work.Y {
			r.Y = work.Y
		}
		if r.Y+r.Height > work.Y+work.Height {
			r.Y = work.Y + work.Height - r.Height
		}
	}

	if err := dlg.SetBoundsPixels(r); err != nil {
		log.Printf("%+v", err)
	}
}

// OpenFilePicker presents the open file dialog for the user to choose a file
func OpenFilePicker(parent walk.Form, title, filters string) (*string, error) {
	dlg := new(walk.FileDialog)
	dlg.Filter = filters
	dlg.Title = title

	ok, err := dlg.ShowOpen(parent)
	if err != nil {
		return nil, err
	} else if !ok {
		return nil, nil
	}

	return &dlg.FilePath, nil
}

// OpenFilePicker presents the open file dialog for the user to choose a file
func OpenFilePickerWithInitialDir(parent walk.Form, title, filters string, initialdirpath string) (*string, error) {
	dlg := new(walk.FileDialog)
	dlg.Filter = filters
	dlg.Title = title
	dlg.InitialDirPath = initialdirpath

	ok, err := dlg.ShowOpen(parent)
	if err != nil {
		return nil, err
	} else if !ok {
		return nil, nil
	}

	return &dlg.FilePath, nil
}

// SaveFilePicker presents the save file dialog for the user to choose a file
func SaveFilePicker(parent walk.Form, title, filters string) (*string, error) {
	dlg := new(walk.FileDialog)
	dlg.Filter = filters
	dlg.Title = title

	ok, err := dlg.ShowSave(parent)
	if err != nil {
		return nil, err
	} else if !ok {
		return nil, nil
	}

	return &dlg.FilePath, nil
}

// OpenFolderPicker presents the browse for folder dialog for the user to choose a folder
func OpenFolderPicker(parent walk.Form, title string) (*string, error) {
	dlg := new(walk.FileDialog)
	dlg.Title = title

	ok, err := dlg.ShowBrowseFolder(parent)
	if err != nil {
		return nil, err
	} else if !ok {
		return nil, nil
	}

	return &dlg.FilePath, nil
}
