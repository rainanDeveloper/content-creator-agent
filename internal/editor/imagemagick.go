package editor

import (
	"fmt"
	"os/exec"
)

type ImageMagick struct{}

func (im *ImageMagick) Available() bool {
	if _, err := exec.LookPath("magick"); err == nil {
		return true
	}
	_, err := exec.LookPath("convert")
	return err == nil
}

func (im *ImageMagick) binary() string {
	if _, err := exec.LookPath("magick"); err == nil {
		return "magick"
	}
	return "convert"
}

func (im *ImageMagick) Resize(src, dest string, width, height int) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	geometry := fmt.Sprintf("%dx%d", width, height)
	if err := exec.Command(im.binary(), src, "-resize", geometry, out).Run(); err != nil {
		return "", fmt.Errorf("image_resize: %w", err)
	}
	return out, nil
}

func (im *ImageMagick) Crop(src, dest string, width, height, x, y int) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	geometry := fmt.Sprintf("%dx%d+%d+%d", width, height, x, y)
	if err := exec.Command(im.binary(), src, "-crop", geometry, "+repage", out).Run(); err != nil {
		return "", fmt.Errorf("image_crop: %w", err)
	}
	return out, nil
}

func (im *ImageMagick) Convert(src, dest string) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	if err := exec.Command(im.binary(), src, out).Run(); err != nil {
		return "", fmt.Errorf("image_convert: %w", err)
	}
	return out, nil
}

func (im *ImageMagick) OverlayText(src, dest, text, position, color string, size int) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	if color == "" {
		color = "white"
	}
	if position == "" {
		position = "South"
	}
	pointSize := fmt.Sprintf("%d", size)
	if size == 0 {
		pointSize = "36"
	}
	if err := exec.Command(im.binary(),
		src,
		"-gravity", position,
		"-pointsize", pointSize,
		"-fill", color,
		"-annotate", "0", text,
		out,
	).Run(); err != nil {
		return "", fmt.Errorf("image_overlay_text: %w", err)
	}
	return out, nil
}

func (im *ImageMagick) OverlayImage(src, dest, overlay, position string) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	if err := checkSrc(overlay); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	if position == "" {
		position = "SouthEast"
	}
	if err := exec.Command(im.binary(),
		src, overlay,
		"-gravity", position,
		"-composite",
		out,
	).Run(); err != nil {
		return "", fmt.Errorf("image_overlay_image: %w", err)
	}
	return out, nil
}

func (im *ImageMagick) StripMetadata(src, dest string) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	if err := exec.Command(im.binary(), src, "-strip", out).Run(); err != nil {
		return "", fmt.Errorf("image_strip_metadata: %w", err)
	}
	return out, nil
}
