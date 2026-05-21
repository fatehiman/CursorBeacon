package main

import "encoding/binary"

// 16x16 arrow-cursor footprint. Coordinates are (x, y) in a 16x16 grid.
// The shape sits inside the 7.5-radius circle drawn by buildIcon.
var arrowPixels = []struct{ x, y int }{
	{3, 2},
	{3, 3}, {4, 3},
	{3, 4}, {4, 4}, {5, 4},
	{3, 5}, {4, 5}, {5, 5}, {6, 5},
	{3, 6}, {4, 6}, {5, 6}, {6, 6}, {7, 6},
	{3, 7}, {4, 7}, {5, 7}, {6, 7}, {7, 7}, {8, 7},
	{3, 8}, {4, 8}, {5, 8}, {6, 8},
	{3, 9}, {5, 9}, {6, 9},
	{6, 10}, {7, 10},
	{7, 11},
}

func isArrow(x, y, size int) bool {
	s := float64(size) / 16.0
	for _, p := range arrowPixels {
		x0 := int(float64(p.x) * s)
		x1 := int(float64(p.x+1) * s)
		y0 := int(float64(p.y) * s)
		y1 := int(float64(p.y+1) * s)
		if x >= x0 && x < x1 && y >= y0 && y < y1 {
			return true
		}
	}
	return false
}

// buildIcon returns a Windows .ico (32bpp BGRA) of the given size
// containing a white arrow on top of a filled circle of the given color.
func buildIcon(size int, r, g, b byte) []byte {
	w, h := size, size
	cx := float64(w-1) / 2
	cy := float64(h-1) / 2
	rad := float64(w) / 2
	rad2 := rad * rad

	pixels := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			inside := dx*dx+dy*dy <= rad2

			idx := (y*w + x) * 4
			switch {
			case isArrow(x, y, size):
				pixels[idx+0] = 0xFF
				pixels[idx+1] = 0xFF
				pixels[idx+2] = 0xFF
				pixels[idx+3] = 0xFF
			case inside:
				pixels[idx+0] = b
				pixels[idx+1] = g
				pixels[idx+2] = r
				pixels[idx+3] = 0xFF
			}
		}
	}

	rowBytes := w * 4
	flipped := make([]byte, len(pixels))
	for y := 0; y < h; y++ {
		copy(flipped[(h-1-y)*rowBytes:], pixels[y*rowBytes:(y+1)*rowBytes])
	}

	andRowBytes := ((w + 31) / 32) * 4
	andSize := andRowBytes * h
	xorSize := w * h * 4
	bitmapSize := 40 + xorSize + andSize

	buf := make([]byte, 0, 22+bitmapSize)

	// ICONDIR
	buf = append(buf, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00)

	// ICONDIRENTRY
	wByte, hByte := byte(w), byte(h)
	if w >= 256 {
		wByte = 0
	}
	if h >= 256 {
		hByte = 0
	}
	buf = append(buf, wByte, hByte, 0x00, 0x00)
	buf = append(buf, 0x01, 0x00, 0x20, 0x00)
	sizeBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(sizeBytes, uint32(bitmapSize))
	buf = append(buf, sizeBytes...)
	buf = append(buf, 0x16, 0x00, 0x00, 0x00)

	// BITMAPINFOHEADER
	bih := make([]byte, 40)
	binary.LittleEndian.PutUint32(bih[0:], 40)
	binary.LittleEndian.PutUint32(bih[4:], uint32(w))
	binary.LittleEndian.PutUint32(bih[8:], uint32(h*2))
	binary.LittleEndian.PutUint16(bih[12:], 1)
	binary.LittleEndian.PutUint16(bih[14:], 32)
	buf = append(buf, bih...)

	buf = append(buf, flipped...)
	buf = append(buf, make([]byte, andSize)...)

	return buf
}

var (
	iconBlue   = buildIcon(16, 0x1E, 0x90, 0xFF)
	iconYellow = buildIcon(16, 0xFF, 0xC1, 0x07)
)
