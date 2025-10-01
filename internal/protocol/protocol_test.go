package protocol

import (
	"reflect"
	"testing"
)

func TestProtocolParsing(t *testing.T) {
	tests := map[string]struct {
		buffer       []byte
		expected     Resp
		expectedSize int
	}{
		// Test Cases for Simple strings
		"Partial message":                         {buffer: []byte("+Par"), expected: nil, expectedSize: 0},
		"Full simple string":                      {buffer: []byte("+OK\r\n"), expected: SimpleString{"OK"}, expectedSize: 5},
		"Full, followed by partial simple string": {buffer: []byte("+OK\r\n+Next"), expected: SimpleString{"OK"}, expectedSize: 5},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			frame, frameSize := ExtractFrameFromBuffer(test.buffer)
			if frameSize != test.expectedSize {
				t.Errorf("Incorrect framesize")
			}

			if frame != nil && test.expected != nil && !reflect.DeepEqual(frame, test.expected) {
				t.Errorf("Failed to parse frame correctly")
			}
		})
	}
}
