package textbox

import (
	"gout/game/globals"
	"gout/game/input"
	"gout/game/textmsg"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// TEMP globals used in other packages
var (
	MyTextbox TextBox
	Font rl.Font
	FontMono rl.Font
	TextSound rl.Sound
	TextBoxTexture rl.Texture2D // TODO: boxes have variable sizes in original for eg. menus, implement this
)

const (
	TextSize = 16
	TextStartX = 30
	TextStartY = 170
	// TODO: implement other textbox positions
	TextBoxX = 16
	TextBoxY = 160
)


type TextBox struct {
	msgIndex textmsg.MsgId
	nextMsgIndex textmsg.MsgId
	charsDrawn int
	strLen int
	isPrinting bool
}

func (t *TextBox) Update() {
	if t.isPrinting {
		if t.charsDrawn == t.strLen && input.CheckInput(input.KeyAccept, false) {
			if t.nextMsgIndex >= 0 {
				t.msgIndex = t.nextMsgIndex
				t.nextMsgIndex = textmsg.Msgs.NextMsg[t.msgIndex] // HACK
				t.charsDrawn = 0
				t.strLen = len(textmsg.Msgs.Msgs[t.msgIndex]) - 1
			} else {
				globals.PlayerIsCutscene = false // TEMP way to set player interact value
				t.endPrinting()
			}
		} else if input.CheckInput(input.KeyCancel, false) {
			t.charsDrawn = t.strLen
		}
	}
	// TODO: implement text skipping by pressing menu
}

func (t *TextBox) Draw() {
	if t.isPrinting {
		rl.DrawTexturePro(TextBoxTexture,
			rl.NewRectangle(0, 0, float32(TextBoxTexture.Width), float32(TextBoxTexture.Height)),
			rl.NewRectangle(TextBoxX, TextBoxY, float32(TextBoxTexture.Width), float32(TextBoxTexture.Height)),
			rl.Vector2Zero(), 0, rl.White,
		)
		var strSlice = textmsg.Msgs.Msgs[t.msgIndex][:t.charsDrawn + 1]
		rl.DrawTextEx(FontMono, strSlice, rl.NewVector2(TextStartX, TextStartY), TextSize, 0, rl.White)
		if t.charsDrawn < t.strLen {
			switch strSlice[t.charsDrawn] {
				case ' ':
				case '*':
				case '\n':
					break
				default:
					rl.PlaySound(TextSound)
			}
			t.charsDrawn++
		}
	}
}

func (t *TextBox) BeginPrinting(index textmsg.MsgId) {
	if t.isPrinting {
		rl.TraceLog(rl.LogWarning, "textbox.BeginPrinting: Attempted to begin printing while textbox is already open, returning early")
		return
	}
	if index >= textmsg.Msgs.Len {
		rl.TraceLog(rl.LogWarning, "textbox.BeginPrinting: Invalid message ID (out of bounds), returning early")
		return
	}
	t.isPrinting = true
	t.msgIndex = index
	t.nextMsgIndex = textmsg.Msgs.NextMsg[index]
	t.strLen = len(textmsg.Msgs.Msgs[index]) - 1 // HACK: theres gotta be a better way of getting this
}

func (t *TextBox) endPrinting() {
	t.isPrinting = false
	t.charsDrawn = 0
}
