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
	var moveVec rl.Vector2
	// not sure if movement works exactly like UT, don't have n-key rollover keyboard to test atm
	if rl.IsKeyDown(rl.KeyUp) {
		moveVec.Y -= MoveSpeed
	} else if rl.IsKeyDown(rl.KeyDown) {
		moveVec.Y += MoveSpeed
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		moveVec.X -= MoveSpeed
	} else if rl.IsKeyDown(rl.KeyRight) {
		moveVec.X += MoveSpeed
	}

	// TODO: check collisions
	p.Pos = rl.Vector2Add(p.Pos, moveVec)
	p.BBox = rl.NewRectangle(p.Pos.X - PlayerSpriteWidth/2, p.Pos.Y + 3, 20, 14) // TEMP: width/height are constant, maybe set in init. also idk why you add by 3 here tbh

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
		rl.NewVector2(PlayerSpriteWidth/2, PlayerSpriteHeight/2),
		0,
		rl.White,
	)

	// TEMP: draw bbox
	rl.DrawRectangleLinesEx(p.BBox, 1, rl.Green)
}
