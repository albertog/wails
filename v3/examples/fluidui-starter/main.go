package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const (
	pageHome     = "home"
	pageSettings = "settings"
	pageAbout    = "about"
)

func main() {
	app := application.New(application.Options{
		Name: "fluidui-sidebar",
	})

	// Estado para la navegación lateral
	nav := fluidui.NewNav(pageHome)

	// Estado del ejemplo de saludo
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")

	// Texto que cambia según la sección seleccionada (o puedes usar fluidui.Pages(nav))
	title := fluidui.NewProperty("Inicio")

	content := func() fluidui.Element {
		sidebar := fluidui.NewSidebar(fluidui.SidebarOptions{
			Items: []fluidui.SidebarItem{
				{Value: pageHome, Text: "Inicio"},
				{Value: pageSettings, Text: "Ajustes"},
				{Value: pageAbout, Text: "Acerca de"},
			},
			Active: pageHome,
		}).BindValue(nav)

		mainArea := fluidui.FlexColumn(
			fluidui.Text("").ID("page-title").BindText(title).FontSize(14),
			fluidui.Text("").ID("greeting").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().ID("name").Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").ID("greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),

			fluidui.Button("Greet1").ID("greet2")
				.Do(func() error {
					greeting.Set("Hello, " + name.Get())
				return nil
			})
			.Tone(fluidui.ToneWarning),
		).ID("content").Padding(24).Gap(12)

		return fluidui.FlexRow(
			sidebar,
			mainArea,
		).ID("root")
	}

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title:   "App con menú lateral",
		Width:   720,
		Height:  460,
		Content: window.Content(content),
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
