package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	MoveSpeed = 3 // NOTE: There's movement acceleration, on the first frame of movement it's 2
	PlayerSpriteWidth = 20
	PlayerSpriteHeight = 31
)

type Player struct {
	Texture rl.Texture2D
	BBox rl.Rectangle
	Pos rl.Vector2
}

func (p *Player) Update() {
	var inputVec rl.Vector2
	// not sure if movement works exactly like UT, don't have n-key rollover keyboard to test atm
	if rl.IsKeyDown(rl.KeyUp) {
		inputVec.Y -= 1
	} else if rl.IsKeyDown(rl.KeyDown) {
		inputVec.Y += 1
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		inputVec.X -= 1
	} else if rl.IsKeyDown(rl.KeyRight) {
		inputVec.X += 1
	}

	moveVec := rl.Vector2Scale(inputVec, MoveSpeed)
	newPos := rl.Vector2Add(p.Pos, moveVec)
	// FIXME: idk about bbox duplication here, make collision code better instead
	newBBoxX := rl.NewRectangle(newPos.X, p.Pos.Y + 18, 20, 14)
	newBBoxY := rl.NewRectangle(p.Pos.X, newPos.Y + 18, 20, 14)
	for i := range len(collisionBlocks) {
		if collisionBlocks[i].CheckCollision(newBBoxX) {
			newPos.X = p.Pos.X
		}
		if collisionBlocks[i].CheckCollision(newBBoxY) {
			newPos.Y = p.Pos.Y
		}
	}
	p.Pos = newPos
	p.BBox = rl.NewRectangle(p.Pos.X, p.Pos.Y + 18, 20, 14) // TEMP: width/height are constant, maybe set in init

	// STUB for other keys
	if rl.IsKeyPressed(rl.KeyZ) || rl.IsKeyPressed(rl.KeyEnter) {
		rl.TraceLog(rl.LogDebug, "player pressed interact")
	}
	if rl.IsKeyPressed(rl.KeyX) || rl.IsKeyPressed(rl.KeyRightShift) || rl.IsKeyPressed(rl.KeyLeftShift) {
		rl.TraceLog(rl.LogDebug, "player pressed back")
	}
	if rl.IsKeyPressed(rl.KeyC) || rl.IsKeyPressed(rl.KeyRightControl) || rl.IsKeyPressed(rl.KeyLeftControl) {
		rl.TraceLog(rl.LogDebug, "player pressed menu")
	}

	// TEMP debug
	if rl.IsKeyPressed(rl.KeyP) {
		rl.TraceLog(rl.LogDebug, "player position %.3f, %.3f", p.Pos.X, p.Pos.Y)
	}
}

func (p *Player) Draw() {
	rl.DrawTexturePro(
		p.Texture,
		rl.NewRectangle(0, 0, PlayerSpriteWidth, PlayerSpriteHeight),
		rl.NewRectangle(p.Pos.X, p.Pos.Y, PlayerSpriteWidth, PlayerSpriteHeight),
		rl.Vector2Zero(),
		0,
		rl.White,
	)

	// TEMP: draw bbox, dependent on global declared in main.go
	if drawCollisionHitboxes {
		rl.DrawRectangleLinesEx(p.BBox, 1, rl.Green)
	}
}
