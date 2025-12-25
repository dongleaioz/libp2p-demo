package p2p

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"libp2p-demo/pkg/identity"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"

	"libp2p-demo/pkg/handlers"
	"libp2p-demo/pkg/protocol"
	"libp2p-demo/pkg/transport"
)

const ProtocolID = "/depin-s3/1.0.0"

// Node encapsulates the Libp2p host
type Node struct {
	Host    host.Host
	KeyMgr  *identity.KeyManager
	EthAddr string
}

// NewNode initializes a libp2p host with Secp256k1 identity
func NewNode(ctx context.Context, privKeyHex string, port int) (*Node, error) {
	keyMgr := identity.NewKeyManager()

	// 1. Load key
	privKey, err := keyMgr.LoadLibp2pKey(privKeyHex)
	if err != nil {
		return nil, err
	}

	// 2. Derive Eth Address for display/verification
	ethAddr, err := keyMgr.GetEthAddress(privKey.GetPublic())
	if err != nil {
		return nil, err
	}

	// 3. Configure Listening Address
	// 0.0.0.0 listens on all interfaces.
	listenAddr := libp2p.ListenAddrStrings(
		fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", port),
	)

	// 4. Create Host
	h, err := libp2p.New(
		libp2p.Identity(privKey),
		listenAddr,
	)
	if err != nil {
		return nil, err
	}

	return &Node{
		Host:    h,
		KeyMgr:  keyMgr,
		EthAddr: ethAddr,
	}, nil
}

// StartCoordinator sets the stream handler and waits
func (n *Node) StartCoordinator() {
	n.Host.SetStreamHandler(ProtocolID, func(s network.Stream) {
		log.Printf("Coordinator: New connection from %s", s.Conn().RemotePeer())

		// Simple Echo Logic
		buf := make([]byte, 1024)
		for {
			read, err := s.Read(buf)
			if err != nil {
				if err != io.EOF {
					log.Printf("Read error: %v", err)
				}
				return
			}
			msg := string(buf[:read])
			log.Printf("Coordinator Received: %s", msg)

			// Respond
			_, err = s.Write([]byte(fmt.Sprintf("Ack: %s", msg)))
			if err != nil {
				log.Printf("Write error: %v", err)
				return
			}
		}
	})
	log.Println("Coordinator is listening...")
}

// StartWorker connects to a target and sends data
func (n *Node) StartWorker(ctx context.Context, targetAddrStr string) error {
	// Parse the multiaddr
	maddr, err := multiaddr.NewMultiaddr(targetAddrStr)
	if err != nil {
		return fmt.Errorf("invalid multiaddr: %v", err)
	}

	// Extract Peer ID info from Multiaddr
	info, err := peer.AddrInfoFromP2pAddr(maddr)
	if err != nil {
		return fmt.Errorf("could not parse addr info: %v", err)
	}

	// Connect
	log.Printf("Worker: Connecting to %s...", info.ID)
	if err := n.Host.Connect(ctx, *info); err != nil {
		return fmt.Errorf("connection failed: %v", err)
	}

	log.Println("Calling Greet endpoint...")
	if err := n.CallGreet(ctx, info.ID, "Dong Le"); err != nil {
		log.Printf("RPC Call failed: %v", err)
	}

	// Open stream
	s, err := n.Host.NewStream(ctx, info.ID, ProtocolID)
	if err != nil {
		return fmt.Errorf("stream creation failed: %v", err)
	}

	// Send messages in a loop
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		counter := 0

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				msg := fmt.Sprintf("Hello from Worker (Eth: %s) #%d", n.EthAddr, counter)
				log.Printf("Worker Sending: %s", msg)
				_, err := s.Write([]byte(msg))
				if err != nil {
					log.Println("Worker write error:", err)
					return
				}
				counter++
			}
		}
	}()

	// Read responses
	buf := make([]byte, 1024)
	for {
		read, err := s.Read(buf)
		if err != nil {
			return err
		}
		log.Printf("Worker Received: %s", string(buf[:read]))
	}
}

func (n *Node) PrintInfo() {
	fmt.Println("-------------------------------------------------")
	fmt.Printf("Node ID (PeerID): %s\n", n.Host.ID())
	fmt.Printf("ETH Address     : %s\n", n.EthAddr)
	fmt.Printf("Listen Addrs    : %v\n", n.Host.Addrs())
	fmt.Println("-------------------------------------------------")
}

// SetupRoutes giống như việc đăng ký router.GET("/path", handler)
func (n *Node) SetupRoutes() {
	// Đăng ký Greet Handler
	// Sử dụng Generic Wrapper đã viết ở bước 2
	n.Host.SetStreamHandler(
		protocol.GreetProtocolID,
		transport.MakeJSONHandler(handlers.GreetHandler),
	)

	log.Println("Routes registered:")
	log.Printf(" - %s", protocol.GreetProtocolID)
}

func (n *Node) SetupWorkerRoutes() {
	// Worker đăng ký lắng nghe protocol TASK
	n.Host.SetStreamHandler(
		protocol.TaskProtocolID,
		transport.MakeJSONHandler(handlers.TaskHandler),
	)
    log.Println("Worker is ready to receive Tasks via", protocol.TaskProtocolID)
}
