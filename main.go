package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(640, 480, "ut thing")
	defer rl.CloseWindow()

	rl.SetTargetFPS(30)

	var x, y int32
	const MoveSpeed = 5

	for !rl.WindowShouldClose() {
		// Update
		if rl.IsKeyDown(rl.KeyUp) {
			y -= MoveSpeed
		}
		if rl.IsKeyDown(rl.KeyDown) {
			y += MoveSpeed
		}
		if rl.IsKeyDown(rl.KeyLeft) {
			x -= MoveSpeed
		}
		if rl.IsKeyDown(rl.KeyRight) {
			x += MoveSpeed
		}

		// Draw
		rl.BeginDrawing()
			rl.ClearBackground(rl.DarkGray)
			rl.DrawText("Congrats! You created your first window!", x, y, 20, rl.RayWhite)
		rl.EndDrawing()
	}
}
