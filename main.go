package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// HACK: lmao global go brr
var collisionBlock = TerrainSolid{
	BBox: rl.NewRectangle(40, 180, TileSize, TileSize),
	Type: SolidType(Single),
}

type Actor interface {
	Update()
	Draw()
}

func main() {
	const (
		TargetFps = 30
		TextSize = 16
		ResX = 320
		ResY = 240
		RenderScale = 2
		TextboxStartX = 30
		TextboxStartY = 170
		LLCollTestX = 60 // in collisiontest.png, where frisk hits the lower left wall
		LLCollTestY = 168
		URCollTestX = 180 // where frisk hits the upper right wall (although pressing up+left) FIXME: this is wrong tho
		URCollTestY = 61
	)

	rl.SetTraceLogLevel(rl.LogDebug)

	rl.InitWindow(ResX*RenderScale, ResY*RenderScale, "ut thing")
	defer rl.CloseWindow()
	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	rl.SetTargetFPS(TargetFps)

	// Entities
	var player Actor = &Player{
		Texture: rl.LoadTexture("./img/colever.png"),
		Pos: rl.NewVector2(LLCollTestX, LLCollTestY),
	}
	// Resources
	var (
		font = rl.LoadFont("./fnt/DTM-Sans.otf")
		mono = rl.LoadFont("./fnt/DTM-Mono.otf")
		screenshot = rl.LoadTexture("./img/collisiontest.png")
		textSound = rl.LoadSound("./snd/snd_text1.wav")
		collisionBlockImg = rl.LoadTexture("./img/solidsmall.png") // TEMP
	)
	_ = font // TEMP
	// Data
	const TestString = "* Only the fearless may proceed.\n* Brave ones, foolish ones.\n* Both walk not the middle road."
	// Variables and Structures
	var (
		drawTestText = false
		drawTestImg = true
		textIncrement = 0
		renderTexture = rl.LoadRenderTexture(ResX, ResY)
		renderSource = rl.NewRectangle(0, 0, float32(renderTexture.Texture.Width), -float32(renderTexture.Texture.Height))
		renderDest = rl.NewRectangle(0, 0,renderSource.Width*RenderScale,renderSource.Height*RenderScale)
	)

	for !rl.WindowShouldClose() {
		// Update
		player.Update()
		if rl.IsKeyPressed(rl.KeyF) {
			drawTestText = !drawTestText
		}
		if rl.IsKeyPressed(rl.KeyG) {
			drawTestImg = !drawTestImg
		}
		if rl.IsKeyPressed(rl.KeyR) {
			textIncrement = 0
		}

		// Draw
		rl.BeginTextureMode(renderTexture)
			rl.ClearBackground(rl.DarkGray)
			if drawTestImg {
				rl.DrawTextureEx(screenshot, rl.Vector2Zero(), 0, 0.5, rl.White)
			}
			player.Draw()
			rl.DrawTexture(collisionBlockImg, collisionBlock.BBox.ToInt32().X, collisionBlock.BBox.ToInt32().Y, rl.White)
			// draw text
			if drawTestText {
				var strSlice = TestString[:textIncrement + 1]
				rl.DrawTextEx(mono, strSlice, rl.NewVector2(TextboxStartX, TextboxStartY), TextSize, 0, rl.White)
				if textIncrement < len(TestString) - 1 {
					switch strSlice[textIncrement] {
						case ' ':
						case '*':
						case '\n':
							break
						default:
							rl.PlaySound(textSound)
					}
					textIncrement++
				}
			}
		rl.EndTextureMode()
		rl.BeginDrawing()
			rl.DrawTexturePro(renderTexture.Texture, renderSource, renderDest, rl.Vector2Zero(), 0, rl.White)
		rl.EndDrawing()
	}
}
