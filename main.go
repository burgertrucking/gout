package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(640, 480, "ut thing")
	defer rl.CloseWindow()

	rl.SetTargetFPS(30)

	const MoveSpeed = 6
	const PlayerSpriteWidth = 20
	const PlayerSpriteHeight = 31
	type Player struct {
		Sprite rl.Texture2D
		Pos rl.Vector2
	}
	player := Player{
		Sprite: rl.LoadTexture("./img/colever.png"),
		Pos: rl.Vector2{X: 10, Y: 10},
	}

	for !rl.WindowShouldClose() {
		// Update
		if rl.IsKeyDown(rl.KeyUp) {
			player.Pos.Y -= MoveSpeed
		}
		if rl.IsKeyDown(rl.KeyDown) {
			player.Pos.Y += MoveSpeed
		}
		if rl.IsKeyDown(rl.KeyLeft) {
			player.Pos.X -= MoveSpeed
		}
		if rl.IsKeyDown(rl.KeyRight) {
			player.Pos.X += MoveSpeed
		}

		// Draw
		rl.BeginDrawing()
			rl.ClearBackground(rl.DarkGray)
			rl.DrawTexturePro(
				player.Sprite,
				rl.Rectangle{
					X: 0,
					Y: 0,
					Width: PlayerSpriteWidth,
					Height: PlayerSpriteHeight,
				},
				rl.Rectangle{
					X: player.Pos.X,
					Y: player.Pos.Y,
					Width: PlayerSpriteWidth*2,
					Height: PlayerSpriteHeight*2,
				},
				rl.Vector2{
					X: PlayerSpriteWidth/2,
					Y: PlayerSpriteHeight/2,
				},
				0,
				rl.White,
			)
			//rl.DrawTextureEx(player.Sprite, player.Pos, 0, 2, rl.White)
		rl.EndDrawing()
	}
}
