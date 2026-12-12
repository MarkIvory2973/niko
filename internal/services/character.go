package services

import (
	"cmp"
	"niko/pkg/maths"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Character struct {
	Window *application.WebviewWindow

	Skin    string
	Walking bool
	Facing  string

	Speed int
}

func (character *Character) SetSkin(skin string) {
	character.Skin = skin
	character.Window.EmitEvent("character.skin", skin)
}

func (character *Character) SetWalking(walking bool) {
	character.Walking = walking
	character.Window.EmitEvent("character.walking", walking)
}

func (character *Character) SetFacing(facing string) {
	character.Facing = facing
	character.Window.EmitEvent("character.facing", facing)
}

func (character *Character) ToggleSkin() {
	switch character.Skin {
	case "niko":
		character.SetSkin("en")
	case "en":
		character.SetSkin("niko")
	}
}

func (character *Character) Walk(relativeX int, relativeY int) {
	if character.Walking {
		return
	}

	character.SetWalking(true)
	defer character.SetWalking(false)

	currentX, currentY := character.Window.Position()

	if relativeX < 0 {
		character.SetFacing("left")
	} else if relativeX > 0 {
		character.SetFacing("right")
	}

	for range maths.Abs(relativeX) {
		if relativeX == 0 {
			break
		}

		currentX += cmp.Compare(relativeX, 0)
		character.Window.SetPosition(currentX, currentY)
		time.Sleep(time.Duration(1000/character.Speed) * time.Millisecond)
	}

	if relativeY < 0 {
		character.SetFacing("back")
	} else if relativeY > 0 {
		character.SetFacing("front")
	}

	for range maths.Abs(relativeY) {
		if relativeY == 0 {
			break
		}

		currentY += cmp.Compare(relativeY, 0)
		character.Window.SetPosition(currentX, currentY)
		time.Sleep(time.Duration(1000/character.Speed) * time.Millisecond)
	}

	screen, err := character.Window.GetScreen()
	if err != nil {
		panic(err)
	}

	if screen.Size.Height < currentY {
		os.Exit(0)
	}
}
