package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	StillMoveSpeed = 2 // speed when moving from a standstill (ie. acceleration from zero)
	MoveSpeed = 3
	PlayerSpriteWidth = 20
	PlayerSpriteHeight = 31
	PlayerBBoxHeight = 14
	PlayerBBoxYOffset = 18
)

type Player struct {
	Texture rl.Texture2D
	BBox rl.Rectangle
	Pos rl.Vector2
	Vel rl.Vector2 // NOTE: may not be needed?
}

func (p *Player) Update() {
	p.Pos = p.move(p.getInput())
	p.BBox = rl.NewRectangle(p.Pos.X, p.Pos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight) // TEMP: width/height are constant, maybe set in init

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

func (p *Player) getInput() rl.Vector2 {
	// not sure if movement works exactly like UT, don't have n-key rollover keyboard to test atm
	var inputVec rl.Vector2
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

	return inputVec
}

func (p *Player) move(inputVec rl.Vector2) rl.Vector2 {
	// TODO: add running
	var speed float32
	switch p.Vel {
		case rl.Vector2Zero():
			speed = StillMoveSpeed
		default:
			speed = MoveSpeed
	}
	p.Vel = rl.Vector2Scale(inputVec, speed)
	newPos := rl.Vector2Add(p.Pos, p.Vel)
	// FIXME: idk about bbox duplication here, make collision code better instead
	newBBoxX := rl.NewRectangle(newPos.X, p.Pos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	newBBoxY := rl.NewRectangle(p.Pos.X, newPos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	for i := range len(collisionBlocks) {
		if collisionBlocks[i].CheckCollision(newBBoxX) {
			switch inputVec.X {
				case -1:
					newPos.X = collisionBlocks[i].BBox.X + collisionBlocks[i].BBox.Width
				case 1:
					newPos.X = collisionBlocks[i].BBox.X - p.BBox.Width
			}
			// newPos.X = p.Pos.X
		}
		if collisionBlocks[i].CheckCollision(newBBoxY) {
			switch inputVec.Y {
				case -1:
					newPos.Y = collisionBlocks[i].BBox.Y + collisionBlocks[i].BBox.Height - PlayerBBoxYOffset
				case 1:
					newPos.Y = collisionBlocks[i].BBox.Y - p.BBox.Height - PlayerBBoxYOffset
			}
			// newPos.Y = p.Pos.Y
		}
		// FIXME: diagonal collisions into corners gets you stuck on the walls (and you look very jittery)
		// sometimes moving after a weird diagonal collision miss moves you within the walls too
	}
	return newPos
}
