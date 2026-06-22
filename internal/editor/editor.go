package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Result is the outcome of a dispatched tool call.
type Result struct {
	Output string
	Error  string
}

// Dispatcher routes tool calls to the appropriate editor backend.
type Dispatcher struct {
	im *ImageMagick
	ff *FFmpeg
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{im: &ImageMagick{}, ff: &FFmpeg{}}
}

// Available returns which editing backends are installed.
func (d *Dispatcher) Available() map[string]bool {
	return map[string]bool{
		"imagemagick": d.im.Available(),
		"ffmpeg":      d.ff.Available(),
	}
}

// Dispatch executes the named tool with the provided input map.
func (d *Dispatcher) Dispatch(toolName string, input map[string]any) Result {
	str := func(key string) string {
		v, _ := input[key].(string)
		return v
	}
	num := func(key string) int {
		switch v := input[key].(type) {
		case float64:
			return int(v)
		case int:
			return v
		}
		return 0
	}

	switch toolName {
	case "image_resize":
		out, err := d.im.Resize(str("src"), str("dest"), num("width"), num("height"))
		return toResult(out, err)
	case "image_crop":
		out, err := d.im.Crop(str("src"), str("dest"), num("width"), num("height"), num("x"), num("y"))
		return toResult(out, err)
	case "image_convert":
		out, err := d.im.Convert(str("src"), str("dest"))
		return toResult(out, err)
	case "image_overlay_text":
		out, err := d.im.OverlayText(str("src"), str("dest"), str("text"), str("position"), str("color"), num("size"))
		return toResult(out, err)
	case "image_overlay_image":
		out, err := d.im.OverlayImage(str("src"), str("dest"), str("overlay"), str("position"))
		return toResult(out, err)
	case "image_strip_metadata":
		out, err := d.im.StripMetadata(str("src"), str("dest"))
		return toResult(out, err)
	case "video_trim":
		out, err := d.ff.Trim(str("src"), str("dest"), str("start"), str("duration"))
		return toResult(out, err)
	case "video_extract_frame":
		out, err := d.ff.ExtractFrame(str("src"), str("dest"), str("time"))
		return toResult(out, err)
	case "video_transcode":
		out, err := d.ff.Transcode(str("src"), str("dest"), str("codec"), str("resolution"))
		return toResult(out, err)
	case "video_overlay_text":
		out, err := d.ff.OverlayText(str("src"), str("dest"), str("text"), str("start"), str("duration"))
		return toResult(out, err)
	case "video_overlay_image":
		out, err := d.ff.OverlayImage(str("src"), str("dest"), str("overlay"), str("position"), str("start"), str("duration"))
		return toResult(out, err)
	case "video_extract_audio":
		out, err := d.ff.ExtractAudio(str("src"), str("dest"))
		return toResult(out, err)
	default:
		return Result{Error: fmt.Sprintf("unknown tool: %s", toolName)}
	}
}

func toResult(out string, err error) Result {
	if err != nil {
		return Result{Error: err.Error()}
	}
	return Result{Output: out}
}

// ensureOutput places dest inside ./assets/output/ and ensures the directory exists.
func ensureOutput(dest string) (string, error) {
	outDir := filepath.Join("assets", "output")
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return "", fmt.Errorf("creating output dir: %w", err)
	}
	return filepath.Join(outDir, filepath.Base(dest)), nil
}

// checkSrc rejects absolute paths and path traversal attempts.
func checkSrc(src string) error {
	clean := filepath.Clean(src)
	if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return fmt.Errorf("source path %q is not allowed", src)
	}
	return nil
}
