# ai-video-call-go

Zero-dependency Go helper package for building and validating session configurations for [AI Video Call](https://aivideocall.org/) — a browser-based 1-on-1 live AI video and voice call studio for interview coaching, language tutoring, everyday practice, and creative companion video chats.

## Features

- Zero external dependencies (standard library only)
- Privacy-first default configuration (camera off, daily 30s free voice call, zero biometric training, no subscription)
- Typed session modes (`voice`, `video`) and coaching use cases
- Safe URL builder and config validator

## Installation

```bash
go get github.com/tengbot/ai-video-call-go@v0.1.0
```

## Usage

```go
package main

import (
	"fmt"
	aivideocall "github.com/tengbot/ai-video-call-go"
)

func main() {
	cfg := aivideocall.DefaultConfig()
	target, err := aivideocall.BuildURL(cfg)
	if err != nil {
		panic(err)
	}
	fmt.Println(target)
}
```

## Links

- Homepage: [AIVideoCall.org — Free AI Video Call](https://aivideocall.org/)
- Bare URL: https://aivideocall.org/

## License

MIT
