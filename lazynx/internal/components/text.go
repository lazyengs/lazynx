package components

type TextOptions struct {
	StartAdornment string
	EndAdornment   string
}

func Text(text string, options TextOptions) string {
	if options.StartAdornment != "" {
		text = options.StartAdornment + " " + text
	}

	if options.EndAdornment != "" {
		text = text + " " + options.EndAdornment
	}

	return text
}
