// This is a single-line comment.
package protocol

import "bytes"

type Resp interface {
}

type SimpleString struct {
	Data string
}

var messageSeparator = "\r\n"
var sepLen = len(messageSeparator)

func ExtractFrameFromBuffer(buffer []byte) (Resp, int) {
	switch b := buffer[0]; b {
	case '+':
		sep := bytes.Index(buffer, []byte{'\r', '\n'})
		if sep == -1 {
			return nil, 0
		}
		return SimpleString{Data: string(buffer[1:sep])}, sep + sepLen
	}
	return nil, 0
}
