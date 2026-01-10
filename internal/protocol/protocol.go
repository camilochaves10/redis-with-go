// This is a single-line comment.
package protocol

import (
	"bytes"
	"strconv"
)

type Resp interface {
}

type SimpleString struct {
	Data string
}

type Error struct {
	Data string
}

type Integer struct {
	Value int64
}

type BulkString struct {
	Data *string
}

type Array struct {
	Items []Resp
}

func Ptr[T any](t T) *T { return &t }

var messageSeparator = "\r\n"
var sepLen = len(messageSeparator)

func ExtractFrameFromBuffer(buffer []byte) (Resp, int) {
	sep := bytes.Index(buffer, []byte{'\r', '\n'})

	if sep == -1 {
		return nil, 0
	}

	switch b := buffer[0]; b {
	case '+':
		return SimpleString{string(buffer[1:sep])}, sep + sepLen
	case '-':
		return Error{Data: string(buffer[1:sep])}, sep + sepLen
	case ':':
		v, err := strconv.ParseInt(string(buffer[1:sep]), 10, 64)
		if err != nil {
			return nil, 0
		}
		return Integer{Value: v}, sep + sepLen
	case '$':
		l, err := strconv.Atoi(string(buffer[1:sep]))
		if err != nil {
			return nil, 0
		}
		if l == -1 {
			return nil, 5
		}
		if len(buffer) < sep+sepLen {
			return nil, 0
		}
		eom := sep + sepLen + l
		return BulkString{Data: Ptr(string(buffer[sep+2 : eom]))}, eom + sepLen
	case '*':
		l, err := strconv.Atoi(string(buffer[1:sep]))
		if err != nil {
			return nil, 0
		}
		if l == 0 {
			return Array{make([]Resp, 0)}, sep + sepLen
		}
		if l == -1 {
			return nil, sep + sepLen
		}

		items := make([]Resp, 0, l)
		var nextItem Resp
		var length int
		for i := 0; i < l; i++ {
			nextItem, length = ExtractFrameFromBuffer(buffer[sep+2:])
			if nextItem != nil && length > 0 {
				items = append(items, nextItem)
				sep += length
			} else {
				return nil, 0
			}
		}
		return Array{Items: items}, sep + sepLen
	default:
		return nil, 0
	}
}
