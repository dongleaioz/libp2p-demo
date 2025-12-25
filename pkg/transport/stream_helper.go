package transport

import (
	"encoding/json"
	"log"

	"github.com/libp2p/go-libp2p/core/network"
)

// TypedHandlerFunc định nghĩa signature của hàm xử lý logic nghiệp vụ
// T: Request Type, R: Response Type
type TypedHandlerFunc[T any, R any] func(req T) (R, error)

// MakeJSONHandler biến đổi một logic nghiệp vụ thuần túy thành libp2p StreamHandler
// Nó tự động Decode input JSON và Encode output JSON.
func MakeJSONHandler[T any, R any](handler TypedHandlerFunc[T, R]) network.StreamHandler {
	return func(s network.Stream) {
		defer s.Close() // Đóng stream khi xử lý xong (tương tự HTTP request done)

		// 1. Decode Request
		var req T
		decoder := json.NewDecoder(s)
		if err := decoder.Decode(&req); err != nil {
			log.Printf("Handler decode error: %v", err)
			return
		}

		// 2. Execute Business Logic
		res, err := handler(req)

		// 3. Prepare Response Wrapper (nếu muốn xử lý lỗi chung)
		// Ở đây giả sử R là struct response cuối cùng
		if err != nil {
			log.Printf("Handler logic error: %v", err)
			// Tùy design, có thể trả về lỗi qua struct response
		}

		// 4. Encode Response
		encoder := json.NewEncoder(s)
		if err := encoder.Encode(res); err != nil {
			log.Printf("Handler encode error: %v", err)
			return
		}
	}
}
