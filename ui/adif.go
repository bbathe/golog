package ui

import (
	"fmt"
	"log"

	"github.com/bbathe/golog/adif"
	"github.com/bbathe/golog/models/qso"
	"github.com/tailscale/walk"

	"github.com/tailscale/walk/declarative"
)

func qslFromAlreadySent(alreadySent bool) qso.QSLSent {
	if alreadySent {
		return qso.Sent
	}
	return qso.NotSent
}

func importedQSOText(n int) string {
	if n == 1 {
		return "imported 1 QSO"
	}
	return fmt.Sprintf("imported %d QSOs", n)
}

// importADIF drives the user thru importing QSOs from an ADIF file
func importADIF(parent walk.Form) error {
	var adifDlg *walk.Dialog

	var leADIFFile *walk.LineEdit

	var cbClublog *walk.CheckBox
	var cbLoTW *walk.CheckBox
	var cbQRZ *walk.CheckBox

	err := declarative.Dialog{
		AssignTo:  &adifDlg,
		Title:     appName + " Import ADIF",
		Icon:      appIcon,
		FixedSize: true,
		MinSize:   declarative.Size{Width: 600},
		Font: declarative.Font{
			Family:    "MS Shell Dlg 2",
			PointSize: 10,
		},
		Layout: declarative.VBox{Alignment: declarative.AlignHNearVNear},
		Children: []declarative.Widget{
			declarative.Composite{
				Layout: declarative.VBox{},
				Children: []declarative.Widget{
					declarative.Label{
						Text: "ADIF File",
					},
					declarative.Composite{
						Layout: declarative.HBox{MarginsZero: true},
						Children: []declarative.Widget{
							declarative.LineEdit{
								AssignTo: &leADIFFile,
								ReadOnly: true,
							},
							declarative.PushButton{
								Text:           "\u2026",
								UseLayoutFlags: true,
								LayoutFlags:    walk.GrowableHorz | walk.GrowableVert,
								MaxSize:        declarative.Size{Width: 30},
								MinSize:        declarative.Size{Width: 30},
								Font: declarative.Font{
									Family:    "MS Shell Dlg 2",
									PointSize: 9,
								},
								OnClicked: func() {
									fname, err := OpenFilePicker(parent, "Select file to import", "ADIF Files (*.adi;*.adif)|*.adi;*.adif|All Files (*.*)|*.*")
									if err != nil {
										MsgError(adifDlg, err)
										log.Printf("%+v", err)
										return
									}

									if fname != nil {
										err = leADIFFile.SetText(*fname)
										if err != nil {
											MsgError(adifDlg, err)
											log.Printf("%+v", err)
											return
										}
									}
								},
							},
						},
					},
				},
			},
			declarative.Composite{
				Layout: declarative.HBox{},
				Children: []declarative.Widget{
					declarative.RadioButtonGroupBox{
						Title:  "Already sent",
						Layout: declarative.VBox{},
						Children: []declarative.Widget{
							declarative.CheckBox{
								Text:     "Already sent to LoTW",
								AssignTo: &cbLoTW,
							},
							declarative.CheckBox{
								Text:     "Already sent to QRZ",
								AssignTo: &cbQRZ,
							},
							declarative.CheckBox{
								Text:     "Already sent to Club Log",
								AssignTo: &cbClublog,
							},
						},
					},
				},
			},
			declarative.Composite{
				Layout: declarative.HBox{},
				Children: []declarative.Widget{
					declarative.HSpacer{},
					declarative.PushButton{
						Text: "OK",
						OnClicked: func() {
							fname := leADIFFile.Text()
							if fname == "" {
								err := fmt.Errorf("select an ADIF file to import")
								MsgError(adifDlg, err)
								log.Printf("%+v", err)
								return
							}

							qs, err := adif.ReadFromFile(
								fname,
								qslFromAlreadySent(cbLoTW.Checked()),
								qslFromAlreadySent(cbQRZ.Checked()),
								qslFromAlreadySent(cbClublog.Checked()),
							)
							if err != nil {
								MsgError(adifDlg, err)
								log.Printf("%+v", err)
								return
							}

							added, err := qso.BulkAdd(qs)
							if err != nil {
								MsgError(adifDlg, err)
								log.Printf("%+v", err)
								return
							}

							MsgInformation(adifDlg, importedQSOText(added))
							adifDlg.Accept()
						},
					},
					declarative.PushButton{
						Text: "Cancel",
						OnClicked: func() {
							adifDlg.Cancel()
						},
					},
				},
			},
		},
	}.Create(parent)
	if err != nil {
		MsgError(parent, err)
		log.Printf("%+v", err)
		return err
	}

	capAdjacentButtonRows(adifDlg)
	adifDlg.SizeChanged().Attach(func() {
		capAdjacentButtonRows(adifDlg)
	})

	// start message loop
	runDialog(adifDlg, parent)

	return nil
}

// exportADIF drives the user thru exporting QSOs to an ADIF file
func exportADIF(parent walk.Form) {
	fname, err := SaveFilePicker(parent, "Select file to export QSOs", "ADIF Files (*.adi;*.adif)|*.adi;*.adif|All Files (*.*)|*.*")
	if err != nil {
		MsgError(nil, err)
		log.Printf("%+v", err)
		return
	}

	if fname != nil {
		qs, err := qso.All()
		if err != nil {
			MsgError(nil, err)
			log.Printf("%+v", err)
			return
		}

		err = adif.WriteToFile(qs, *fname)
		if err != nil {
			MsgError(nil, err)
			log.Printf("%+v", err)
			return
		}
	}
}
