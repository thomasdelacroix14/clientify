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

type Commande struct {
	Numero   string `json:"numero"`
	Produit  string `json:"produit"`
	Quantite string `json:"quantite"`
	Prix     string `json:"Prix"`
	Nom      string `json:"nom"`
	Adresse  string `json:"adresse"`
	TVA      string `json:"tva"`
}

func loadTableCommand(clients *[]Commande, table *widget.Table, status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/commande/get")

		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur : " + err.Error())
			})
		}

		defer resp.Body.Close()

		var fetched []Commande
		fyne.Do(func() {
			*clients = fetched
			table.Refresh()
		})
	}()
}

func Show_list_commands() fyne.CanvasObject {
	title := canvas.NewText("Gestion des commandes", color.White)
	title.TextSize = 24

	add := widget.NewButton("Ajouter une commande", func() {
		println("ok")
	})

	head := container.NewHBox(container.NewCenter(title), layout.NewSpacer(), container.NewCenter(add))

	var commandes []Commande
	headers := []string{"N° commande", "Produit", "Quantité", "TVA", "Prix", "Nom commande", "Adresse livraison", "Action"}
	status := widget.NewLabel("")
	table := widget.NewTable(
		func() (int, int) {
			return len(commandes) + 1, len(headers)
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

			commande := commandes[id.Row-1]
			switch id.Col {
			case 0:
				label.SetText(commande.Numero)
			case 1:
				label.SetText(commande.Produit)
			case 2:
				label.SetText(commande.Quantite)
			case 3:
				label.SetText(commande.TVA)
			case 4:
				label.SetText(commande.Prix)
			case 5:
				label.SetText(commande.Nom)
			case 6:
				label.SetText(commande.Adresse)
			}
		},
	)

	table.SetColumnWidth(0, 200)
	table.SetColumnWidth(1, 200)
	table.SetColumnWidth(2, 200)
	table.SetColumnWidth(3, 200)
	table.SetColumnWidth(4, 200)
	table.SetColumnWidth(5, 200)
	table.SetColumnWidth(6, 200)
	table.SetColumnWidth(7, 200)
	table.SetColumnWidth(8, 200)

	table.SetRowHeight(0, 44)
	for i := 1; i <= len(commandes); i++ {
		table.SetRowHeight(i, 36)
	}

	loadTableCommand(&commandes, table, status)

	border := canvas.NewRectangle(color.Transparent)
	border.StrokeColor = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	border.StrokeWidth = 1
	new_table := container.NewStack(border, container.NewPadded(table))

	header := container.NewPadded(head)

	table_area := container.NewPadded(new_table)

	form := container.NewBorder(header, nil, nil, nil, table_area)

	return container.New(layout.NewCustomPaddedLayout(100, 100, 75, 75), form)
}
