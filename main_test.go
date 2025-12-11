package main

// Пишите тесты в этом файле

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	var input = map[int]int{0: 0, -1: 0, 1: 1, 1000: 1000, 100000000: 100000000}
	for i, v := range input {
		massNumb := generateRandomElements(i)
		assert.Equal(t, v, len(massNumb))
	}

}

func TestMaximum(t *testing.T) {
	var inputMass = []int{}
	max := maximum(inputMass)
	assert.Equal(t, 0, max)
	inputMass = append(inputMass, 10)
	max = maximum(inputMass)
	assert.Equal(t, 10, max)
	inputMass = append(inputMass, -10)
	max = maximum(inputMass)
	assert.Equal(t, 10, max)
	inputMass = append(inputMass, 10, 20, 25, 0, 0, 10, 30, 100, -4, 12)
	max = maximum(inputMass)
	assert.Equal(t, 100, max)

}
