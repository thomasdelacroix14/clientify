package view

import (
	"encoding/json"
	"image/color"
	"io"
	"net/http"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type Produit struct {
	Id              int    `json:"id"`
	Nom             string `json:"nom"`
	Quantite        int    `json:"quantite"`
	Nom_fournisseur string `json:"nom_fournisseur"`
}

func loadTableStock(products *[]Produit, table *widget.Table, status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/produit/get")

		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur : " + err.Error())
			})
			return
		}

		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur lecture : " + err.Error())
			})
			return
		}

		var fetched []Produit
		err = json.Unmarshal(body, &fetched)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur JSON : " + err.Error())
			})
			return
		}

		fyne.Do(func() {
			*products = fetched
			table.Refresh()
		})
	}()
}

func Show_stocks() fyne.CanvasObject {
	title := canvas.NewText("Gestion des stocks", color.White)
	title.TextSize = 24

	content := container.NewStack()
	add := widget.NewButton("Ajouter un produit", func() {
		content.Objects = []fyne.CanvasObject{
			Add_product(),
		}
		content.Refresh()
	})

	head := container.NewHBox(container.NewCenter(title), layout.NewSpacer(), container.NewCenter(add))

	var products []Produit
	headers := []string{"Produit", "Quantité", "Fournisseur", "Etat", "Action"}
	status := widget.NewLabel("")
	table := widget.NewTable(
		func() (int, int) {
			return len(products) + 1, len(headers)
		},
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			link := widget.NewHyperlink("Voir", nil)
			link.Hide()

			return container.NewStack(label, link)
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			cell := obj.(*fyne.Container)
			label := cell.Objects[0].(*widget.Label)
			stock_link := cell.Objects[1].(*widget.Hyperlink)

			if id.Row == 0 {
				label.SetText(headers[id.Col])
				label.Show()
				label.Alignment = fyne.TextAlignCenter
				label.Refresh()
				return
			}

			produit := products[id.Row-1]

			if id.Col == 3 {
				if produit.Quantite >= 50 {
					label.SetText("Suffisant")
				} else if produit.Quantite >= 20 && produit.Quantite < 50 {
					label.SetText("Attention")
				} else {
					label.SetText("A réapprovisionner")
				}
			}

			if id.Col == 4 {
				stock_link.SetText("Voir")
				stock_link.Alignment = fyne.TextAlignCenter
				label.Hide()
				stock_link.OnTapped = func() {
					content.Objects = []fyne.CanvasObject{Show_info_stock(produit)}
					content.Refresh()
				}
				stock_link.Show()
				return
			}

			stock_link.Hide()
			label.Show()

			switch id.Col {
			case 0:
				label.SetText(produit.Nom)
			case 1:
				label.SetText(strconv.Itoa(produit.Quantite))
			case 2:
				label.SetText(produit.Nom_fournisseur)
			}
			label.Alignment = fyne.TextAlignCenter
			label.Refresh()
		},
	)

	table.SetColumnWidth(0, 200)
	table.SetColumnWidth(1, 200)
	table.SetColumnWidth(2, 200)
	table.SetColumnWidth(3, 200)
	table.SetColumnWidth(4, 200)

	table.SetRowHeight(0, 44)
	for i := 1; i <= len(products); i++ {
		table.SetRowHeight(i, 36)
	}

	loadTableStock(&products, table, status)

	border := canvas.NewRectangle(color.Transparent)
	border.StrokeColor = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	border.StrokeWidth = 1
	new_table := container.NewStack(border, container.NewPadded(table))

	header := container.NewPadded(head)

	table_area := container.NewPadded(new_table)

	form := container.NewBorder(header, nil, nil, nil, table_area)

	page := container.New(layout.NewCustomPaddedLayout(100, 100, 175, 175), form)
	content.Objects = []fyne.CanvasObject{page}
	content.Refresh()

	return content
}
