package main

func RGB() show {
	frame := make([]pixel, lights)
	return func(yield func([]pixel) bool) {
		for {
			for _, c := range []pixel{red, green, blue} {
				flush(frame, c)
				if !yield(frame) {
					return
				}
			}
		}
	}
}

var Rainbow = RGB
