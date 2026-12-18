package view

import (
	"encoding/json"
	"image/color"
	"io"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type Client struct {
	Id          int    `json:"id"`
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

		var fetched []Client
		err = json.Unmarshal(body, &fetched)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur JSON : " + err.Error())
			})
			return
		}

		fyne.Do(func() {
			*clients = fetched
			table.Refresh()
		})
	}()
}

func Show_list_clients() fyne.CanvasObject {
	title := canvas.NewText("Gestion des clients", color.White)
	title.TextSize = 24

	content := container.NewStack()
	add := widget.NewButton("Ajouter un client", func() {
		content.Objects = []fyne.CanvasObject{
			Add_client(),
		}
		content.Refresh()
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
			label := widget.NewLabel("")
			link := widget.NewHyperlink("Voir", nil)
			link.Hide()

			return container.NewStack(label, link)
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			cell := obj.(*fyne.Container)
			label := cell.Objects[0].(*widget.Label)
			client_link := cell.Objects[1].(*widget.Hyperlink)

			label.Hide()
			client_link.Hide()

			if id.Row == 0 {
				label.SetText(headers[id.Col])
				label.Show()
				label.Alignment = fyne.TextAlignCenter
				label.Refresh()
				return
			}

			client := clients[id.Row-1]

			if id.Col == 7 {
				client_link.SetText("Voir")
				client_link.Alignment = fyne.TextAlignCenter
				label.Hide()
				client_link.OnTapped = func() {
					content.Objects = []fyne.CanvasObject{Show_info_client(client)}
					content.Refresh()
				}
				client_link.Show()
				return
			}

			client_link.Hide()
			label.Show()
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
			label.Alignment = fyne.TextAlignCenter
			label.Refresh()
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

	page := container.New(layout.NewCustomPaddedLayout(100, 100, 75, 75), form)
	content.Objects = []fyne.CanvasObject{page}
	content.Refresh()

	return content
}
