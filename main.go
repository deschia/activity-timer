package main

import "C"
import (
	"fmt"
	"time"

	"github.com/go-vgo/robotgo"
)

func main() {
	var x, y int
	var active bool
	var lastActive time.Time
	var totalTime time.Duration

	go func() {
		for {
			if active {
				tt := time.Now()
				time.Sleep(500 * time.Millisecond)
				totalTime += time.Since(tt)
				fmt.Println(totalTime)
			}

		}
	}()

	for {
		time.Sleep(100 * time.Millisecond)
		newX, newY := robotgo.Location()
		if newX == x && newY == y {
			if time.Since(lastActive) >= time.Minute {
				active = false
			}
			continue
		}

		x = newX
		y = newY
		lastActive = time.Now()
		active = true
	}
}
