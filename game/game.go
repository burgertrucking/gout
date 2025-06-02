package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"gout/game/globals"
	"gout/game/player"
	"gout/game/terrain"
	"gout/game/textmsg"
	"gout/game/textbox"
)

const (
	resX = 320
	resY = 240
)

type Actor interface {
	Update()
	Draw()
}

func Run() {
	const (
		TargetFps = 30
		DefaultRenderScale = 2
		CollTestX = 100
		CollTestY = 120
	)

	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetConfigFlags(rl.FlagWindowResizable)

	rl.InitWindow(resX*DefaultRenderScale, resY*DefaultRenderScale, "ut thing")
	defer rl.CloseWindow()
	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	rl.SetTargetFPS(TargetFps)

	// Data
	const MsgA1 = "* Only the fearless may proceed.\n* Brave ones, foolish ones.\n* Both walk not the middle road."
	const MsgA2 = "* oh... wait... i don't normally\n  sound anything like that...\n* umm..."
	const MsgA3 = "* sorry... i'll be quiet now"
	const MsgB1 = "* oh... am i in the way?"
	const MsgB2 = "* sorry... i've fallen and i\n  can't get up...\n* can you find a way around?"
	const MsgC = "* i heard the corner collision\n  is kinda bad... maybe try that"
	textmsg.MsgIdA = textmsg.Msgs.AddMessage(MsgA1, false)
	textmsg.Msgs.AddMessage(MsgA2, false)
	textmsg.Msgs.AddMessage(MsgA3, true)
	textmsg.MsgIdB = textmsg.Msgs.AddMessage(MsgB1, false)
	textmsg.Msgs.AddMessage(MsgB2, true)
	textmsg.MsgIdC = textmsg.Msgs.AddMessage(MsgC, true)

	// Entities
	player.MyPlayer = player.Player{
		Texture: rl.LoadTexture("./img/colever.png"),
		Pos: rl.NewVector2(CollTestX, CollTestY),
	} 
	addCollisionBlocks()
	addInteractables(textmsg.MsgIdA, textmsg.MsgIdB, textmsg.MsgIdC)

	// Resources
	var (
		screenshot = rl.LoadTexture("./img/collisiontest-clean.png")
		border = rl.LoadTexture("./img/utborder.png")
		collisionBlockImg = rl.LoadTexture("./img/solidsmall.png") // TEMP
		interactableBlockImg = rl.LoadTexture("./img/interactable.png")
	)
	textbox.Font = rl.LoadFont("./fnt/DTM-Sans.otf")
	textbox.FontMono = rl.LoadFont("./fnt/DTM-Mono.otf")
	textbox.TextSound = rl.LoadSound("./snd/snd_text1.wav")
	textbox.TextBoxTexture = rl.LoadTexture("./img/textbox.png")

	// Variables and Structures
	var (
		drawTestImg = true
		drawBorders = false
		renderTexture = rl.LoadRenderTexture(resX, resY)
		renderSource = rl.NewRectangle(0, 0, float32(renderTexture.Texture.Width), -float32(renderTexture.Texture.Height))
		renderDest = rl.NewRectangle(0, 0, float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight()))
	)

	for !rl.WindowShouldClose() {
		// Update
		player.MyPlayer.Update()
		textbox.MyTextbox.Update()
		if rl.IsKeyPressed(rl.KeyG) {
			drawTestImg = !drawTestImg
		}
		if rl.IsKeyPressed(rl.KeyV) {
			globals.DrawCollisionHitboxes = !globals.DrawCollisionHitboxes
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
			if globals.DrawCollisionHitboxes {
				for i := 0; i < len(terrain.CollisionBlocks); i++ {
					rl.DrawTexturePro(
						collisionBlockImg,
						rl.NewRectangle(0, 0, terrain.TileSize, terrain.TileSize),
						terrain.CollisionBlocks[i].BBox,
						rl.Vector2Zero(),
						0,
						rl.White,
					)
				}
				for i := 0; i < len(terrain.Interactables); i++ {
					rl.DrawTexturePro(
						interactableBlockImg,
						rl.NewRectangle(0, 0, terrain.TileSize, terrain.TileSize),
						terrain.Interactables[i].BBox,
						rl.Vector2Zero(),
						0,
						rl.ColorAlpha(rl.White, 0.8),
					)
				}
			}
			player.MyPlayer.Draw()
			textbox.MyTextbox.Draw()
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
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(40, 180, terrain.TileSize, terrain.TileSize),
		// Type: SolidType(Single),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(20, 160, 2*terrain.TileSize, terrain.TileSize),
		// Type: SolidType(Double),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(20, 100, 2*terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(40, 80, terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(40, 80, terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(140, 80, terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(160, 80, terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(140, 100, 2*terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(140, 160, 2*terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(140, 180, terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(160, 180, terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(260, 80, terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(260, 100, 2*terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(260, 160, 2*terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(260, 180, terrain.TileSize, terrain.TileSize),
	})
	// these are room-wide blocks in the original, instead replaced with effective length
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(60, 60, 10*terrain.TileSize, terrain.TileSize),
	})
	terrain.CollisionBlocks = append(terrain.CollisionBlocks, terrain.TerrainSolid{
		BBox: rl.NewRectangle(60, 200, 10*terrain.TileSize, terrain.TileSize),
	})
}

// HACK same here
func addInteractables(id ...textmsg.MsgId) {
	terrain.Interactables = append(terrain.Interactables, terrain.Interactable{
		BBox: rl.NewRectangle(145, 125, 30, 30),
		Msgs: id,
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
			scale = height / resY
		} else {
			scale = height / resX
		}
		renderWidth = float32(resX*scale)
		renderHeight = float32(resY*scale)
	}
	widthPadding = float32((width - int(renderWidth))/2)
	heightPadding = float32((height - int(renderHeight))/2)

	rl.TraceLog(rl.LogDebug, "render res: %.0f x %.0f", renderWidth, renderHeight)

	return rl.NewRectangle(float32(widthPadding), float32(heightPadding), float32(renderWidth), float32(renderHeight))
}
