package handlers

import (
	"fmt"
	"log"
	"libp2p-demo/pkg/protocol"
)

// TaskHandler: Logic xử lý khi Worker nhận được việc
func TaskHandler(req protocol.TaskRequest) (protocol.TaskResponse, error) {
	log.Printf("Worker received Task [%s]: %s - Hash: %s", req.TaskID, req.Action, req.DataHash)

	// Giả lập xử lý task (ví dụ: lưu file vào ổ cứng)
	// ... logic storage ở đây ...

	return protocol.TaskResponse{
		Success: true,
		Message: fmt.Sprintf("Task %s completed successfully on Worker", req.TaskID),
	}, nil
}
