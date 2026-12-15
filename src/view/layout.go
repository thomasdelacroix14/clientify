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

	var auth_btn *widget.Button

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
		{
			key:   "fournisseurs",
			label: "Fournisseur",
			page:  func() fyne.CanvasObject { return Show_list_fournisseurs() },
		},
		{
			key:   "tresorerie",
			label: "Trésorerie",
			page:  func() fyne.CanvasObject { return Show_stocks() },
		},
		{
			key:   "tab_de_bord",
			label: "Tableau de bord",
			page:  func() fyne.CanvasObject { return Show_stocks() },
		},
	}

	tabs_box := container.NewHBox()
	var rebuild_tabs func()
	active_key := "home"

	content_container := container.NewStack(content)

	rebuild_tabs = func() {
		tabs_box.Objects = nil
		for _, it := range items {
			current := it
			btn := widget.NewButton(current.label, func() {
				active_key = current.key
				content_container.RemoveAll()
				content_container.Add(current.page())
				content_container.Refresh()
				rebuild_tabs()
			})

			if current.key == active_key {
				btn.Importance = widget.HighImportance
			} else {
				btn.Importance = widget.MediumImportance
			}

			tabs_box.Add(btn)
		}
		tabs_box.Refresh()
	}
	rebuild_tabs()

	auth_btn = widget.NewButton("Profil", func() {
		fyne.Do(func() {
			view := Show_profile()
			content_container.Objects = []fyne.CanvasObject{view}
			content_container.Refresh()
		})
	})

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
	main_layout := container.NewBorder(navbar, nil, nil, nil, content_container)

	return container.NewStack(bg, main_layout)
}
