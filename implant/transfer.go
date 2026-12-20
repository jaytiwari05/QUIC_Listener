package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/quic-go/quic-go"
	"quic_listener/shared"
)

type UploadState struct {
	File     *os.File
	Name     string
	Size     int64
	Received int64
	Done     bool
}

func startUpload(msg shared.Message, stream *quic.Stream) *UploadState {
	parts := strings.SplitN(string(msg.Payload), "|", 2)
	if len(parts) != 2 {
		sendStatus(stream, "[-] Invalid upload request\n")
		return nil
	}

	size, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		sendStatus(stream, "[-] Invalid file size\n")
		return nil
	}

	file, err := os.Create(parts[0])
	if err != nil {
		sendStatus(stream, fmt.Sprintf("[-] Cannot create file: %s\n", err))
		return nil
	}

	return &UploadState{
		File: file,
		Name: parts[0],
		Size: size,
	}
}

func handleUploadChunk(state *UploadState, msg shared.Message, stream *quic.Stream) {
	switch msg.Type {
	case shared.MsgUploadData:
		n, _ := state.File.Write(msg.Payload)
		state.Received += int64(n)

	case shared.MsgUploadDone:
		state.File.Close()
		sendStatus(stream, fmt.Sprintf("[+] Uploaded %d bytes to %s\n", state.Received, state.Name))
		state.Done = true
	}
}

func handleDownload(stream *quic.Stream, remotePath string) {
	file, err := os.Open(remotePath)
	if err != nil {
		shared.WriteMessage(stream, shared.Message{
			Type:    shared.MsgDownloadDone,
			Payload: []byte(err.Error()),
		})
		return
	}
	defer file.Close()

	buf := make([]byte, 4096)
	for {
		n, readErr := file.Read(buf)
		if n > 0 {
			shared.WriteMessage(stream, shared.Message{
				Type:    shared.MsgDownloadData,
				Payload: buf[:n],
			})
		}
		if readErr != nil {
			var errPayload []byte
			if readErr != io.EOF {
				errPayload = []byte(readErr.Error())
			}
			shared.WriteMessage(stream, shared.Message{
				Type:    shared.MsgDownloadDone,
				Payload: errPayload,
			})
			return
		}
	}
}

func sendStatus(stream *quic.Stream, msg string) {
	shared.WriteMessage(stream, shared.Message{
		Type:    shared.MsgShellOutput,
		Payload: []byte(msg),
	})
}
