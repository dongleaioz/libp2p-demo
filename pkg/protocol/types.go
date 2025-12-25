package protocol

// Định nghĩa "Route"
const GreetProtocolID = "/depin/greet/1.0.0"

// Request Model (tương ứng Query Param: ?name=...)
type GreetRequest struct {
	Name string `json:"name"`
}

// Response Model
type GreetResponse struct {
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

const TaskProtocolID = "/depin/task/1.0.0"

type TaskRequest struct {
	TaskID   string `json:"task_id"`
	DataHash string `json:"data_hash"` // Ví dụ: Hash file cần lưu
	Action   string `json:"action"`    // "STORE", "RETRIEVE"
}

type TaskResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
