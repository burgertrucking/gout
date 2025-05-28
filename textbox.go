package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	TextSize = 16
	TextStartX = 30
	TextStartY = 170
	// TODO: implement other textbox positions
	TextBoxX = 16
	TextBoxY = 160
)

var (
	font rl.Font
	fontMono rl.Font
	textSound rl.Sound
	textBoxTexture rl.Texture2D // TODO: boxes have variable sizes in original for eg. menus, implement this
)

type TextBox struct {
	msgIndex MsgId
	charsDrawn int
	strLen int
	isPrinting bool
}

func (t *TextBox) Update() {
	if t.isPrinting {
		if t.charsDrawn == t.strLen && CheckInput(KeyAccept, false) {
			player.SetCutsceneMode(false)
			t.endPrinting()
		} else if CheckInput(KeyCancel, false) {
			t.charsDrawn = t.strLen
		}
	}
}

func (t *TextBox) Draw() {
	if t.isPrinting {
		rl.DrawTexturePro(textBoxTexture,
			rl.NewRectangle(0, 0, float32(textBoxTexture.Width), float32(textBoxTexture.Height)),
			rl.NewRectangle(TextBoxX, TextBoxY, float32(textBoxTexture.Width), float32(textBoxTexture.Height)),
			rl.Vector2Zero(), 0, rl.White,
		)
		var strSlice = msgs[t.msgIndex][:t.charsDrawn + 1]
		rl.DrawTextEx(fontMono, strSlice, rl.NewVector2(TextStartX, TextStartY), TextSize, 0, rl.White)
		if t.charsDrawn < t.strLen {
			switch strSlice[t.charsDrawn] {
				case ' ':
				case '*':
				case '\n':
					break
				default:
					rl.PlaySound(textSound)
			}
			t.charsDrawn++
		}
	}
}

func (t *TextBox) BeginPrinting() {
	t.isPrinting = true
}

func (t *TextBox) endPrinting() {
	t.isPrinting = false
	t.charsDrawn = 0
}
