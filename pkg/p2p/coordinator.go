package p2p

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"libp2p-demo/pkg/protocol"

	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

// WorkerManager giúp Coordinator quản lý danh sách worker
type WorkerManager struct {
	node  *Node
	peers sync.Map // Map[peer.ID]bool (đơn giản hoá)
}

func NewWorkerManager(n *Node) *WorkerManager {
	wm := &WorkerManager{node: n}

	// Đăng ký nhận thông báo khi có kết nối mới/ngắt kết nối
	n.Host.Network().Notify(&network.NotifyBundle{
		ConnectedF: func(net network.Network, conn network.Conn) {
			pid := conn.RemotePeer()
			wm.peers.Store(pid, true)
			log.Printf("[Event] Worker Connected: %s", pid)

            // DEMO: Gửi ngay một task sau 5 giây worker kết nối
            go wm.DemoSendTask(pid)
		},
		DisconnectedF: func(net network.Network, conn network.Conn) {
			pid := conn.RemotePeer()
			wm.peers.Delete(pid)
			log.Printf("[Event] Worker Disconnected: %s", pid)
		},
	})
	return wm
}

// SendTaskToWorker: Coordinator chủ động gọi xuống Worker
func (wm *WorkerManager) SendTaskToWorker(ctx context.Context, workerID peer.ID, task protocol.TaskRequest) error {
	// Mở stream tới Worker (sử dụng kết nối sẵn có)
	s, err := wm.node.Host.NewStream(ctx, workerID, protocol.TaskProtocolID)
	if err != nil {
		return fmt.Errorf("failed to open stream to worker: %v", err)
	}
	defer s.Close()

	// Gửi Task Request
	if err := json.NewEncoder(s).Encode(task); err != nil {
		return err
	}
    // s.CloseWrite() // Báo hiệu hết phần ghi

	// Đọc Response từ Worker
	var res protocol.TaskResponse
	if err := json.NewDecoder(s).Decode(&res); err != nil {
		return err
	}

	log.Printf("Coordinator received result from %s: %v", workerID, res)
	return nil
}

func (wm *WorkerManager) DemoSendTask(workerID peer.ID) {
    time.Sleep(5 * time.Second) // Đợi worker ổn định
    log.Printf("Coordinator: Sending task to %s...", workerID)

    req := protocol.TaskRequest{
        TaskID:   "TASK-001",
        Action:   "STORE_FILE",
        DataHash: "0x123abc...",
    }

    if err := wm.SendTaskToWorker(context.Background(), workerID, req); err != nil {
        log.Printf("Failed to send task: %v", err)
    }
}
