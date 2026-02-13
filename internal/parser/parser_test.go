package parser_test

import (
	"testing"
	"ytdlp-wrapper/internal/parser"

	"github.com/stretchr/testify/assert"
)

func TestParseEmptyReturnsEmptyArray(t *testing.T) {
	ret, err := parser.Parse("")
	assert.Nil(t, err)
	assert.Equal(t, []parser.Column{}, ret)
}
