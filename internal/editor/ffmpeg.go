package editor

import (
	"fmt"
	"os/exec"
)

type FFmpeg struct{}

func (ff *FFmpeg) Available() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

func (ff *FFmpeg) Trim(src, dest, start, duration string) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	if err := exec.Command("ffmpeg", "-y", "-i", src, "-ss", start, "-t", duration, "-c", "copy", out).Run(); err != nil {
		return "", fmt.Errorf("video_trim: %w", err)
	}
	return out, nil
}

func (ff *FFmpeg) ExtractFrame(src, dest, timestamp string) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	if err := exec.Command("ffmpeg", "-y", "-i", src, "-ss", timestamp, "-frames:v", "1", out).Run(); err != nil {
		return "", fmt.Errorf("video_extract_frame: %w", err)
	}
	return out, nil
}

func (ff *FFmpeg) Transcode(src, dest, codec, resolution string) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	args := []string{"-y", "-i", src}
	if codec != "" {
		args = append(args, "-c:v", codec)
	}
	if resolution != "" {
		args = append(args, "-s", resolution)
	}
	args = append(args, out)
	if err := exec.Command("ffmpeg", args...).Run(); err != nil {
		return "", fmt.Errorf("video_transcode: %w", err)
	}
	return out, nil
}

func (ff *FFmpeg) OverlayText(src, dest, text, start, duration string) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	filter := fmt.Sprintf("drawtext=text=%s:enable='between(t\\,%s\\,%s)'", text, start, duration)
	if err := exec.Command("ffmpeg", "-y", "-i", src, "-vf", filter, out).Run(); err != nil {
		return "", fmt.Errorf("video_overlay_text: %w", err)
	}
	return out, nil
}

func (ff *FFmpeg) OverlayImage(src, dest, overlay, position, start, duration string) (string, error) {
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
	filter := fmt.Sprintf("[0:v][1:v]overlay=%s:enable='between(t\\,%s\\,%s)'", position, start, duration)
	if err := exec.Command("ffmpeg", "-y", "-i", src, "-i", overlay, "-filter_complex", filter, out).Run(); err != nil {
		return "", fmt.Errorf("video_overlay_image: %w", err)
	}
	return out, nil
}

func (ff *FFmpeg) ExtractAudio(src, dest string) (string, error) {
	if err := checkSrc(src); err != nil {
		return "", err
	}
	out, err := ensureOutput(dest)
	if err != nil {
		return "", err
	}
	if err := exec.Command("ffmpeg", "-y", "-i", src, "-q:a", "0", "-map", "a", out).Run(); err != nil {
		return "", fmt.Errorf("video_extract_audio: %w", err)
	}
	return out, nil
}
