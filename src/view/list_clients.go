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

type Client struct {
	Nom         string `json:"nom"`
	Prenom      string `json:"prenom"`
	Numero      string `json:"numero"`
	Email       string `json:"email"`
	Adresse     string `json:"adresse"`
	Ville       string `json:"ville"`
	Code_postal string `json:"code_postal"`
}

func loadTable(clients *[]Client, table *widget.Table, status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/client/get")

		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur : " + err.Error())
			})
		}

		defer resp.Body.Close()

		var fetched []Client
		fyne.Do(func() {
			*clients = fetched
			table.Refresh()
		})
	}()
}

func Show_list_clients() fyne.CanvasObject {
	title := canvas.NewText("Gestion des clients", color.White)
	title.TextSize = 24

	add := widget.NewButton("Ajouter un client", func() {
		println("ok")
	})

	head := container.NewHBox(container.NewCenter(title), layout.NewSpacer(), container.NewCenter(add))

	var clients []Client
	headers := []string{"Nom", "Prénom", "N° téléphone", "E-mail", "Code postal", "Ville", "Adresse", "Action"}
	status := widget.NewLabel("")
	table := widget.NewTable(
		func() (int, int) {
			return len(clients) + 1, len(headers)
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

			client := clients[id.Row-1]
			switch id.Col {
			case 0:
				label.SetText(client.Nom)
			case 1:
				label.SetText(client.Prenom)
			case 2:
				label.SetText(client.Numero)
			case 3:
				label.SetText(client.Email)
			case 4:
				label.SetText(client.Code_postal)
			case 5:
				label.SetText(client.Ville)
			case 6:
				label.SetText(client.Adresse)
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
	for i := 1; i <= len(clients); i++ {
		table.SetRowHeight(i, 36)
	}

	loadTable(&clients, table, status)

	border := canvas.NewRectangle(color.Transparent)
	border.StrokeColor = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	border.StrokeWidth = 1
	new_table := container.NewStack(border, container.NewPadded(table))

	header := container.NewPadded(head)

	table_area := container.NewPadded(new_table)

	form := container.NewBorder(header, nil, nil, nil, table_area)

	return container.New(layout.NewCustomPaddedLayout(100, 75, 75, 100), form)
}
