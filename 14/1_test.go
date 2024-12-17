package main

import (
	. "advent_of_code_2024/helpers"
	"fmt"
	"testing"
)

func TestTask1(t *testing.T) {
	lines := ExtractAllNumbers(ReadAllLinesFromFile("./input.txt"))

	var robots []Point
	var velocities []Point
	for _, numbers := range lines {
		robots = append(robots, Point{numbers[1], numbers[0]})
		velocities = append(velocities, Point{numbers[3], numbers[2]})
	}

	maxX := 101
	maxY := 103
	fmt.Println(robots)
	fmt.Println(velocities)

	for i := 0; i < 100; i++ {
		for j, robot := range robots {
			robot.X += velocities[j].X
			robot.Y += velocities[j].Y

			if robot.X < 0 {
				robot.X = maxX + robot.X
			}
			if robot.Y < 0 {
				robot.Y = maxY + robot.Y
			}
			if robot.X >= maxX {
				robot.X = robot.X - maxX
			}
			if robot.Y >= maxY {
				robot.Y = robot.Y - maxY
			}

			robots[j] = robot
		}
	}
	fmt.Println(robots)

	m := make(map[Point]int)
	for _, robot := range robots {
		m[Point{robot.Y, robot.X}]++
	}

	for y := 0; y < maxY; y++ {
		for x := 0; x < maxX; x++ {
			if y == maxY/2 || x == maxX/2 {
				fmt.Print(". ")
			} else {
				fmt.Print(m[Point{y, x}], " ")
			}
		}
		fmt.Println()
	}

	var quadrants = []int{0, 0, 0, 0}

	for k, v := range m {
		switch {
		case k.Y < maxY/2 && k.X < maxX/2:
			quadrants[0] += v
		case k.Y > maxY/2 && k.X < maxX/2:
			quadrants[1] += v
		case k.Y > maxY/2 && k.X > maxX/2:
			quadrants[2] += v
		case k.Y < maxY/2 && k.X > maxX/2:
			quadrants[3] += v
		}
	}

	fmt.Println(quadrants[0] * quadrants[1] * quadrants[2] * quadrants[3])
}
