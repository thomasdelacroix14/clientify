package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func Layout(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{R: 70, G: 70, B: 70, A: 255})

	var connected_user string
	var auth_btn *widget.Button
	var refresh_btn func()

	type nav_item struct {
		key   string
		label string
		page  func() fyne.CanvasObject
	}

	items := []nav_item{
		{
			key:   "home",
			label: "Accueil",
			page:  func() fyne.CanvasObject { return Home() },
		},
		{
			key:   "clients",
			label: "Client",
			page:  func() fyne.CanvasObject { return Show_list_clients() },
		},
		{
			key:   "commandes",
			label: "Commande",
			page:  func() fyne.CanvasObject { return Show_list_commands() },
		},
		{
			key:   "stocks",
			label: "Stocks",
			page:  func() fyne.CanvasObject { return Show_stocks() },
		},
	}

	tabs_box := container.NewHBox()
	var rebuild_tabs func()

	rebuild_tabs = func() {
		tabs_box.Objects = nil
		for _, it := range items {
			current := it
			btn := widget.NewButton(current.label, func() {

				rebuild_tabs()
			})
			tabs_box.Add(btn)
		}
		tabs_box.Refresh()
	}
	rebuild_tabs()

	refresh_btn = func() {
		if connected_user != "" {
			auth_btn.SetText(connected_user)
			auth_btn.OnTapped = func() {
				connected_user = ""
				refresh_btn()
			}
		} else {
			auth_btn.SetText("Connexion")
			connected_user = ""
			refresh_btn()
		}
		auth_btn.Refresh()

	}

	auth_btn = widget.NewButton("Connexion", nil)

	row := container.NewPadded(
		container.NewHBox(
			tabs_box,
			layout.NewSpacer(),
			auth_btn,
		),
	)

	band := canvas.NewRectangle(color.NRGBA{R: 32, G: 36, B: 44, A: 255})
	band.SetMinSize(fyne.NewSize(50, 100))
	navbar := container.NewStack(band, row)
	main_layout := container.NewBorder(navbar, nil, nil, nil, content)

	return container.NewStack(bg, main_layout)
}
