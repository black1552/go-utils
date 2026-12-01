package tcp

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/black1552/go-utils/log"
	"github.com/black1552/go-utils/pool"
)

// MessageHandler 消息处理函数类型
type MessageHandler func(conn *TcpConnection, msg *TcpMessage) error

// TCPServer TCP服务器结构
type TCPServer struct {
	Address        string
	Config         *TcpPoolConfig
	Listener       net.Listener
	Connection     *ConnectionPool
	MessageHandler MessageHandler
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
}

// ConnectionPool 连接池结构
type ConnectionPool struct {
	connections map[string]*TcpConnection
	sqlitePool  *pool.SQLitePool
	mutex       sync.RWMutex
	config      *TcpPoolConfig
}

// NewTCPServer 创建一个新的TCP服务器
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
func NewTCPServer(address string, config *TcpPoolConfig) (*TCPServer, error) {
	ctx, cancel := context.WithCancel(context.Background())
	// 初始化SQLite连接池
	sqlitePool, err := pool.NewSQLitePool()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("创建SQLite连接池失败：%w", err)
	}

	connPool := &ConnectionPool{
		connections: make(map[string]*TcpConnection),
		sqlitePool:  sqlitePool,
		config:      config,
	}

	server := &TCPServer{
		Address:    address,
		Config:     config,
		Connection: connPool,
		ctx:        ctx,
		cancel:     cancel,
	}

	return server, nil
}

// SetMessageHandler 设置消息处理函数
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	srv.SetMessageHandler(func(conn *tcp.TcpConnection, msg *tcp.TcpMessage) error {
//		return srv.SendTo(conn.Id, []byte("hello"))
//	})
func (s *TCPServer) SetMessageHandler(handler MessageHandler) {
	s.MessageHandler = handler
}

// Start 启动TCP服务器
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	err := srv.Start()
func (s *TCPServer) Start() error {
	log.Infof("TCP服务器启动中，地址：%s", s.Address)
	listener, err := net.Listen("tcp", s.Address)
	if err != nil {
		return fmt.Errorf("监听TCP地址 %q 失败：%w", s.Address, err)
	}
	s.Listener = listener
	s.wg.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-s.ctx.Done():
					// 服务器已停止，正常退出
				default:
					log.Errorf("TCP服务器接收连接失败：%v", err)
				}
				return
			}
			go s.handleConnection(conn)
		}
	})
	return nil
}

// Stop 停止TCP服务器
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	err := srv.Stop()
func (s *TCPServer) Stop() error {
	log.Info("TCP服务器正在停止...")
	s.cancel()
	if s.Listener != nil {
		if err := s.Listener.Close(); err != nil {
			return err
		}
	}
	s.wg.Wait()
	s.Connection.Clear()
	// 关闭SQLite连接池
	if err := s.Connection.sqlitePool.Close(); err != nil {
		log.Errorf("关闭SQLite连接池失败：%v", err)
		// 不影响服务器停止，仅记录错误
	}
	log.Info("TCP服务器已停止")
	return nil
}

// handleConnection 处理新连接
func (s *TCPServer) handleConnection(conn net.Conn) {
	// 生成连接ID
	connID := fmt.Sprintf("%s_%d", conn.RemoteAddr().String(), time.Now().UnixNano())

	// 创建连接对象
	tcpConn := &TcpConnection{
		Id:        connID,
		Address:   conn.RemoteAddr().String(),
		Server:    Conn{Conn: conn},
		IsActive:  true,
		LastUsed:  time.Now(),
		CreatedAt: time.Now(),
	}

	// 添加到连接池
	s.Connection.Add(tcpConn)
	log.Infof("新连接已建立：%s", connID)

	// 存储到SQLite
	connInfo := &pool.ConnectionInfo{
		ID:        connID,
		Type:      pool.ConnTypeTCP,
		Address:   conn.RemoteAddr().String(),
		IsActive:  true,
		LastUsed:  time.Now(),
		CreatedAt: time.Now(),
		Data: map[string]interface{}{
			"localAddress": conn.LocalAddr().String(),
		},
	}
	if err := s.Connection.sqlitePool.Add(connInfo); err != nil {
		log.Errorf("存储连接到SQLite失败：%v", err)
		// 不影响连接建立，仅记录错误
	}

	// 启动消息接收协程
	go s.receiveMessages(tcpConn)
}

// receiveMessages 接收消息
func (s *TCPServer) receiveMessages(conn *TcpConnection) {
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("接收消息协程发生异常：%v", err)
		}
		s.Connection.Remove(conn.Id)
		err := conn.Server.Close()
		if err != nil {
			return
		}
		// 从SQLite移除
		if err := s.Connection.sqlitePool.Remove(conn.Id); err != nil {
			log.Errorf("从SQLite移除连接失败：%v", err)
			// 不影响连接关闭，仅记录错误
		}
		log.Infof("连接已关闭：%s", conn.Id)
	}()

	buffer := make([]byte, s.Config.BufferSize)
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			// 设置读取超时
			err := conn.Server.SetReadDeadline(time.Now().Add(s.Config.ReadTimeout))
			if err != nil {
				return
			}

			// 读取数据
			n, err := conn.Server.Read(buffer)
			if err != nil {
				log.Errorf("读取连接[%s]数据出错：%v", conn.Id, err)
				return
			}

			if n > 0 {
				// 更新最后使用时间
				now := time.Now()
				conn.Mutex.Lock()
				conn.LastUsed = now
				// 将读取的数据添加到连接的缓冲区
				conn.buffer = append(conn.buffer, buffer[:n]...)
				conn.Mutex.Unlock()

				// 更新SQLite中的连接信息
				connInfo, err := s.Connection.sqlitePool.Get(conn.Id)
				if err == nil && connInfo != nil {
					connInfo.LastUsed = now
					if err := s.Connection.sqlitePool.Update(connInfo); err != nil {
						log.Errorf("更新SQLite连接信息失败：%v", err)
						// 不影响消息处理，仅记录错误
					}
				}

				// 解析消息帧
				s.parseMessageFrames(conn)
			}
		}
	}
}

// parseMessageFrames 解析消息帧
func (s *TCPServer) parseMessageFrames(conn *TcpConnection) {
	conn.Mutex.Lock()
	defer conn.Mutex.Unlock()

	for {
		// 检查缓冲区是否有足够的数据来读取长度前缀
		if len(conn.buffer) < messageLengthPrefixSize {
			// 数据不足，等待下一次读取
			return
		}

		// 读取长度前缀
		length := binary.BigEndian.Uint32(conn.buffer[:messageLengthPrefixSize])

		// 检查缓冲区是否有足够的数据来读取完整的消息
		if len(conn.buffer) < messageLengthPrefixSize+int(length) {
			// 数据不足，等待下一次读取
			return
		}

		// 提取消息数据
		data := conn.buffer[messageLengthPrefixSize : messageLengthPrefixSize+int(length)]

		// 移除已处理的消息数据
		conn.buffer = conn.buffer[messageLengthPrefixSize+int(length):]

		// 创建消息对象
		msg := &TcpMessage{
			Id:        fmt.Sprintf("msg_%d", time.Now().UnixNano()),
			ConnId:    conn.Id,
			Data:      data,
			Timestamp: time.Now(),
			IsSend:    false,
		}

		// 使用独立协程处理消息，避免阻塞读取
		go func(msg *TcpMessage) {
			defer func() {
				if recovered := recover(); recovered != nil {
					log.Errorf("消息处理出错：%v", recovered)
				}
			}()
			if s.MessageHandler != nil {
				if err := s.MessageHandler(conn, msg); err != nil {
					log.Errorf("消息处理出错：%v", err)
				}
			}
		}(msg)
	}
}

// SendTo 发送消息到指定连接
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	err := srv.SendTo("conn-1", []byte("hello"))
func (s *TCPServer) SendTo(connID string, data []byte) error {
	conn := s.Connection.Get(connID)
	if conn == nil {
		return fmt.Errorf("连接不存在：%s", connID)
	}
	return s.sendMessage(conn, data)
}

// SendToAll 发送消息到所有连接
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	err := srv.SendToAll([]byte("hello"))
func (s *TCPServer) SendToAll(data []byte) error {
	conns := s.Connection.GetAll()
	for _, conn := range conns {
		if err := s.sendMessage(conn, data); err != nil {
			log.Errorf("发送消息到连接[%s]失败：%v", conn.Id, err)
			// 继续发送给其他连接
		}
	}
	return nil
}

// sendMessage 发送消息
func (s *TCPServer) sendMessage(conn *TcpConnection, data []byte) error {
	conn.Mutex.Lock()
	defer conn.Mutex.Unlock()

	// 设置写入超时
	err := conn.Server.SetWriteDeadline(time.Now().Add(s.Config.WriteTimeout))
	if err != nil {
		return err
	}

	// 创建消息帧：4字节长度前缀 + 消息数据
	frame := make([]byte, messageLengthPrefixSize+len(data))
	// 写入长度前缀（大端序）
	binary.BigEndian.PutUint32(frame[:messageLengthPrefixSize], uint32(len(data)))
	// 写入消息数据
	copy(frame[messageLengthPrefixSize:], data)

	// 发送数据
	_, err = conn.Server.Write(frame)
	if err != nil {
		return err
	}

	// 更新最后使用时间
	now := time.Now()
	conn.LastUsed = now

	// 更新SQLite中的连接信息
	connInfo, err := s.Connection.sqlitePool.Get(conn.Id)
	if err == nil && connInfo != nil {
		connInfo.LastUsed = now
		if err := s.Connection.sqlitePool.Update(connInfo); err != nil {
			log.Errorf("更新SQLite连接信息失败：%v", err)
			// 不影响消息发送，仅记录错误
		}
	}

	return nil
}

// Kick 强制退出客户端
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	err := srv.Kick("conn-1")
func (s *TCPServer) Kick(connID string) error {
	conn := s.Connection.Get(connID)
	if conn == nil {
		return fmt.Errorf("连接不存在：%s", connID)
	}

	// 关闭连接
	err := conn.Server.Close()
	if err != nil {
		return err
	}
	// 从连接池移除
	s.Connection.Remove(connID)
	// 从SQLite移除
	if err := s.Connection.sqlitePool.Remove(connID); err != nil {
		log.Errorf("从SQLite移除连接失败：%v", err)
		// 不影响连接关闭，仅记录错误
	}

	log.Infof("已强制断开连接：%s", connID)
	return nil
}

// GetAllConnIDs 获取所有在线连接的ID列表
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	ids, err := srv.GetAllConnIDs()
func (s *TCPServer) GetAllConnIDs() ([]string, error) {
	return s.Connection.GetAllConnIDs()
}

// Add 添加连接到连接池
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	srv.Connection.Add(&tcp.TcpConnection{Id: "conn-1"})
func (p *ConnectionPool) Add(conn *TcpConnection) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.connections[conn.Id] = conn
}

// Get 获取连接
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	conn := srv.Connection.Get("conn-1")
func (p *ConnectionPool) Get(connID string) *TcpConnection {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.connections[connID]
}

// GetAll 获取所有连接
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	conns := srv.Connection.GetAll()
func (p *ConnectionPool) GetAll() []*TcpConnection {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	conns := make([]*TcpConnection, 0, len(p.connections))
	for _, conn := range p.connections {
		conns = append(conns, conn)
	}
	return conns
}

// Remove 从连接池移除连接
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	srv.Connection.Remove("conn-1")
func (p *ConnectionPool) Remove(connID string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	delete(p.connections, connID)
}

// Clear 清空连接池
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	srv.Connection.Clear()
func (p *ConnectionPool) Clear() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	for connID, conn := range p.connections {
		err := conn.Server.Close()
		if err != nil {
			return
		}
		delete(p.connections, connID)
	}
}

// Count 获取连接数量
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	n := srv.Connection.Count()
func (p *ConnectionPool) Count() int {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return len(p.connections)
}

// GetAllConnIDs 获取所有在线连接的ID列表
//
// 示例：
//
//	srv, _ := tcp.NewTCPServer("0.0.0.0:8888", &tcp.TcpPoolConfig{})
//	ids, err := srv.Connection.GetAllConnIDs()
func (p *ConnectionPool) GetAllConnIDs() ([]string, error) {
	return p.sqlitePool.GetAllConnIDs()
}
