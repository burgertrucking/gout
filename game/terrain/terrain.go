package terrain

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"gout/game/textmsg"
)

// TEMP globals used in other packages
var (
	CollisionBlocks []TerrainSolid
	Interactables []Interactable
)
const (
	TileSize = 20
)

type Terrain interface {
	CheckCollision(collider rl.Rectangle) bool
}

// enum for tile width multiplier
type TileWidth int
const (
	Single TileWidth = iota + 1
	Double
	Triple
)

// enum for solid type
type SolidType int
const (
	Square SolidType = iota
	Wide
	Long
)

type TerrainSolid struct {
	BBox rl.Rectangle
	Type SolidType // NOTE: currently unused
}

func (t *TerrainSolid) CheckCollision(collider rl.Rectangle) bool {
	// NOTE: may want to change this to return two different collisions, x and y (for eg. move and slide)
	return rl.CheckCollisionRecs(collider, t.BBox)
}

// enum for slope type
type SlopeType int
const (
	UpLeft SlopeType = iota
	UpRight
	DownLeft
	DownRight
)

type TerrainSlope struct {
	Pos rl.Vector2
	Type SlopeType
}

func (t *TerrainSlope) CheckCollision(collider rl.Rectangle) bool {
	// var point, p1, p2, p3 rl.Vector2
	// switch t.Type {
	// 	case UpLeft:
	// 		point = rl.NewVector2(collider.X, collider.Y)
	// 		p1 = t.Pos
	// 		p2 = rl.Vector2Add(t.Pos, rl.NewVector2(TileSize, 0))
	// 		p3 = rl.Vector2Add(t.Pos, rl.NewVector2(0, TileSize))
	// 	// STUB fill in later
	// 	case UpRight:
	// 		point = rl.NewVector2(collider.X + collider.Width, collider.Y)
	// 		p1 = t.Pos
	// 		p2 = rl.Vector2Add(t.Pos, rl.NewVector2(TileSize, 0))
	// 		p3 = rl.Vector2Add(t.Pos, rl.NewVector2(TileSize, TileSize))
	// 	case DownLeft:
	// 		point = rl.NewVector2(collider.X, collider.Y + collider.Height)
	// 		p1 = t.Pos
	// 		p2 = rl.Vector2Add(t.Pos, rl.NewVector2(TileSize, TileSize))
	// 		p3 = rl.Vector2Add(t.Pos, rl.NewVector2(0, TileSize))
	// 	case DownRight:
	// 		point = rl.NewVector2(collider.X + collider.Width, collider.Y + collider.Height)
	// 		p1 = rl.Vector2Add(t.Pos, rl.NewVector2(TileSize, 0))
	// 		p2 = rl.Vector2Add(t.Pos, rl.NewVector2(TileSize, TileSize))
	// 		p3 = rl.Vector2Add(t.Pos, rl.NewVector2(0, TileSize))
	// }
	// return rl.CheckCollisionPointTriangle(point, p1, p2, p3)

	// Idea: Check corresponding edges of collider box (eg UpLeft -> top side, left side of rect) and return collided bool + pt of collision
	return false // STUB
}

// NOTE: may not be a good idea to tie to terrain "module", maybe make its own module
// 		 (go through with that collider component idea sometime)
type Interactable struct {
	BBox rl.Rectangle
	Msgs []textmsg.MsgId // id of correponding interact message in room
	TimesInteracted int // show a different message if interacted with multiple times. NOTE: may be better implemented as a flag within the room
	IsSolid bool // some interactables can be walked through
}

func (i *Interactable) CheckCollision(collider rl.Rectangle) bool {
	// NOTE: may want to sort interactables via solid/non and have player do bounds checking rather than check the bool each time
	return rl.CheckCollisionRecs(collider, i.BBox) && i.IsSolid
}

func (i *Interactable) IncrementTimesInteracted() {
	if i.TimesInteracted < len(i.Msgs) - 1 {
		i.TimesInteracted++
		rl.TraceLog(rl.LogDebug, "Interactable.IncrementTimesInteracted: Increased to %d", i.TimesInteracted)
	} else {
		rl.TraceLog(rl.LogWarning, "Interactable.IncrementTimesInteracted: Tried to increase beyond max number of messages")
	}
}
