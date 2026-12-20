package shared

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	MsgShellCmd    byte = 0x01
	MsgShellOutput byte = 0x02

	MsgUploadReq  byte = 0x03
	MsgUploadData byte = 0x04
	MsgUploadDone byte = 0x05

	MsgDownloadReq  byte = 0x06
	MsgDownloadData byte = 0x07
	MsgDownloadDone byte = 0x08

	MsgBeacon byte = 0x09
	MsgExit   byte = 0x0A
)

const MaxMessageSize = 10 * 1024 * 1024

var (
	ErrMessageTooLarge = errors.New("message exceeds max size")
	ErrInvalidMessage  = errors.New("invalid message")
)

type Message struct {
	Type    byte
	Payload []byte
}

func WriteMessage(w io.Writer, msg Message) error {
	length := uint32(len(msg.Payload) + 1)
	if length-1 > MaxMessageSize {
		return ErrMessageTooLarge
	}

	header := make([]byte, 5)
	binary.BigEndian.PutUint32(header[:4], length)
	header[4] = msg.Type

	if _, err := w.Write(header); err != nil {
		return err
	}
	if len(msg.Payload) > 0 {
		if _, err := w.Write(msg.Payload); err != nil {
			return err
		}
	}
	return nil
}

func ReadMessage(r io.Reader) (Message, error) {
	header := make([]byte, 5)
	if _, err := io.ReadFull(r, header); err != nil {
		return Message{}, err
	}

	length := binary.BigEndian.Uint32(header[:4])
	if length == 0 {
		return Message{}, ErrInvalidMessage
	}
	if length-1 > MaxMessageSize {
		return Message{}, ErrMessageTooLarge
	}

	msgType := header[4]
	payload := make([]byte, length-1)
	if len(payload) > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return Message{}, err
		}
	}

	return Message{Type: msgType, Payload: payload}, nil
}
