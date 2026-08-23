package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaximum(t *testing.T) {
	assert.Equal(t, 5, maximum([]int{1, 2, 3, 4, 5}))
	assert.Equal(t, 5, maximum([]int{5}))
	assert.Equal(t, 0, maximum([]int{}))
	assert.Equal(t, -2, maximum([]int{-5, -2, -4, -10}))
}

func TestGenerateRandomElements(t *testing.T) {
	assert.Len(t, generateRandomElements(0), 0)
	assert.Len(t, generateRandomElements(-1), 0)
	assert.Len(t, generateRandomElements(1), 1)
	assert.Len(t, generateRandomElements(1000), 1000)
}

func TestMaxChunks(t *testing.T) {
	assert.Equal(t, 0, maxChunks([]int{}))
	assert.Equal(t, 0, maxChunks([]int{-1}))
	assert.Equal(t, 1, maxChunks([]int{1}))
	assert.Equal(t, 5, maxChunks([]int{1, 2, 3, 4, 5}))

}
