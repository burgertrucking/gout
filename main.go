package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// HACK: lmao globals go brr
var (
	collisionBlocks []TerrainSolid
	drawCollisionHitboxes = false
	renderWidth = float32(rl.GetScreenWidth())
	renderHeight = float32(rl.GetScreenHeight())
	renderDest = rl.NewRectangle(0, 0, renderWidth, renderHeight)
)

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
		TextStartX = 30
		TextStartY = 170
		TextBoxX = 16
		TextBoxY = 160
		CollTestX = 100
		CollTestY = 120
	)

	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetConfigFlags(rl.FlagWindowResizable)

	rl.InitWindow(ResX*RenderScale, ResY*RenderScale, "ut thing")
	calcRenderDest(ResX*RenderScale, ResY*RenderScale)
	defer rl.CloseWindow()
	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	rl.SetTargetFPS(TargetFps)

	// Entities
	var player Actor = &Player{
		Texture: rl.LoadTexture("./img/colever.png"),
		Pos: rl.NewVector2(CollTestX, CollTestY),
	}
	addCollisionBlocks()

	// Resources
	var (
		font = rl.LoadFont("./fnt/DTM-Sans.otf")
		mono = rl.LoadFont("./fnt/DTM-Mono.otf")
		screenshot = rl.LoadTexture("./img/collisiontest-clean.png")
		textSound = rl.LoadSound("./snd/snd_text1.wav")
		textBox = rl.LoadTexture("./img/textbox.png")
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
		if rl.IsKeyPressed(rl.KeyV) {
			drawCollisionHitboxes = !drawCollisionHitboxes
		}
		if rl.IsKeyPressed(rl.KeyF4) {
			var (
				width = rl.GetMonitorWidth(rl.GetCurrentMonitor())
				height = rl.GetMonitorHeight(rl.GetCurrentMonitor())
			)
			rl.TraceLog(rl.LogDebug, "f4 pressed, monitor res %d x %d", width, height)
			rl.ToggleFullscreen()
			calcRenderDest(width, height)
		} else if rl.IsWindowResized() && !rl.IsWindowFullscreen() {
			var (
				width = rl.GetScreenWidth()
				height = rl.GetScreenHeight()
			)
			rl.TraceLog(rl.LogDebug, "screen resized, window res %d x %d", width, height)
			calcRenderDest(rl.GetScreenWidth(), rl.GetScreenHeight())
		}

		// Draw
		rl.BeginTextureMode(renderTexture)
			rl.ClearBackground(rl.DarkGray)
			if drawTestImg {
				rl.DrawTexture(screenshot, 0, 0, rl.White)
			}
			if drawCollisionHitboxes {
				for i := range len(collisionBlocks) {
					rl.DrawTexturePro(
						collisionBlockImg,
						rl.NewRectangle(0, 0, TileSize, TileSize),
						collisionBlocks[i].BBox,
						rl.Vector2Zero(),
						0,
						rl.White,
					)
				}
			}
			player.Draw()
			if drawTestText {
				rl.DrawTexturePro(textBox,
					rl.NewRectangle(0, 0, float32(textBox.Width), float32(textBox.Height)),
					rl.NewRectangle(TextBoxX, TextBoxY, float32(textBox.Width), float32(textBox.Height)),
					rl.Vector2Zero(), 0, rl.White,
				)
				var strSlice = TestString[:textIncrement + 1]
				rl.DrawTextEx(mono, strSlice, rl.NewVector2(TextStartX, TextStartY), TextSize, 0, rl.White)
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
			rl.ClearBackground(rl.Black) // TODO add borders
			rl.DrawTexturePro(renderTexture.Texture, renderSource, renderDest, rl.Vector2Zero(), 0, rl.White)
		rl.EndDrawing()
	}
}

// HACK: declaring collision blocks individually is kinda bad, and so is setting the sizes individually (type doesnt do anything)
func addCollisionBlocks() {
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(40, 180, TileSize, TileSize),
		// Type: SolidType(Single),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(20, 160, 2*TileSize, TileSize),
		// Type: SolidType(Double),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(20, 100, 2*TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(40, 80, TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(40, 80, TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(140, 80, TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(160, 80, TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(140, 100, 2*TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(140, 160, 2*TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(140, 180, TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(160, 180, TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(260, 80, TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(260, 100, 2*TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(260, 160, 2*TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(260, 180, TileSize, TileSize),
	})
	// these are room-wide blocks in the original, instead replaced with effective length
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(60, 60, 10*TileSize, TileSize),
	})
	collisionBlocks = append(collisionBlocks, TerrainSolid{
		BBox: rl.NewRectangle(60, 200, 10*TileSize, TileSize),
	})
}

func calcRenderDest(width int, height int) {
	var (
		widthPadding float32
		heightPadding float32
		widthf = float32(width)
		heightf = float32(height)
	)

	if widthf >= heightf*4.0/3.0 {
		renderHeight = heightf
		renderWidth = 4.0/3.0*renderHeight
	} else {
		renderWidth = widthf
		renderHeight = 3.0/4.0*renderWidth
	}
	widthPadding = (widthf - renderWidth) / 2
	heightPadding = (heightf - renderHeight) / 2

	rl.TraceLog(rl.LogDebug, "render res: %.0f x %.0f", renderWidth, renderHeight)

	renderDest = rl.NewRectangle(widthPadding, heightPadding, renderWidth, renderHeight)
}
