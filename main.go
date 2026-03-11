package main

import (
	"log"
	"sync"

	"github.com/gogpu/gogpu"
	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark-tools/system"
)

func main() {
	game := app.New()
	game.TPS = 30

	game.AddSystem(&system.FixedTermination{Steps: int64(game.TPS) * 5})

	app := gogpu.NewApp(gogpu.DefaultConfig())

	var once sync.Once

	app.OnUpdate(func(f float64) {
		once.Do(game.Initialize)

		if ok := game.Update(); !ok {
			app.Quit()
		}
	})

	app.OnDraw(func(dc *gogpu.Context) {
		game.UpdateUI()
	})

	app.OnClose(func() {
		game.Finalize()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
