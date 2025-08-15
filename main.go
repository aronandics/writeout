package main

import (
	"fmt"
	"image/color"
	"os"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type State int8

const (
	StateBase State = iota
	StateWriteout
	StateInput
	StateAwaiting
)

type ActionType int8

const (
	ActionWriteout ActionType = iota
	ActionWriteOptions
	ActionWriteContinue
	ActionWriteInstant
	ActionInstantOptions
	ActionSetMusic
	ActionFadeOutMusic
	ActionFadeInMusic
	ActionSoundEffect
	ActionGotoEvent
	ActionSetLabel
	ActionSetPicture
	ActionSetBackground
	ActionFadeOutBackground
	ActionFadeInBackground
	ActionSetOption
	ActionSetFont
	ActionSetFontSize
	ActionSetColor
	ActionSetVariable
	ActionCheckVariable
	ActionUnsetVariable
	ActionAwait
	ActionSetWriteSound
)

type Action struct {
	action  ActionType
	content string
}

var state State
var ip int

var script []Action
var events map[string]int
var musics map[string]*rl.Music
var sounds map[string]*rl.Sound
var images map[string]*rl.Texture2D
var fonts map[string]*rl.Font
var variables map[string]bool
var options map[string]bool

var writeoutWait float64
var writeoutString string
var writeoutStart float64
var writeoutEnd int
var writeoutSound string
var writeoutKeymap map[rune]string
var writeoutX, writeoutY, writeoutW, writeoutH int32
var bgframeX, bgframeY, bgframeW, bgframeH int32
var music *rl.Music
var musicFadeStart float64
var musicFadeDir int
var label string
var picture *rl.Texture2D
var background *rl.Texture2D
var backgroundFadeStart float64
var backgroundFadeDir int
var font *rl.Font
var fontSize float32
var textColor color.RGBA
var lastInteraction float64
var awaitTime float64

func initialize(sw, sh int32) {
	events = make(map[string]int)
	musics = make(map[string]*rl.Music)
	sounds = make(map[string]*rl.Sound)
	images = make(map[string]*rl.Texture2D)
	fonts = make(map[string]*rl.Font)
	variables = make(map[string]bool)
	options = map[string]bool{
		"frame":        true,
		"labelframe":   true,
		"pictureframe": true,
		"framebg":      false,
		"center":       false,
	}
	writeoutWait = 0.035
	writeoutX = sw / 6
	writeoutY = sh * 3 / 4
	writeoutW = sw * 2 / 3
	writeoutH = sh/4 - 20
	bgframeX = writeoutX
	bgframeY = 20
	bgframeW = writeoutW
	bgframeH = bgframeW * sh / sw
	fontSize = 30
	textColor = rl.White
}

func checkOptionString(content string) {
	if !strings.ContainsRune(content, '|') ||
		strings.Count(content, "<") != strings.Count(content, "|") ||
		strings.Count(content, ">") != strings.Count(content, "|") {
		fmt.Println("error: bad option string")
		os.Exit(0)
	}
}

func parseFile(file string) {
	lines := strings.Split(file, "\n")
	script = make([]Action, 0, len(lines))
	events["start"] = 0
	for _, l := range lines {
		l = strings.Trim(l, " \t\v\r")
		if len(l) == 0 {
			continue
		}
		content := ""
		if len(l) > 1 {
			content = l[1:]
		}
		switch l[0] {
		case '\'':
			script = append(script, Action{ActionWriteout, content})
		case '"':
			checkOptionString(content)
			script = append(script, Action{ActionWriteOptions, content})
		case ',':
			script = append(script, Action{ActionWriteContinue, content})
		case '`':
			script = append(script, Action{ActionWriteInstant, content})
		case ';':
			checkOptionString(content)
			script = append(script, Action{ActionInstantOptions, content})
		case '~':
			if content != "" {
				_, loaded := musics[content]
				if !loaded {
					music := rl.LoadMusicStream(content)
					musics[content] = &music
				}
			}
			script = append(script, Action{ActionSetMusic, content})
		case '<':
			if content != "" {
				_, loaded := musics[content]
				if !loaded {
					music := rl.LoadMusicStream(content)
					musics[content] = &music
				}
			}
			script = append(script, Action{ActionFadeOutMusic, content})
		case '>':
			if content != "" {
				_, loaded := musics[content]
				if !loaded {
					music := rl.LoadMusicStream(content)
					musics[content] = &music
				}
			}
			script = append(script, Action{ActionFadeInMusic, content})
		case '^':
			_, loaded := sounds[content]
			if !loaded {
				sound := rl.LoadSound(content)
				sounds[content] = &sound
			}
			script = append(script, Action{ActionSoundEffect, content})
		case '@':
			events[content] = len(script)
		case '=':
			script = append(script, Action{ActionGotoEvent, content})
		case ':':
			script = append(script, Action{ActionSetLabel, content})
		case '-':
			if content != "" {
				_, loaded := images[content]
				if !loaded {
					image := rl.LoadTexture(content)
					images[content] = &image
				}
			}
			script = append(script, Action{ActionSetPicture, content})
		case '_':
			if content != "" {
				_, loaded := images[content]
				if !loaded {
					image := rl.LoadTexture(content)
					images[content] = &image
				}
			}
			script = append(script, Action{ActionSetBackground, content})
		case '\\':
			if content != "" {
				_, loaded := images[content]
				if !loaded {
					image := rl.LoadTexture(content)
					images[content] = &image
				}
			}
			script = append(script, Action{ActionFadeOutBackground, content})
		case '/':
			if content != "" {
				_, loaded := images[content]
				if !loaded {
					image := rl.LoadTexture(content)
					images[content] = &image
				}
			}
			script = append(script, Action{ActionFadeInBackground, content})
		case '$':
			option := strings.TrimPrefix(content, "no")
			_, ok := options[option]
			if !ok {
				fmt.Println("error: no such option:", option)
				os.Exit(0)
			}
			script = append(script, Action{ActionSetOption, content})
		case '#':
			if content != "" {
				_, loaded := fonts[content]
				if !loaded {
					font := rl.LoadFontEx(content, 100, nil)
					fonts[content] = &font
				}
			}
			script = append(script, Action{ActionSetFont, content})
		case 's':
			_, err := strconv.ParseFloat(content, 32)
			if err != nil {
				fmt.Println("error: bad number:", content)
				os.Exit(0)
			}
			script = append(script, Action{ActionSetFontSize, content})
		case '%':
			_, err := strconv.ParseUint(content, 16, 32)
			if err != nil {
				fmt.Println("error: bad color:", content)
				os.Exit(0)
			}
			script = append(script, Action{ActionSetColor, content})
		case '+':
			_, ok := variables[content]
			if !ok {
				variables[content] = false
			}
			script = append(script, Action{ActionSetVariable, content})
		case '?':
			_, ok := variables[content]
			if !ok {
				variables[content] = false
			}
			script = append(script, Action{ActionCheckVariable, content})
		case '0':
			_, ok := variables[content]
			if !ok {
				variables[content] = false
			}
			script = append(script, Action{ActionUnsetVariable, content})
		case 'w':
			_, err := strconv.ParseFloat(content, 64)
			if err != nil {
				fmt.Println("error: bad number:", content)
				os.Exit(0)
			}
			script = append(script, Action{ActionAwait, content})
		case '*':
			if content != "" {
				_, loaded := sounds[content]
				if !loaded {
					sound := rl.LoadSound(content)
					sounds[content] = &sound
				}
			}
			script = append(script, Action{ActionSetWriteSound, content})
		}
	}
	_, found := events["exit"]
	if !found {
		events["exit"] = len(script)
	}
}

func toLower(r rune) rune {
	return rune(strings.ToLower(string(r))[0])
}

func formatForWriteout(content string) string {
	return strings.ReplaceAll(content, "\\", "\n")
}

func getKeymap(content string) map[rune]string {
	parts := strings.Split(content, "|")
	outcomes := make([]string, len(parts[1:]))
	for i, p := range parts[1:] {
		outcomes[i] = strings.Trim(p, " \t\v\r")
	}
	mappings := make(map[rune]string)
	for i := 0; i < len(parts[0]); {
		switch parts[0][i] {
		case '<':
			mappings[toLower(rune(parts[0][i+1]))] = outcomes[len(mappings)]
			i += 3
		default:
			i++
		}
	}
	return mappings
}

func getOptionString(content string) string {
	content, _, _ = strings.Cut(content, "|")
	content = strings.ReplaceAll(strings.ReplaceAll(content, "<", ""), ">", "")
	return formatForWriteout(strings.TrimRight(content, " \t\v\r"))
}

func doAction() {
	switch script[ip].action {
	case ActionWriteout:
		writeoutString = formatForWriteout(script[ip].content)
		if writeoutString != "" {
			state = StateWriteout
			writeoutStart = rl.GetTime()
		} else {
			state = StateInput
		}
		return
	case ActionWriteOptions:
		state = StateWriteout
		writeoutString = getOptionString(script[ip].content)
		writeoutKeymap = getKeymap(script[ip].content)
		writeoutStart = rl.GetTime()
		return
	case ActionWriteContinue:
		writeoutString = formatForWriteout(script[ip].content)
		if writeoutString != "" {
			state = StateWriteout
			writeoutStart = rl.GetTime()
			return
		}
	case ActionWriteInstant:
		state = StateInput
		writeoutString = formatForWriteout(script[ip].content)
		writeoutEnd = len(writeoutString)
		return
	case ActionInstantOptions:
		state = StateInput
		writeoutString = getOptionString(script[ip].content)
		writeoutKeymap = getKeymap(script[ip].content)
		writeoutEnd = len(writeoutString)
		return
	case ActionSetMusic:
		musicFadeDir = 0
		music = musics[script[ip].content]
	case ActionFadeOutMusic:
		musicFadeDir = -1
		if script[ip].content != "" {
			music = musics[script[ip].content]
		}
		musicFadeStart = rl.GetTime()
	case ActionFadeInMusic:
		musicFadeDir = 1
		music = musics[script[ip].content]
		musicFadeStart = rl.GetTime()
	case ActionSoundEffect:
		rl.PlaySound(*sounds[script[ip].content])
	case ActionGotoEvent:
		ip = events[script[ip].content]
		return
	case ActionSetLabel:
		label = script[ip].content
	case ActionSetPicture:
		picture = images[script[ip].content]
	case ActionSetBackground:
		backgroundFadeDir = 0
		background = images[script[ip].content]
	case ActionFadeOutBackground:
		backgroundFadeDir = -1
		if script[ip].content != "" {
			background = images[script[ip].content]
		}
		backgroundFadeStart = rl.GetTime()
	case ActionFadeInBackground:
		backgroundFadeDir = 1
		background = images[script[ip].content]
		backgroundFadeStart = rl.GetTime()
	case ActionSetOption:
		option, off := strings.CutPrefix(script[ip].content, "no")
		options[option] = !off
	case ActionSetFont:
		font = fonts[script[ip].content]
	case ActionSetFontSize:
		s, _ := strconv.ParseFloat(script[ip].content, 32)
		fontSize = float32(s)
	case ActionSetColor:
		c, _ := strconv.ParseUint(script[ip].content, 16, 32)
		textColor = color.RGBA{uint8(c & 0xff000000 >> 6), uint8(c & 0xff0000 >> 4), uint8(c & 0xff00 >> 2), uint8(c & 0xff)}
	case ActionSetVariable:
		variables[script[ip].content] = true
	case ActionCheckVariable:
		if !variables[script[ip].content] {
			ip++
		}
	case ActionUnsetVariable:
		variables[script[ip].content] = false
	case ActionAwait:
		awaitTime, _ = strconv.ParseFloat(script[ip].content, 64)
		state = StateAwaiting
		return
	case ActionSetWriteSound:
		writeoutSound = script[ip].content
	}
	ip++
}

func handleInput() {
	switch script[ip].action {
	case ActionWriteOptions:
		c := rl.GetCharPressed()
		if c == 0 {
			return
		}
		event, found := writeoutKeymap[toLower(c)]
		if !found {
			return
		}
		state = StateBase
		ip = events[event]
	default:
		if rl.GetKeyPressed() != 0 {
			state = StateBase
			ip++
		}
	}
	lastInteraction = rl.GetTime()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: writeout [story.txt]")
		os.Exit(0)
	}

	rl.SetTraceLogLevel(rl.LogWarning)
	rl.InitWindow(1920, 1080, "WRITEOUT")
	defer rl.CloseWindow()
	rl.ToggleFullscreen()
	sw := int32(rl.GetScreenWidth())
	sh := int32(rl.GetScreenHeight())
	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	file, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	initialize(sw, sh)
	parseFile(string(file))

	rl.SetTargetFPS(30)
	ip = events["start"]
	lastInteraction = rl.GetTime()

	for !rl.WindowShouldClose() && ip < len(script) {
		// UPDATE
		if state == StateBase {
			doAction()
		}
		switch state {
		case StateWriteout:
			writeoutEnd = int((rl.GetTime() - writeoutStart) / writeoutWait)
			if writeoutEnd > len(writeoutString) || (rl.GetKeyPressed() != 0 && script[ip].action != ActionWriteContinue) {
				writeoutEnd = len(writeoutString)
				if script[ip].action == ActionWriteContinue {
					state = StateBase
					ip++
				} else {
					state = StateInput
				}
			}
		case StateInput:
			handleInput()
		case StateAwaiting:
			if rl.GetTime()-lastInteraction >= awaitTime {
				state = StateBase
				ip++
			}
		}

		// AUDIO
		if music != nil {
			rl.UpdateMusicStream(*music)
			if !rl.IsMusicStreamPlaying(*music) {
				rl.PlayMusicStream(*music)
			}
			switch musicFadeDir {
			case -1:
				dt := float32(rl.GetTime() - musicFadeStart)
				if dt >= 1 {
					musicFadeDir = 0
					music = nil
				} else {
					rl.SetMusicVolume(*music, 1-dt)
				}
			case 1:
				dt := float32(rl.GetTime() - musicFadeStart)
				if dt >= 1 {
					musicFadeDir = 0
					rl.SetMusicVolume(*music, 1)
				} else {
					rl.SetMusicVolume(*music, dt)
				}
			default:
				rl.SetMusicVolume(*music, 1)
			}
		}
		if state == StateWriteout && writeoutSound != "" {
			rl.PlaySound(*sounds[writeoutSound])
		}

		// DRAWING
		if state != StateBase {
			rl.BeginDrawing()
			rl.ClearBackground(rl.Black)
			// BACKGROUND
			tint := rl.White
			switch backgroundFadeDir {
			case -1:
				dt := float32(rl.GetTime() - backgroundFadeStart)
				if dt >= 1 {
					backgroundFadeDir = 0
					background = nil
				} else {
					tint = rl.ColorAlpha(tint, 1-dt)
				}
			case 1:
				dt := float32(rl.GetTime() - backgroundFadeStart)
				if dt >= 1 {
					backgroundFadeDir = 0
				} else {
					tint = rl.ColorAlpha(tint, dt)
				}
			}
			if background != nil {
				var target rl.Rectangle
				if options["framebg"] {
					target = rl.NewRectangle(float32(bgframeX)+1, float32(bgframeY)+1, float32(bgframeW)-2, float32(bgframeH)-2)
					rl.DrawRectangleLines(bgframeX, bgframeY, bgframeW, bgframeH, color.RGBA{200, 200, 200, 255})
				} else {
					target = rl.NewRectangle(0, 0, float32(sw), float32(sh))
				}
				rl.DrawTexturePro(
					*background,
					rl.NewRectangle(0, 0, float32(background.Width), float32(background.Height)),
					target,
					rl.Vector2{X: 0, Y: 0}, 0, tint,
				)
			}
			// PICTURE
			if picture != nil {
				if options["pictureframe"] {
					rl.DrawRectangle(writeoutX-writeoutH, writeoutY, writeoutH, writeoutH, color.RGBA{30, 30, 30, 200})
					rl.DrawRectangleLines(writeoutX-writeoutH, writeoutY, writeoutH, writeoutH, color.RGBA{200, 200, 200, 255})
				}
				rl.DrawTexturePro(
					*picture,
					rl.NewRectangle(0, 0, float32(picture.Width), float32(picture.Height)),
					rl.NewRectangle(float32(writeoutX-writeoutH)+20, float32(writeoutY)+20, float32(writeoutH)-40, float32(writeoutH)-40),
					rl.Vector2{X: 0, Y: 0}, 0, rl.White,
				)
			}
			// LABEL
			if label != "" {
				var labelWidth int32
				if font == nil {
					labelWidth = rl.MeasureText(label, int32(fontSize)) + 40
				} else {
					labelWidth = int32(rl.MeasureTextEx(*font, label, fontSize, 0).X)
				}
				if options["labelframe"] {
					rl.DrawRectangle(writeoutX, writeoutY-int32(fontSize)-40, labelWidth, int32(fontSize)+40, color.RGBA{30, 30, 30, 200})
					rl.DrawRectangleLines(writeoutX, writeoutY-int32(fontSize)-40, labelWidth, int32(fontSize)+41, color.RGBA{200, 200, 200, 255})
				}
				if font == nil {
					rl.DrawText(label, writeoutX+20, writeoutY-int32(fontSize)-20, int32(fontSize), rl.White)
				} else {
					rl.DrawTextEx(*font, label, rl.Vector2{X: float32(writeoutX) + 20, Y: float32(writeoutY) - fontSize - 20}, fontSize, 0, rl.White)
				}
			}
			// WRITEOUT
			if writeoutString != "" {
				wrY := writeoutY
				if options["center"] {
					wrY = (sh - writeoutH) / 2
				}
				if options["frame"] {
					rl.DrawRectangle(writeoutX, wrY, writeoutW, writeoutH, color.RGBA{30, 30, 30, 200})
					rl.DrawRectangleLines(writeoutX, wrY, writeoutW, writeoutH, color.RGBA{200, 200, 200, 255})
				}
				if font == nil {
					rl.DrawText(writeoutString[:writeoutEnd], writeoutX+20, wrY+20, int32(fontSize), textColor)
				} else {
					rl.DrawTextEx(*font, writeoutString[:writeoutEnd], rl.Vector2{X: float32(writeoutX) + 20, Y: float32(wrY) + 20}, fontSize, 0, textColor)
				}
			}
			rl.EndDrawing()
		}
	}
}
