# QUIC Listener

A simple C2 proof-of-concept built on QUIC to learn how encrypted, multiplexed transport works in offensive security tooling.

This started from [g3tsyst3m's blog post](https://g3tsyst3m.com/encrypted%20shell/Building-an-Encrypted-C2-Implant-Using-QUIC/) about building a QUIC C2 in Python. This is a Go rewrite that goes further: multi-session support, binary protocol, file transfer, and auto-reconnect.

## Why QUIC?

QUIC is a transport protocol that runs on top of UDP. It has TLS 1.3 encryption built in, supports multiple independent streams inside one connection, and completes its handshake in a single round trip instead of TCP's three. Browsers already use it for HTTP/3, so QUIC traffic on port 443 blends in with normal web browsing.

For C2 this means: encrypted by default, fast connection setup, file transfers don't block your shell, and the implant can survive network changes without dropping the session.

## Features

- **QUIC transport** with TLS 1.3 (RFC 9000 via quic-go)
- **ALPN set to `h3`** so traffic looks like HTTP/3
- **Binary framing protocol** - `[4-byte length][1-byte type][payload]`, no text delimiters to signature on
- **Multi-session support** - handle multiple implants, switch between them
- **Remote shell** with `cd` support
- **File upload and download**
- **Auto-reconnect** with jittered intervals when connection drops
- **Jittered beaconing** to avoid fixed-interval detection
- **Self-signed TLS cert** generated in memory at startup, nothing on disk

## Build

```
go build -o bin/server.exe ./server/
go build -ldflags="-s -w" -o bin/implant.exe ./implant/
```

The `-s -w` flags strip debug info and symbol tables from the implant binary.

Before building the implant, edit `serverAddr` in `implant/main.go` to point to your server's IP.

## Usage

Start the server:

```
.\bin\server.exe

[*] QUIC listener started on :4433
[*] Type 'help' for available commands

server>
```

Run the implant on the target (or another terminal for testing):

```
.\bin\implant.exe
```

Back on the server:
<img width="1227" height="997" alt="quic_poc04_first" src="https://github.com/user-attachments/assets/6380a4b1-4729-4ef3-a230-ed111b85fb36" />


Also the reconnect feature
<img width="1904" height="802" alt="quic_poc06_second" src="https://github.com/user-attachments/assets/e420d3ee-58ea-41d2-bf26-f8ba5c80f1cc" />


### WireShark
<img width="1919" height="1007" alt="quic_wireshark_01" src="https://github.com/user-attachments/assets/8717807d-a36c-4984-a6f9-b0698c3167f5" />



### Commands

| Command | Description |
|---------|-------------|
| `sessions` | List connected implants |
| `interact <id>` | Switch to a session |
| `background` | Return to server prompt |
| `upload <local> <remote>` | Push a file to the implant |
| `download <remote> <local>` | Pull a file from the implant |
| `kill <id>` | Terminate a session |
| `exit` | Shut down the server |
| anything else | Runs as a shell command on the implant |

## Project Structure

```
QUIC_Listener/
├── server/
│   └── main.go          QUIC listener, session manager, operator CLI
├── implant/
│   ├── main.go          Connect-back, beacon loop, reconnect logic
│   ├── shell.go         Shell execution with cd support
│   └── transfer.go      File upload/download handling
├── shared/
│   └── protocol.go      Binary message framing, shared by both sides
├── Makefile
├── go.mod
└── README.md
```

## How It Works

```
                        QUIC (UDP 4433)
                     TLS 1.3 Encrypted
    +----------+  <======================>  +----------+
    |          |                             |          |
    |  Server  |                             | Implant  |
    |          |                             |          |
    +----------+                             +----------+
         |                                        |
         |  Wire format per message:              |
         |  [4B length][1B type][payload]         |
         |                                        |
         |  SHELL                                 |
         |  0x01 ShellCmd --------------------->  |
         |  <--------------------  ShellOutput    |  0x02
         |                                        |
         |  UPLOAD (server to implant)            |
         |  0x03 UploadReq -------------------->  |
         |  0x04 UploadData ------------------->  |
         |  0x05 UploadDone ------------------->  |
         |                                        |
         |  DOWNLOAD (implant to server)          |
         |  0x06 DownloadReq ------------------>  |
         |  <-------------------  DownloadData    |  0x07
         |  <-------------------  DownloadDone    |  0x08
         |                                        |
         |  CONTROL                               |
         |  <-------------------------  Beacon    |  0x09
         |  0x0A Exit ----------------------->    |
         |                                        |
```

## Limitations

This is a learning project, not a production tool.

- Single stream per session (multiplexing is in the protocol but not wired up yet)
- No application-layer encryption beyond TLS (AES-GCM envelope planned)
- No persistence on the target
- No proxy or port forwarding
- File paths with spaces won't work in upload/download commands
- Server tracks download state globally, so one download at a time

## Credits

- [g3tsyst3m](https://g3tsyst3m.com/) for the original [Building an Encrypted C2 Implant Using QUIC](https://g3tsyst3m.com/encrypted%20shell/Building-an-Encrypted-C2-Implant-Using-QUIC/) blog post that inspired this project
- [quic-go](https://github.com/quic-go/quic-go) for the Go QUIC implementation (RFC 9000)

