package main

import "time"

// marqueeOffset: kurz warten, nach links laufen, am Ende warten, von vorn.
func marqueeOffset(t time.Duration, over, speed int) int {
	const pause = 800 * time.Millisecond
	run := time.Duration(over) * time.Second / time.Duration(max(1, speed))
	switch t %= run + 2*pause; {
	case t < pause:
		return 0
	case t < pause+run:
		return int((t - pause) * time.Duration(speed) / time.Second)
	default:
		return over
	}
}
