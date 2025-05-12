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
	var font = rl.LoadFont("./font/fnt_maintext.ttf")
	const TestString = "* Only the fearless may proceed.\n* Brave ones, foolish ones.\n* Both not walk the middle road."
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
				rl.DrawTextEx(font, TestString, rl.Vector2{X: 60, Y: 340}, 32, 3.2, rl.White)
			}
		rl.EndDrawing()
	}
}
