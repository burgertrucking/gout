package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const MoveSpeed = 6
const PlayerSpriteWidth = 20
const PlayerSpriteHeight = 31
type Player struct {
	Texture rl.Texture2D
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
		rl.TraceLog(rl.LogDebug, "player position %.0f, %.0f", p.Pos.X, p.Pos.Y)
	}
}

func (p *Player) Draw() {
	rl.DrawTexturePro(
		p.Texture,
		rl.Rectangle{
			X: 0,
			Y: 0,
			Width: PlayerSpriteWidth,
			Height: PlayerSpriteHeight,
		},
		rl.Rectangle{
			X: p.Pos.X,
			Y: p.Pos.Y,
			Width: PixelSpriteScale*PlayerSpriteWidth,
			Height: PixelSpriteScale*PlayerSpriteHeight,
		},
		rl.Vector2{
			X: PixelSpriteScale*PlayerSpriteWidth/2,
			Y: PixelSpriteScale*PlayerSpriteHeight/2,
		},
		0,
		rl.White,
	)
}
