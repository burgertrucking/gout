package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const TargetFps = 30
const PixelSpriteScale = 2

type Actor interface {
	Update()
	Draw()
}

func main() {
	rl.SetTraceLogLevel(rl.LogDebug)

	rl.InitWindow(640, 480, "ut thing")
	defer rl.CloseWindow()

	rl.SetTargetFPS(TargetFps)

	var player Actor = &Player{
		Texture: rl.LoadTexture("./img/colever.png"),
		Pos: rl.Vector2{X: 140, Y: 365},
	}
	var font = rl.LoadFont("./font/DTM-Sans.otf")
	_ = font // TEMP
	var mono = rl.LoadFont("./font/DTM-Mono.otf")
	var testString = [3]string{	
		"* Only the fearless may proceed.",
		"* Brave ones, foolish ones.",
		"* Both walk not the middle road.",
	}
	_ = testString // TEMP
	var testString2 = "* Only the fearless may proceed.\n* Brave ones, foolish ones.\n* Both walk not the middle road." // lol
	var screenshot = rl.LoadTexture("./img/texttest.png")
	var drawTestText = false
	var drawTestImg = true

	for !rl.WindowShouldClose() {
		// Update
		player.Update()
		if rl.IsKeyPressed(rl.KeyF) {
			drawTestText = !drawTestText
		}
		if rl.IsKeyPressed(rl.KeyG) {
			drawTestImg = !drawTestImg
		}

		// Draw
		rl.BeginDrawing()
			rl.ClearBackground(rl.DarkGray)
			if drawTestImg {
				rl.DrawTexture(screenshot, 0, 0, rl.White)
			}
			player.Draw()
			if drawTestText {
				// for i, str := range testString {
				// 	rl.DrawTextEx(mono, str, rl.Vector2{X: 60, Y: 340 + 36*float32(i)}, 32, 0, rl.White)
				// }
				rl.DrawTextEx(mono, testString2, rl.Vector2{X: 60, Y: 340+2}, 32, 0, rl.White)
			}
		rl.EndDrawing()
	}
}
