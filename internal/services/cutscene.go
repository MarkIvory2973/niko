package services

import "time"

type Cutscene struct {
	Character
}

func (cutscene *Cutscene) Init() {
	x, y := cutscene.Window.Position()
	screen, err := cutscene.Window.GetScreen()
	if err != nil {
		panic(err)
	}

	cutscene.Window.SetPosition(x, screen.Size.Height)
	cutscene.Walk(0, y-screen.Size.Height)

	time.Sleep(1 * time.Second)

	cutscene.SetFacing("left")

	time.Sleep(1 * time.Second)

	cutscene.SetFacing("front")
}
