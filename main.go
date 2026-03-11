package main

import (
	"log"
	"sync"

	"github.com/gogpu/gogpu"
	"github.com/jdbann/park/game"
)

func main() {
	game := game.New()

	app := gogpu.NewApp(gogpu.DefaultConfig())

	// Ensure initialization only happens once - has to start after the app is setup though.
	var once sync.Once

	app.OnUpdate(func(f float64) {
		if app.DeviceProvider() == nil || app.DeviceProvider().Device() == nil {
			return
		}

		once.Do(func() {
			game.Initialize(app.DeviceProvider())
		})

		game.Tick(f)

		if ok := game.Update(); !ok {
			app.Quit()
		}
	})

	app.OnDraw(func(dc *gogpu.Context) {
		game.Draw(dc)
	})

	app.OnClose(func() {
		game.Finalize()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
