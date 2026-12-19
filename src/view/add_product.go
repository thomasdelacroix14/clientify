package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func Add_product() fyne.CanvasObject {
	add_product_title := canvas.NewText("Ajouter un client", color.White)
	add_product_title.TextSize = 22

	product_title := canvas.NewText("Nom : ", color.White)
	product_title.TextSize = 20
	product := widget.NewEntry()
	product.SetPlaceHolder("")

	quantity_title := canvas.NewText("Nom : ", color.White)
	quantity_title.TextSize = 20
	quantity := widget.NewEntry()
	quantity.SetPlaceHolder("")

	supplier_title := canvas.NewText("Nom : ", color.White)
	supplier_title.TextSize = 20
	supplier := widget.NewEntry()
	supplier.SetPlaceHolder("")

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_stocks()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(add_product_title, layout.NewSpacer(), back)

	button := widget.NewButton("Ajouter un produit", func() {})

	grid := container.New(layout.NewFormLayout(),
		product_title, product,
		quantity_title, quantity,
		supplier_title, supplier,
	)

	form := container.NewVBox(
		title,
		grid,
		button,
	)

	tab := container.New(layout.NewCustomPaddedLayout(100, 100, 300, 300), form)
	content.Objects = []fyne.CanvasObject{tab}
	content.Refresh()

	return content
}
