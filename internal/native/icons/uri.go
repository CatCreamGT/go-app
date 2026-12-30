package icons

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/draw"
	"image/png"
	"sync"

	"rolive/resources"
)

var atlasImage = sync.OnceValues(func() (image.Image, error) {
	return png.Decode(bytes.NewReader(resources.IconApp))
})

func DataURI(id string) string {
	pos, ok := atlasTiles[id]
	atlas, err := atlasImage()
	if !ok || err != nil {
		return ""
	}
	tile := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(tile, tile.Bounds(), atlas, image.Pt(pos[0]*64, pos[1]*64), draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, tile); err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes())
}
