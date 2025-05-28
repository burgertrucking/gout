package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// HACK: lmao globals go brr
var (
	collisionBlocks []TerrainSolid
	interactables []Interactable
	msgs []string // NOTE: this could use a helper method to add a string and return its id, maybe make this a module (or make this a class declared in a room module)
	drawCollisionHitboxes = false
	drawTestText = false
	textIncrement = 0
)
const (
	ResX = 320
	ResY = 240
)

type Actor interface {
	Update()
	Draw()
}

func main() {
	const (
		TargetFps = 30
		TextSize = 16
		DefaultRenderScale = 2
		TextStartX = 30
		TextStartY = 170
		TextBoxX = 16
		TextBoxY = 160
		CollTestX = 100
		CollTestY = 120
	)

	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetConfigFlags(rl.FlagWindowResizable)

	rl.InitWindow(ResX*DefaultRenderScale, ResY*DefaultRenderScale, "ut thing")
	defer rl.CloseWindow()
	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	rl.SetTargetFPS(TargetFps)

	// Data
	const TestString = "* Only the fearless may proceed.\n* Brave ones, foolish ones.\n* Both walk not the middle road."
	msgs = append(msgs, TestString)
	const TestStringId MsgId = 0

	// Entities
	var player Actor = &Player{
		Texture: rl.LoadTexture("./img/colever.png"),
		Pos: rl.NewVector2(CollTestX, CollTestY),
	}
	addCollisionBlocks()
	addInteractables(TestStringId)

	// Resources
	var (
		font = rl.LoadFont("./fnt/DTM-Sans.otf")
		mono = rl.LoadFont("./fnt/DTM-Mono.otf")
		screenshot = rl.LoadTexture("./img/collisiontest-clean.png")
		border = rl.LoadTexture("./img/utborder.png")
		textSound = rl.LoadSound("./snd/snd_text1.wav")
		textBox = rl.LoadTexture("./img/textbox.png")
		collisionBlockImg = rl.LoadTexture("./img/solidsmall.png") // TEMP
		interactableBlockImg = rl.LoadTexture("./img/interactable.png")
	)
	_ = font // TEMP

	// Variables and Structures
	var (
		drawTestImg = true
		drawBorders = false
		renderTexture = rl.LoadRenderTexture(ResX, ResY)
		renderSource = rl.NewRectangle(0, 0, float32(renderTexture.Texture.Width), -float32(renderTexture.Texture.Height))
		renderDest = rl.NewRectangle(0, 0, float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight()))
	)

	for !rl.WindowShouldClose() {
		// Update
		player.Update()
		if rl.IsKeyPressed(rl.KeyG) {
			drawTestImg = !drawTestImg
		}
		if rl.IsKeyPressed(rl.KeyV) {
			drawCollisionHitboxes = !drawCollisionHitboxes
		}
		if rl.IsKeyPressed(rl.KeyB) {
			// TODO make this change instantaneous (fullscreen resolution detecting is finicky, so need to workaround)
			drawBorders = !drawBorders
			rl.TraceLog(rl.LogDebug, "drawborders: %t", drawBorders)
		}
		if rl.IsKeyPressed(rl.KeyF4) {
			var (
				width = rl.GetMonitorWidth(rl.GetCurrentMonitor())
				height = rl.GetMonitorHeight(rl.GetCurrentMonitor())
			)
			rl.TraceLog(rl.LogDebug, "f4 pressed, monitor res %d x %d", width, height)
			rl.ToggleFullscreen()
			renderDest = calcRenderDest(width, height, drawBorders)
		} else if rl.IsWindowResized() && !rl.IsWindowFullscreen() {
			var (
				width = rl.GetScreenWidth()
				height = rl.GetScreenHeight()
			)
			rl.TraceLog(rl.LogDebug, "screen resized, window res %d x %d", width, height)
			renderDest = calcRenderDest(width, height, drawBorders)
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
				for i := range len(interactables) {
					rl.DrawTexturePro(
						interactableBlockImg,
						rl.NewRectangle(0, 0, TileSize, TileSize),
						interactables[i].BBox,
						rl.Vector2Zero(),
						0,
						rl.ColorAlpha(rl.White, 0.8),
					)
				}
			}
			player.Draw()
			// NOTE: move this out into a textbox object at some point
			if drawTestText {
				rl.DrawTexturePro(textBox,
					rl.NewRectangle(0, 0, float32(textBox.Width), float32(textBox.Height)),
					rl.NewRectangle(TextBoxX, TextBoxY, float32(textBox.Width), float32(textBox.Height)),
					rl.Vector2Zero(), 0, rl.White,
				)
				var strSlice = msgs[TestStringId][:textIncrement + 1]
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
			if drawBorders {
				rl.DrawTexturePro(border,
					rl.NewRectangle(0, 0, float32(border.Width), float32(border.Height)),
					rl.NewRectangle(0, 0, float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), // TEMP messes up upon setting fullscreen
					rl.Vector2Zero(), 0, rl.White,
				)
			} else {
				rl.ClearBackground(rl.Black)
			}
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

// HACK same here
func addInteractables(id MsgId) {
	interactables = append(interactables, Interactable{
		BBox: rl.NewRectangle(145, 125, 30, 30),
		Msg: id,
		IsSolid: true,
	})
}

func calcRenderDest(width int, height int, nearest bool) rl.Rectangle {
	var (
		renderWidth float32
		renderHeight float32
		widthPadding float32
		heightPadding float32
		widthf = float32(width)
		heightf = float32(height)
		isLandscape = float32(width) >= float32(height)*4.0/3.0
	)

	if !nearest {
		if isLandscape {
			renderHeight = heightf
			renderWidth = 4.0/3.0*renderHeight
		} else {
			renderWidth = widthf
			renderHeight = 3.0/4.0*renderWidth
		}
	} else {
		var scale int
		if isLandscape {
			scale = height / ResY
		} else {
			scale = height / ResX
		}
		renderWidth = float32(ResX*scale)
		renderHeight = float32(ResY*scale)
	}
	widthPadding = float32((width - int(renderWidth))/2)
	heightPadding = float32((height - int(renderHeight))/2)

	rl.TraceLog(rl.LogDebug, "render res: %.0f x %.0f", renderWidth, renderHeight)

	return rl.NewRectangle(float32(widthPadding), float32(heightPadding), float32(renderWidth), float32(renderHeight))
}
