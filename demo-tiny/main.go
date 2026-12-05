// Copyright [2019] [Mark Farnan]

//    Licensed under the Apache License, Version 2.0 (the "License");
//    you may not use this file except in compliance with the License.
//    You may obtain a copy of the License at

//        http://www.apache.org/licenses/LICENSE-2.0

//    Unless required by applicable law or agreed to in writing, software
//    distributed under the License is distributed on an "AS IS" BASIS,
//    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//    See the License for the specific language governing permissions and
//    limitations under the License.

// NOTICE:  Much of this demo is a re-write of the 'Moving red Laser' demo by Martin Olsansky https://medium.freecodecamp.org/webassembly-with-golang-is-fun-b243c0e34f02
// It has been re-written to make use of the go-canvas library,  and avoid context calls for drawing.

package main

import (
	"image/color"
	"math"

	"github.com/joastuart/go-canvas/canvas"
	"github.com/llgcode/draw2d/draw2dimg"
	"github.com/llgcode/draw2d/draw2dkit"
)

type gameState struct {
	laserX, laserY, directionX, directionY, laserSize float64
	clientX, clientY                                  int
}

var cvs *canvas.Canvas2d

var gs = gameState{laserSize: 35, directionX: 137, directionY: -137, laserX: 40, laserY: 40, clientX: 0, clientY: 0}

func main() {
	println("Hello Browser")
	//cvs, _ = canvas.NewCanvas2d(true)

	cvs, _ = canvas.NewCanvas2d(false)
	cvs.Create(canvas.WindowInnerWidth(), canvas.WindowInnerHeight(), canvas.CreateParams{}) // Make Canvas 100% of window size.
	// cvs.SetFPS(30)

	// Start rendering loop
	cvs.Start(Render, Event)

	<-cvs.DoneChannel()
}

func Event(evt canvas.InputEvent) bool {
	switch evt := evt.(type) {
	case canvas.KeyEvent:
		switch evt.Key {
		case "w":
			gs.directionX += math.Copysign(50, gs.directionX)
			gs.directionY += math.Copysign(50, gs.directionY)

		case "s":
			gs.directionX -= math.Copysign(50, gs.directionX)
			gs.directionY -= math.Copysign(50, gs.directionY)

		default:
			return false
		}
		return true

	case canvas.WheelEvent:
		if evt.DeltaY > 0 {
			gs.laserSize -= 5
		} else if evt.DeltaY < 0 {
			gs.laserSize += 5
		}

		return true

	case canvas.MoveEvent:
		gs.clientX = evt.ClientX
		gs.clientY = evt.ClientY
	}

	return false
}

// Called from the 'requestAnnimationFrame' function.   It may also be called seperatly from a 'doEvery' function, if the user prefers drawing to be seperate from the annimationFrame callback
func Render(gc *draw2dimg.GraphicContext, deltatime float64) bool {
	cvs.Resize(canvas.WindowInnerWidth(), canvas.WindowInnerHeight()) // Resize canvas if user resized browser

	if gs.laserX+gs.directionX*deltatime > float64(cvs.Width())-gs.laserSize || gs.laserX+gs.directionX*deltatime < gs.laserSize {
		gs.directionX = -gs.directionX
		gs.laserX = min(gs.laserX, float64(cvs.Width())-gs.laserSize)
	}
	if gs.laserY+gs.directionY*deltatime > float64(cvs.Height())-gs.laserSize || gs.laserY+gs.directionY*deltatime < gs.laserSize {
		gs.directionY = -gs.directionY
		gs.laserY = min(gs.laserY, float64(cvs.Height())-gs.laserSize)
	}

	gc.SetFillColor(color.RGBA{0xff, 0xff, 0xff, 0xff})
	gc.Clear()
	// move red laser
	gs.laserX += gs.directionX * deltatime
	gs.laserY += gs.directionY * deltatime

	// draws red 🔴 laser
	if gs.clientX >= int(gs.laserX-gs.laserSize) && gs.clientX <= int(gs.laserX+gs.laserSize) && gs.clientY >= int(gs.laserY-gs.laserSize) && gs.clientY <= int(gs.laserY+gs.laserSize) {
		gc.SetFillColor(color.RGBA{0xff, 0x00, 0x00, 0xff})
	} else {
		gc.SetFillColor(color.RGBA{0xff, 0x00, 0xff, 0xff})
	}
	gc.SetStrokeColor(color.RGBA{0xff, 0x00, 0xff, 0xff})

	gc.BeginPath()
	//gc.ArcTo(gs.laserX, gs.laserY, gs.laserSize, gs.laserSize, 0, math.Pi*2)
	draw2dkit.Circle(gc, gs.laserX, gs.laserY, gs.laserSize)
	gc.FillStroke()
	gc.Close()

	return true
}
