package day01

import (
	"log"
	"strconv"
)

type Node struct {
	value int
	next  *Node
	prev  *Node
}

type Ring struct {
	head *Node
	tail *Node
	top  *Node
}

func Day01(lines []string, solve func([]string) int) int {
	return solve(lines)
}

func Part1(rotations []string) int {
	ring := InitRing(0, 99)
	ring.SetTop(50)
	count := 0

	for _, rotation := range rotations {
		direction := rotation[0:1]
		clicks, err := strconv.Atoi(rotation[1:])

		if err != nil {
			log.Fatal(err)
		}

		ring.Rotate(direction, clicks)

		if ring.top.value == 0 {
			count++
		}
	}

	return count
}

func Part2(rotations []string) int {
	ring := InitRing(0, 99)
	ring.SetTop(50)
	count := 0

	for _, rotation := range rotations {
		direction := rotation[0:1]
		clicks, err := strconv.Atoi(rotation[1:])

		if err != nil {
			log.Fatal(err)
		}

		for range clicks {
			// Rotate one click at a time so we can check for every 0
			ring.Rotate(direction, 1)

			if ring.top.value == 0 {
				count++
			}
		}
	}

	return count
}

func InitRing(start, end int) Ring {
	ring := Ring{}

	for i := start; i <= end; i++ {
		ring.Append(i)
	}

	return ring
}

func (ring *Ring) Append(value int) {
	node := &Node{
		value: value,
	}

	if ring.head == nil {
		ring.head = node
		ring.top = node
	} else {
		last := ring.tail
		last.next = node
		node.prev = last
	}

	ring.tail = node
	// Point last value to head to complete a ring.
	ring.tail.next = ring.head
	ring.head.prev = ring.tail
}

func (ring *Ring) SetTop(value int) {
	for i := 0; i <= value; i++ {
		if ring.top.value != value {
			ring.top = ring.top.next
		}
	}
}

func (ring *Ring) Rotate(direction string, clicks int) {
	for range clicks {
		switch direction {
		case "L":
			ring.top = ring.top.prev
		case "R":
			ring.top = ring.top.next
		}
	}
}
