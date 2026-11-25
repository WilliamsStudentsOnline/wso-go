package test_utils

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"github.com/stretchr/testify/require"
)

const TestExifMarker = "secret-location"

func CreateTestJPEGWithExif(t *testing.T, img image.Image, orientation uint16) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}))

	exif := []byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01")
	for _, v := range []uint16{0x0112, 3, 0, 1, orientation, 0, 0, 0} {
		exif = binary.BigEndian.AppendUint16(exif, v)
	}
	exif = append(exif, TestExifMarker...)

	out := append([]byte{}, buf.Bytes()[:2]...)
	out = append(out, 0xff, 0xe1)
	out = binary.BigEndian.AppendUint16(out, uint16(len(exif)+2))
	out = append(out, exif...)
	return append(out, buf.Bytes()[2:]...)
}

// CreateTestImage creates a test image of a smooth gradient color for the
// given width and height.
func CreateTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Adjust the color based on your desired gradient or pattern
			r := uint8((float64(x) / float64(width)) * 255)
			g := uint8((float64(y) / float64(height)) * 255)
			b := uint8((float64(x+y) / float64(width+height)) * 255)

			img.SetRGBA(x, y, color.RGBA{r, g, b, 255})
		}
	}
	return img
}
