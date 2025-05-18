package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Actor interface {
	Update()
	Draw()
}

func main() {
	const TargetFps = 30
	const TextSize = 16
	const ResX = 320
	const ResY = 240
	const RenderScale = 2

	rl.SetTraceLogLevel(rl.LogDebug)

	rl.InitWindow(ResX*RenderScale, ResY*RenderScale, "ut thing")
	defer rl.CloseWindow()

	rl.SetTargetFPS(TargetFps)

	// Entities
	var player Actor = &Player{
		Texture: rl.LoadTexture("./img/colever.png"),
		Pos: rl.NewVector2(70, 183),
	}
	// Resources
	var font = rl.LoadFont("./font/DTM-Sans.otf")
	_ = font // TEMP
	var mono = rl.LoadFont("./font/DTM-Mono.otf")
	var screenshot = rl.LoadTexture("./img/texttest.png")
	// Data
	const TestString = "* Only the fearless may proceed.\n* Brave ones, foolish ones.\n* Both walk not the middle road."
	// Variables and Structures
	var drawTestText = false
	var drawTestImg = true
	var renderTexture = rl.LoadRenderTexture(ResX, ResY)
	var renderSource = rl.NewRectangle(0, 0, float32(renderTexture.Texture.Width), -float32(renderTexture.Texture.Height))
	var renderDest = rl.NewRectangle(0, 0,renderSource.Width*RenderScale,renderSource.Height*RenderScale)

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
		rl.BeginTextureMode(renderTexture)
			rl.ClearBackground(rl.DarkGray)
			if drawTestImg {
				rl.DrawTextureEx(screenshot, rl.Vector2Zero(), 0, 0.5, rl.White)
			}
			player.Draw()
			if drawTestText {
				rl.DrawTextEx(mono, TestString, rl.NewVector2(30, 170), TextSize, 0, rl.White)
			}
		rl.EndTextureMode()
		rl.BeginDrawing()
			rl.DrawTexturePro(renderTexture.Texture, renderSource, renderDest, rl.Vector2Zero(), 0, rl.White)
		rl.EndDrawing()
	}
}
