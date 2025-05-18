package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const TargetFps = 30
const TextSize = 16

type Actor interface {
	Update()
	Draw()
}

func main() {
	rl.SetTraceLogLevel(rl.LogDebug)

	rl.InitWindow(320, 240, "ut thing")
	defer rl.CloseWindow()

	rl.SetTargetFPS(TargetFps)

	var player Actor = &Player{
		Texture: rl.LoadTexture("./img/colever.png"),
		Pos: rl.Vector2{X: 70, Y: 183},
	}
	var font = rl.LoadFont("./font/DTM-Sans.otf")
	_ = font // TEMP
	var mono = rl.LoadFont("./font/DTM-Mono.otf")
	var testString = "* Only the fearless may proceed.\n* Brave ones, foolish ones.\n* Both walk not the middle road."
	var screenshot = rl.LoadTexture("./img/collisiontest.png")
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
				rl.DrawTextureEx(screenshot, rl.Vector2Zero(), 0, 0.5, rl.White)
			}
			player.Draw()
			if drawTestText {
				rl.DrawTextEx(mono, testString, rl.Vector2{X: 30, Y: 170}, TextSize, 0, rl.White)
			}
		rl.EndDrawing()
	}
}
