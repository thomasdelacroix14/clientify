package view

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func Show_list_fournisseurs() fyne.CanvasObject {

	form := container.NewBorder(nil, nil, nil, nil)
	return container.New(layout.NewCustomPaddedLayout(100, 75, 75, 100), form)

}
