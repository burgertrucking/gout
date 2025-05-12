package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const PixelSpriteScale = 2

type Actor interface {
	Update()
	Draw()
}

func main() {
	rl.SetTraceLogLevel(rl.LogDebug)

	rl.InitWindow(640, 480, "ut thing")
	defer rl.CloseWindow()

	rl.SetTargetFPS(30)

	var player Actor = &Player{
		Texture: rl.LoadTexture("./img/colever.png"),
		Pos: rl.Vector2{X: 0, Y: 0},
	}
	var font = rl.LoadFont("./font/fnt_main.ttf")
	var testString = [3]string{	
		"*  Only  the  fearless  may  proceed.",
		"*  Brave  ones,   foolish  ones.",
		"*  Both  walk  not  the  middle  road.",
	}
	var texttest = rl.LoadTexture("./img/texttest.png")
	var drawTestText = true
	var drawTestImg = true

	for !rl.WindowShouldClose() {
		// Update
		player.Update()
		if (rl.IsKeyPressed(rl.KeyF)) {
			drawTestText = !drawTestText
		}
		if (rl.IsKeyPressed(rl.KeyG)) {
			drawTestImg = !drawTestImg
		}

		// Draw
		rl.BeginDrawing()
			rl.ClearBackground(rl.DarkGray)
			if (drawTestImg) {
				rl.DrawTexture(texttest, 0, 0, rl.White)
			}
			player.Draw()
			if (drawTestText) {
				for i, str := range testString {
					rl.DrawTextEx(font, str, rl.Vector2{X: 60, Y: 340 + 36*float32(i)}, 32, 1.8, rl.White)
				}
			}
		rl.EndDrawing()
	}
}
