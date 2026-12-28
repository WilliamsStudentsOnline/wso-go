package pictures

import (
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp"
)

const (
	MaxBoardUploadBytes = 10 << 20

	maxBoardSourceSide   = 12000
	maxBoardSourcePixels = 25_000_000
	maxBoardImageSide    = 1600
	maxBoardDecodes      = 2
)

var boardDecodes = make(chan struct{}, maxBoardDecodes)

// GIFs keep only their first frame
var boardFormats = map[string]bool{"jpeg": true, "png": true, "webp": true, "gif": true}

func PrepareBoardImage(r io.ReadSeeker) (image.Image, error) {
	cfg, format, err := image.DecodeConfig(r)
	if err != nil || !boardFormats[format] {
		return nil, lib.ErrorBoardInvalidImage
	}
	if cfg.Width > maxBoardSourceSide || cfg.Height > maxBoardSourceSide ||
		cfg.Width*cfg.Height > maxBoardSourcePixels {
		return nil, lib.ErrorBoardImageDimensions
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	boardDecodes <- struct{}{}
	defer func() { <-boardDecodes }()

	img, err := imaging.Decode(r, imaging.AutoOrientation(true))
	if err != nil {
		return nil, lib.ErrorBoardInvalidImage
	}
	img = imaging.Fit(img, maxBoardImageSide, maxBoardImageSide, imaging.Lanczos)

	flat := imaging.New(img.Bounds().Dx(), img.Bounds().Dy(), color.White)
	return imaging.Overlay(flat, img, image.Point{}, 1), nil
}
