// This is a single-line comment.
package protocol

type Resp interface {
}

type SimpleString struct {
	Data string
}

func ExtractFrameFromBuffer(buffer []byte) (Resp, int) {
	return nil, 0
}
