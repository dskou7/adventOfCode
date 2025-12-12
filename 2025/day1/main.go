package main

import (
	"os"
	"strconv"
	"strings"
)

func main() {
	cont, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.TrimSpace(string(cont)), "\r\n")
	inputs := make([]int, len(lines))

	for i, line := range lines {
		//println(line)
		letter := rune(line[0])
		str := line[1:]
		num, err := strconv.Atoi(str)
		if err != nil {
			println("eep")
			panic(err)
		}
		inputs[i] = num
		if letter == 'L' {
			inputs[i] = num * -1
		}
		//println(inputs[i])
	}
	pos := 50
	zeroCount := 0
	for _, input := range inputs {
		//the mothership
		// check direction
		// check magnitude
		//do we pass zero?
		//how many times?
		//did we end on zero
		pos += input
		//println(pos)
		if pos > 99 || pos < 0 {
			pos = pos % 100
		}
		if pos == 0 {
			println("ding")
			zeroCount++
		}
	}

	println(zeroCount)
}

func part1(inputs []int) {
	pos := 50
	zeroCount := 0
}
