package handlers

import (
	"fmt"
	"libp2p-demo/pkg/protocol"
)

// GreetHandler xử lý logic chào hỏi
// Input: GreetRequest, Output: GreetResponse
func GreetHandler(req protocol.GreetRequest) (protocol.GreetResponse, error) {
	// Logic: Nếu không có tên thì gọi là Stranger
	name := req.Name
	if name == "" {
		name = "Stranger"
	}

	// Trả về kết quả
	return protocol.GreetResponse{
		Message: fmt.Sprintf("Hello, %s! Welcome to Depin S3.", name),
	}, nil
}
