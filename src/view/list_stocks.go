package view

import (
	"image/color"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type Stock struct {
	Produit  string `json:"produit"`
	Quantite string `json:"quantite"`
}

func loadTableStock(stocks *[]Stock, table *widget.Table, status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/stock/get")

		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur : " + err.Error())
			})
		}

		defer resp.Body.Close()

		var fetched []Stock
		fyne.Do(func() {
			*stocks = fetched
			table.Refresh()
		})
	}()
}

func Show_stocks() fyne.CanvasObject {
	title := canvas.NewText("Gestion des stocks", color.White)
	title.TextSize = 24

	add := widget.NewButton("Ajouter un produit", func() {
		println("ok")
	})

	head := container.NewHBox(container.NewCenter(title), layout.NewSpacer(), container.NewCenter(add))

	var stocks []Stock
	headers := []string{"Produit", "Quantité", "Etat"}
	status := widget.NewLabel("")
	table := widget.NewTable(
		func() (int, int) {
			return len(stocks) + 1, len(headers)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)

			if id.Row == 0 {
				label.SetText(headers[id.Col])
				label.Alignment = fyne.TextAlignCenter
				label.Refresh()
				return
			}

			stock := stocks[id.Row-1]
			switch id.Col {
			case 0:
				label.SetText(stock.Produit)
			case 1:
				label.SetText(stock.Quantite)
			}
		},
	)

	table.SetColumnWidth(0, 200)
	table.SetColumnWidth(1, 200)
	table.SetColumnWidth(2, 200)

	table.SetRowHeight(0, 44)
	for i := 1; i <= len(stocks); i++ {
		table.SetRowHeight(i, 36)
	}

	loadTableStock(&stocks, table, status)

	border := canvas.NewRectangle(color.Transparent)
	border.StrokeColor = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	border.StrokeWidth = 1
	new_table := container.NewStack(border, container.NewPadded(table))

	header := container.NewPadded(head)

	table_area := container.NewPadded(new_table)

	form := container.NewBorder(header, nil, nil, nil, table_area)

	return container.New(layout.NewCustomPaddedLayout(100, 100, 375, 375), form)
}
