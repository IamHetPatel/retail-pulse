package utils

import (
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
)

type ImageResult struct {
	Width  int
	Height int
}

func DownloadImage(url string) (*ImageResult, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, errors.New("failed to download image")
	}
	defer resp.Body.Close()

	imgConfig, _, err := image.DecodeConfig(resp.Body)
	if err != nil {
		return nil, errors.New("invalid image format")
	}

	return &ImageResult{Width: imgConfig.Width, Height: imgConfig.Height}, nil
}
