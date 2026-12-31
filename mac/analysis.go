package main

import (
	"image"
	"image/color"

	"github.com/hashrock/gaze-it/cli/gaze"

	"github.com/egoist/mygo/ui"
)

// heatOpacity は、画面でも保存した画像でも同じ。
const heatOpacity = 0.75

// shot は、撮った画面か開いた画像。解析が終わるまで layers は nil。
type shot struct {
	picture *image.RGBA
	// size は、等倍で見せるときの大きさ。Retina の画面では画素の半分
	size   image.Point
	bitmap *ui.Bitmap
	layers *layers
}

type layer struct {
	plane gaze.Plane
	heat  *ui.Bitmap
}

// layers は見え方ごとの結果。添字は viewAttention と viewSalience。
type layers struct {
	views [2]layer
	// tour は、目で追う順番の一例
	tour []gaze.Point
}

func analyze(picture *image.RGBA) *layers {
	small := gaze.ToAnalysisImage(picture)
	attention, salience := gaze.EstimateAttention(small), gaze.EstimateSalience(small)
	return &layers{
		views: [2]layer{
			viewAttention: {attention, heatBitmap(attention)},
			viewSalience:  {salience, heatBitmap(salience)},
		},
		tour: gaze.VisitOrder(attention),
	}
}

// heatBitmap は 1 マス 1 画素で描き、拡大時の補間は GPU に任せる。
func heatBitmap(p gaze.Plane) *ui.Bitmap {
	img := image.NewNRGBA(image.Rect(0, 0, p.Width, p.Height))
	for i, v := range p.Data {
		img.SetNRGBA(i%p.Width, i/p.Width, color.NRGBA{
			R: gaze.HeatColor.R, G: gaze.HeatColor.G, B: gaze.HeatColor.B,
			A: uint8(float64(v)*heatOpacity*255 + 0.5),
		})
	}
	return ui.NewBitmap(img)
}
