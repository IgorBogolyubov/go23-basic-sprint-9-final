package main

// Пишите тесты в этом файле

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	//	var input = map[int]int{0: 0, -1: 0, 1: 1, 1000: 1000, 100000000: 100000000}
	// for i, v := range input {
	// 	massNumb := generateRandomElements(i)
	// 	assert.Equal(t, v, len(massNumb))
	// }
	massNumb := generateRandomElements(0)
	assert.Equal(t, 0, len(massNumb))
	massNumb = generateRandomElements(-1)
	assert.Equal(t, 0, len(massNumb))
	massNumb = generateRandomElements(1)
	assert.Equal(t, 1, len(massNumb))
	massNumb = generateRandomElements(1000)
	assert.Equal(t, 1000, len(massNumb))
	massNumb = generateRandomElements(100_000_000)
	assert.Equal(t, 100000000, len(massNumb))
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
