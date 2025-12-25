package p2p

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"libp2p-demo/pkg/protocol"

	"github.com/libp2p/go-libp2p/core/peer"
)

// CallGreet gửi request Greet tới targetID
func (n *Node) CallGreet(ctx context.Context, targetID peer.ID, name string) error {
	// 1. Mở Stream với Protocol cụ thể
	s, err := n.Host.NewStream(ctx, targetID, protocol.GreetProtocolID)
	if err != nil {
		return fmt.Errorf("failed to open stream: %v", err)
	}
	defer s.Close()

	// 2. Gửi Request (Encode JSON)
	req := protocol.GreetRequest{Name: name}
	if err := json.NewEncoder(s).Encode(req); err != nil {
		return fmt.Errorf("failed to send request: %v", err)
	}

    // Đóng chiều ghi để báo hiệu cho server biết đã gửi xong request (giống HTTP body EOF)
    // s.CloseWrite()

	// 3. Đọc Response (Decode JSON)
	var res protocol.GreetResponse
	if err := json.NewDecoder(s).Decode(&res); err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}

	log.Printf("Worker Received Response: %s", res.Message)
	return nil
}
