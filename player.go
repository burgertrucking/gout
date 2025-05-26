package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	StillMoveSpeed = 2 // speed when moving from a standstill (ie. acceleration from zero)
	MoveSpeed = 3
	RunSpeed = 5
	PlayerSpriteWidth = 20
	PlayerSpriteHeight = 31 // FIXME this is just for rendering, "actual" player height is 30
	PlayerBBoxHeight = 14
	PlayerBBoxYOffset = 18 - 1 // TEMP the -1 is because the sprite height is different than the original game
	PlayerWalkFPS = 5
	PlayerRunFPS = 7 // TEMP need to add run animations
)

type Direction int
const (
	Down Direction = iota
	Up
	Left
	Right
)

type PlayerInput struct {
	Dir rl.Vector2
	InteractHeld bool
	CancelHeld bool
	MenuHeld bool
}

type Player struct {
	Texture rl.Texture2D
	BBox rl.Rectangle
	Pos rl.Vector2
	Vel rl.Vector2 // NOTE: may not be needed?
	Facing Direction
	AnimFrame int
	FrameCount int
	IsInteracting bool
}

func (p *Player) Update() {
	input := p.getInput()
	if !p.IsInteracting {
		p.Pos = p.move(input)
		p.BBox = rl.NewRectangle(p.Pos.X, p.Pos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	}
	p.interact(input)

	// TEMP debug
	if rl.IsKeyPressed(rl.KeyP) {
		rl.TraceLog(rl.LogDebug, "player position %.3f, %.3f", p.Pos.X, p.Pos.Y)
	}
}

func (p *Player) Draw() {
	// TODO handle animations
	rl.DrawTexturePro(
		p.Texture,
		rl.NewRectangle(
			float32(p.AnimFrame)*PlayerSpriteWidth, float32(p.Facing)*PlayerSpriteHeight,
			PlayerSpriteWidth, PlayerSpriteHeight,
		),
		rl.NewRectangle(p.Pos.X, p.Pos.Y, PlayerSpriteWidth, PlayerSpriteHeight),
		rl.Vector2Zero(),
		0,
		rl.White,
	)

	// TEMP: draw bbox, dependent on global declared in main.go
	if drawCollisionHitboxes {
		rl.DrawRectangleLinesEx(p.BBox, 1, rl.Green)
		// STUB: box for checking interactables, doesnt do anything yet
		var (
			posX float32
			posY float32
		)
		// TEMP: there's probably a cleaner way to calculate this than hardcoding cases like this
		switch p.Facing {
			case Up:
				posX = p.Pos.X
				posY = p.Pos.Y + PlayerBBoxYOffset - PlayerBBoxHeight
			case Down:
				posX = p.Pos.X
				posY = p.Pos.Y + PlayerSpriteHeight
			case Left:
				posX = p.Pos.X - PlayerSpriteWidth
				posY = p.Pos.Y + PlayerBBoxYOffset
			case Right:
				posX = p.Pos.X + PlayerSpriteWidth
				posY = p.Pos.Y + PlayerBBoxYOffset
		}
		interactRect := rl.NewRectangle(
			posX,
			posY,
			PlayerSpriteWidth,
			PlayerBBoxHeight,
		)
		rl.DrawRectangleLinesEx(interactRect, 1, rl.SkyBlue)
	}
}

func (p *Player) getInput() PlayerInput {
	var input PlayerInput

	// not sure if movement works exactly like UT, don't have n-key rollover keyboard to test atm
	if rl.IsKeyDown(rl.KeyUp) {
		input.Dir.Y -= 1
	} else if rl.IsKeyDown(rl.KeyDown) {
		input.Dir.Y += 1
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		input.Dir.X -= 1
	} else if rl.IsKeyDown(rl.KeyRight) {
		input.Dir.X += 1
	}

	// FIXME holding c and x at the same time lets you stutterstep, likely need to use iskeypressed instead of down in some cases
	if rl.IsKeyDown(rl.KeyZ) || rl.IsKeyDown(rl.KeyEnter) {
		input.InteractHeld = true
	}
	if rl.IsKeyDown(rl.KeyX) || rl.IsKeyDown(rl.KeyRightShift) || rl.IsKeyDown(rl.KeyLeftShift) {
		input.CancelHeld = true
	}
	if rl.IsKeyDown(rl.KeyC) || rl.IsKeyDown(rl.KeyRightControl) || rl.IsKeyDown(rl.KeyLeftControl) {
		input.MenuHeld = true
	}

	return input
}

func (p *Player) move(input PlayerInput) rl.Vector2 {
	// TODO: add running
	var (
		speed float32
		isRunning bool
		fps int
	)
	if p.Vel == rl.Vector2Zero() {
		speed = StillMoveSpeed
	} else if input.CancelHeld {
		speed = RunSpeed
		isRunning = true
	} else {
		speed = MoveSpeed
	}
	// TEMP this is not how the original handles facing directions
	if input.Dir.Y > 0 {
		p.Facing = Down
	} else if input.Dir.Y < 0 {
		p.Facing = Up
	} else if input.Dir.X < 0 {
		p.Facing = Left
	} else if input.Dir.X > 0 {
		p.Facing = Right
	}

	// NOTE may want to make animations its own function, or even its own module
	if isRunning {
		fps = PlayerRunFPS
	} else {
		fps = PlayerWalkFPS
	}

	p.Vel = rl.Vector2Scale(input.Dir, speed)
	newPos := rl.Vector2Add(p.Pos, p.Vel)
	// FIXME: idk about bbox duplication here, make collision code better instead
	newBBoxX := rl.NewRectangle(newPos.X, p.Pos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	newBBoxY := rl.NewRectangle(p.Pos.X, newPos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	for i := range len(collisionBlocks) {
		if collisionBlocks[i].CheckCollision(newBBoxX) {
			switch input.Dir.X {
				case -1:
					newPos.X = collisionBlocks[i].BBox.X + collisionBlocks[i].BBox.Width
				case 1:
					newPos.X = collisionBlocks[i].BBox.X - p.BBox.Width
			}
			// NOTE: original game seems to actually use the below
			// newPos.X = p.Pos.X
		}
		if collisionBlocks[i].CheckCollision(newBBoxY) {
			switch input.Dir.Y {
				case -1:
					newPos.Y = collisionBlocks[i].BBox.Y + collisionBlocks[i].BBox.Height - PlayerBBoxYOffset
				case 1:
					newPos.Y = collisionBlocks[i].BBox.Y - p.BBox.Height - PlayerBBoxYOffset
			}
			// NOTE: original game seems to actually use the below
			// newPos.Y = p.Pos.Y
		}
		// FIXME: diagonal collisions into corners gets you stuck on the walls (and you look very jittery)
		// sometimes moving after a weird diagonal collision miss moves you within the walls too
	}

	if newPos != p.Pos {
		p.FrameCount++
		if p.FrameCount >= 30/fps {
			p.FrameCount = 0
			p.AnimFrame++
			if p.AnimFrame >= 4 {
				p.AnimFrame = 0
			}
		}
	} else {
		p.AnimFrame = 0
		p.FrameCount = 0
	}

	return newPos
}

func (p *Player) interact(input PlayerInput) {
	if !p.IsInteracting && input.MenuHeld {
		// STUB check if area in front is an interactable, if so then set player state to interacting
		p.IsInteracting = true
		p.AnimFrame = 0
		rl.TraceLog(rl.LogDebug, "player set to interact mode (press X to exit)")
	// STUB so you can exit interact state, this would normally open up the menu
	} else if p.IsInteracting && input.CancelHeld {
		p.IsInteracting = false
		rl.TraceLog(rl.LogDebug, "player unset interact mode (press C to re-enter)")
	}
}
