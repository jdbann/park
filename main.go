package main

import (
	"log"

	"github.com/gogpu/gogpu"
	"github.com/jdbann/park/game"
)

func main() {
	app := gogpu.NewApp(gogpu.DefaultConfig())

	game := game.New(app)

	app.OnUpdate(game.Tick)
	app.OnDraw(game.Draw)
	app.OnClose(game.Finalize)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
