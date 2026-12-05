package canvas

import (
	"syscall/js"
)

type InputEvent any

type InputFunc func(evt InputEvent) bool

type MetaKeyEvent struct {
	MetaKey  bool
	AltKey   bool
	CtrlKey  bool
	ShiftKey bool
}

type KeyEvent struct {
	MetaKeyEvent
	Key string

	Down bool
}

type WheelEvent struct {
	MetaKeyEvent
	DeltaX  int
	DeltaY  int
	ClientX int
	ClientY int
}

type ClickEvent struct {
	MetaKeyEvent
	ClientX int
	ClientY int
	Button  int
	Buttons int

	Down bool
}

type MoveEvent struct {
	MetaKeyEvent
	ClientX   int
	ClientY   int
	MovementX int
	MovementY int
	Button    int
	Buttons   int
}

func (c *Canvas2d) registerEventHandlers(gohandler InputFunc) {
	document := js.Global().Get("document")

	go func() {
		keyevent := js.FuncOf(func(this js.Value, args []js.Value) any {
			event := args[0]

			target := event.Get("target")

			if !target.Equal(document.Get("body")) && !target.Equal(c.canvas) {
				return nil
			}

			if gohandler(KeyEvent{
				MetaKey:  event.Get("metaKey").Bool(),
				AltKey:   event.Get("altKey").Bool(),
				CtrlKey:  event.Get("ctrlKey").Bool(),
				ShiftKey: event.Get("shiftKey").Bool(),

				Key:  event.Get("key").String(),
				Down: event.Get("type").String() == "keydown",
			}) {
				event.Call("preventDefault")
			}

			return nil
		})
		defer keyevent.Release()
		document.Call("addEventListener", "keydown", keyevent)
		document.Call("addEventListener", "keyup", keyevent)

		wheelevent := js.FuncOf(func(this js.Value, args []js.Value) any {
			event := args[0]

			if gohandler(WheelEvent{
				MetaKey:  event.Get("metaKey").Bool(),
				AltKey:   event.Get("altKey").Bool(),
				CtrlKey:  event.Get("ctrlKey").Bool(),
				ShiftKey: event.Get("shiftKey").Bool(),

				DeltaX:  event.Get("deltaX").Int(),
				DeltaY:  event.Get("deltaY").Int(),
				ClientX: event.Get("clientX").Int(),
				ClientY: event.Get("clientY").Int(),
			}) {
				event.Call("preventDefault")
			}

			return nil
		})
		defer wheelevent.Release()
		c.canvas.Call("addEventListener", "wheel", wheelevent)

		clickevent := js.FuncOf(func(this js.Value, args []js.Value) any {
			event := args[0]

			if gohandler(ClickEvent{
				MetaKey:  event.Get("metaKey").Bool(),
				AltKey:   event.Get("altKey").Bool(),
				CtrlKey:  event.Get("ctrlKey").Bool(),
				ShiftKey: event.Get("shiftKey").Bool(),

				ClientX: event.Get("clientX").Int(),
				ClientY: event.Get("clientY").Int(),
				Button:  event.Get("button").Int(),
				Buttons: event.Get("buttons").Int(),

				Down: event.Get("type").String() == "mousedown",
			}) {
				event.Call("preventDefault")
			}

			return nil
		})
		defer clickevent.Release()
		c.canvas.Call("addEventListener", "mousedown", clickevent)
		c.canvas.Call("addEventListener", "mouseup", clickevent)

		contextmenuevent := js.FuncOf(func(this js.Value, args []js.Value) any {
			args[0].Call("preventDefault")
			return nil
		})
		defer contextmenuevent.Release()
		c.canvas.Call("addEventListener", "contextmenu", contextmenuevent)

		moveevent := js.FuncOf(func(this js.Value, args []js.Value) any {
			event := args[0]

			if gohandler(MoveEvent{
				MetaKey:  event.Get("metaKey").Bool(),
				AltKey:   event.Get("altKey").Bool(),
				CtrlKey:  event.Get("ctrlKey").Bool(),
				ShiftKey: event.Get("shiftKey").Bool(),

				ClientX:   event.Get("clientX").Int(),
				ClientY:   event.Get("clientY").Int(),
				MovementX: event.Get("movementX").Int(),
				MovementY: event.Get("movementY").Int(),
				Button:    event.Get("button").Int(),
				Buttons:   event.Get("buttons").Int(),
			}) {
				event.Call("preventDefault")
			}

			return nil
		})
		defer moveevent.Release()
		c.canvas.Call("addEventListener", "mousemove", moveevent)

		<-c.done
	}()
}
