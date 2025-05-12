package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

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
		Sprite: rl.LoadTexture("./img/colever.png"),
		Pos: rl.Vector2{X: 10, Y: 10},
	}

	for !rl.WindowShouldClose() {
		// Update
		player.Update()

		// Draw
		rl.BeginDrawing()
			rl.ClearBackground(rl.DarkGray)
			player.Draw()
		rl.EndDrawing()
	}
}
