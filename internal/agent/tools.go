package agent

import "github.com/anthropics/anthropic-sdk-go"

// ToolDefinitions builds the tool list to pass to Claude based on available backends.
func ToolDefinitions(imAvailable, ffAvailable bool) []anthropic.ToolUnionParam {
	var tools []anthropic.ToolUnionParam

	tools = append(tools,
		wrap("assets_list",
			"List all available assets (images, videos, audio, text files) in the assets folder.",
			map[string]any{},
		),
		wrap("assets_read_text",
			"Read the contents of a text file from the assets folder.",
			map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "Relative path to the text file (e.g. assets/brief.txt)",
				},
			},
		),
	)

	if imAvailable {
		tools = append(tools, imageTools()...)
	}
	if ffAvailable {
		tools = append(tools, videoTools()...)
	}

	return tools
}

func wrap(name, desc string, props map[string]any) anthropic.ToolUnionParam {
	t := anthropic.ToolParam{
		Name:        name,
		Description: anthropic.String(desc),
		InputSchema: anthropic.ToolInputSchemaParam{Properties: props},
	}
	return anthropic.ToolUnionParam{OfTool: &t}
}

func imageTools() []anthropic.ToolUnionParam {
	return []anthropic.ToolUnionParam{
		wrap("image_resize",
			"Resize an image. Source must be inside ./assets/. Output is saved to ./assets/output/.",
			map[string]any{
				"src":    map[string]any{"type": "string", "description": "Path to source image"},
				"dest":   map[string]any{"type": "string", "description": "Output filename (e.g. resized.jpg)"},
				"width":  map[string]any{"type": "integer", "description": "Target width in pixels"},
				"height": map[string]any{"type": "integer", "description": "Target height in pixels"},
			},
		),
		wrap("image_crop",
			"Crop an image to a region.",
			map[string]any{
				"src":    map[string]any{"type": "string", "description": "Path to source image"},
				"dest":   map[string]any{"type": "string", "description": "Output filename"},
				"width":  map[string]any{"type": "integer", "description": "Crop width in pixels"},
				"height": map[string]any{"type": "integer", "description": "Crop height in pixels"},
				"x":      map[string]any{"type": "integer", "description": "X offset from left"},
				"y":      map[string]any{"type": "integer", "description": "Y offset from top"},
			},
		),
		wrap("image_convert",
			"Convert an image to a different format.",
			map[string]any{
				"src":  map[string]any{"type": "string", "description": "Path to source image"},
				"dest": map[string]any{"type": "string", "description": "Output filename with target extension (e.g. output.png)"},
			},
		),
		wrap("image_overlay_text",
			"Add a text overlay to an image.",
			map[string]any{
				"src":      map[string]any{"type": "string", "description": "Path to source image"},
				"dest":     map[string]any{"type": "string", "description": "Output filename"},
				"text":     map[string]any{"type": "string", "description": "Text to overlay"},
				"position": map[string]any{"type": "string", "description": "Gravity position: North, South, East, West, Center, NorthEast, SouthEast, etc."},
				"color":    map[string]any{"type": "string", "description": "Text color (e.g. white, black, #ff0000)"},
				"size":     map[string]any{"type": "integer", "description": "Font size in points"},
			},
		),
		wrap("image_overlay_image",
			"Composite one image on top of another.",
			map[string]any{
				"src":      map[string]any{"type": "string", "description": "Path to background image"},
				"dest":     map[string]any{"type": "string", "description": "Output filename"},
				"overlay":  map[string]any{"type": "string", "description": "Path to the image to overlay"},
				"position": map[string]any{"type": "string", "description": "Gravity position for the overlay (e.g. SouthEast)"},
			},
		),
		wrap("image_strip_metadata",
			"Remove EXIF and other metadata from an image.",
			map[string]any{
				"src":  map[string]any{"type": "string", "description": "Path to source image"},
				"dest": map[string]any{"type": "string", "description": "Output filename"},
			},
		),
	}
}

func videoTools() []anthropic.ToolUnionParam {
	return []anthropic.ToolUnionParam{
		wrap("video_trim",
			"Trim a video to a specific time range.",
			map[string]any{
				"src":      map[string]any{"type": "string", "description": "Path to source video"},
				"dest":     map[string]any{"type": "string", "description": "Output filename"},
				"start":    map[string]any{"type": "string", "description": "Start time (HH:MM:SS or seconds)"},
				"duration": map[string]any{"type": "string", "description": "Duration to keep (HH:MM:SS or seconds)"},
			},
		),
		wrap("video_extract_frame",
			"Extract a single frame from a video as an image.",
			map[string]any{
				"src":  map[string]any{"type": "string", "description": "Path to source video"},
				"dest": map[string]any{"type": "string", "description": "Output image filename"},
				"time": map[string]any{"type": "string", "description": "Timestamp to extract (HH:MM:SS or seconds)"},
			},
		),
		wrap("video_transcode",
			"Transcode a video to a different codec or resolution.",
			map[string]any{
				"src":        map[string]any{"type": "string", "description": "Path to source video"},
				"dest":       map[string]any{"type": "string", "description": "Output filename"},
				"codec":      map[string]any{"type": "string", "description": "Video codec (e.g. libx264, libvpx-vp9)"},
				"resolution": map[string]any{"type": "string", "description": "Target resolution (e.g. 1920x1080, 1280x720)"},
			},
		),
		wrap("video_overlay_text",
			"Burn a text overlay onto a video for a time range.",
			map[string]any{
				"src":      map[string]any{"type": "string", "description": "Path to source video"},
				"dest":     map[string]any{"type": "string", "description": "Output filename"},
				"text":     map[string]any{"type": "string", "description": "Text to overlay"},
				"start":    map[string]any{"type": "string", "description": "When to start showing the text (seconds)"},
				"duration": map[string]any{"type": "string", "description": "How long to show the text (seconds)"},
			},
		),
		wrap("video_overlay_image",
			"Composite an image onto a video for a time range.",
			map[string]any{
				"src":      map[string]any{"type": "string", "description": "Path to source video"},
				"dest":     map[string]any{"type": "string", "description": "Output filename"},
				"overlay":  map[string]any{"type": "string", "description": "Path to overlay image"},
				"position": map[string]any{"type": "string", "description": "Overlay position in x:y pixel format (e.g. 10:10)"},
				"start":    map[string]any{"type": "string", "description": "Start time in seconds"},
				"duration": map[string]any{"type": "string", "description": "Duration to show overlay in seconds"},
			},
		),
		wrap("video_extract_audio",
			"Extract the audio track from a video file.",
			map[string]any{
				"src":  map[string]any{"type": "string", "description": "Path to source video"},
				"dest": map[string]any{"type": "string", "description": "Output audio filename (e.g. audio.mp3)"},
			},
		),
	}
}
