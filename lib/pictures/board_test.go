package pictures_test

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/WilliamsStudentsOnline/wso-go/lib/pictures"
	"github.com/WilliamsStudentsOnline/wso-go/lib/test_utils"
	testify "github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pngHeader(width, height uint32) []byte {
	chunk := append([]byte("IHDR"), binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, width), height)...)
	chunk = append(chunk, 8, 2, 0, 0, 0)
	out := append([]byte("\x89PNG\r\n\x1a\n"), 0, 0, 0, 13)
	out = append(out, chunk...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(chunk))
}

func TestPrepareBoardImage_Rejects(t *testing.T) {
	var jpegData bytes.Buffer
	require.NoError(t, jpeg.Encode(&jpegData, test_utils.CreateTestImage(100, 100), nil))

	cases := map[string]struct {
		data []byte
		err  error
	}{
		"text":           {[]byte("not an image"), lib.ErrorBoardInvalidImage},
		"truncated jpeg": {jpegData.Bytes()[:jpegData.Len()/2], lib.ErrorBoardInvalidImage},
		"png bomb":       {pngHeader(10000, 10000), lib.ErrorBoardImageDimensions},
		"long side":      {pngHeader(12001, 1), lib.ErrorBoardImageDimensions},
		"overflow":       {pngHeader(1<<31-1, 1<<31-1), lib.ErrorBoardInvalidImage},
	}
	for name, tc := range cases {
		_, err := pictures.PrepareBoardImage(bytes.NewReader(tc.data))
		testify.Equal(t, tc.err, err, name)
	}
}

func TestPrepareBoardImage_Sizing(t *testing.T) {
	for _, tc := range []struct{ width, height, wantWidth, wantHeight int }{
		{3200, 1000, 1600, 500},
		{1000, 3200, 500, 1600},
		{120, 80, 120, 80},
	} {
		var buf bytes.Buffer
		require.NoError(t, jpeg.Encode(&buf, test_utils.CreateTestImage(tc.width, tc.height), nil))
		img, err := pictures.PrepareBoardImage(bytes.NewReader(buf.Bytes()))
		require.NoError(t, err)
		testify.Equal(t, image.Pt(tc.wantWidth, tc.wantHeight), img.Bounds().Size())
	}
}

func TestPrepareBoardImage_AppliesOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			if x < 100 {
				src.Set(x, y, color.RGBA{255, 0, 0, 255})
			} else {
				src.Set(x, y, color.RGBA{0, 0, 255, 255})
			}
		}
	}
	data := test_utils.CreateTestJPEGWithExif(t, src, 6)

	img, err := pictures.PrepareBoardImage(bytes.NewReader(data))
	require.NoError(t, err)
	testify.Equal(t, image.Pt(100, 200), img.Bounds().Size())
	topR, _, topB, _ := img.At(50, 20).RGBA()
	bottomR, _, bottomB, _ := img.At(50, 180).RGBA()
	testify.Greater(t, topR, topB)
	testify.Greater(t, bottomB, bottomR)
}

func TestPrepareBoardImage_FlattensTransparency(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	src.Set(0, 0, color.NRGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, src))

	img, err := pictures.PrepareBoardImage(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	testify.Equal(t, color.NRGBA{255, 0, 0, 255}, color.NRGBAModel.Convert(img.At(0, 0)))
	testify.Equal(t, color.NRGBA{255, 255, 255, 255}, color.NRGBAModel.Convert(img.At(10, 10)))
}

func TestPrepareBoardImage_Formats(t *testing.T) {
	var gifData bytes.Buffer
	require.NoError(t, gif.Encode(&gifData, test_utils.CreateTestImage(24, 16), nil))
	// 24x16 lossless WebP from cwebp
	webpData, err := base64.StdEncoding.DecodeString("UklGRh4AAABXRUJQVlA4TBEAAAAvF8ADAAdQt6KUu/+BiOh/AAA=")
	require.NoError(t, err)

	for name, data := range map[string][]byte{"gif": gifData.Bytes(), "webp": webpData} {
		img, err := pictures.PrepareBoardImage(bytes.NewReader(data))
		require.NoError(t, err, name)
		testify.Equal(t, image.Rect(0, 0, 24, 16), img.Bounds(), name)
	}
}
