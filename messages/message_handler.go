package messages

import (
	"encoding/binary"
	"net"

	"google.golang.org/protobuf/proto"
)

type MessageHandler struct {
	conn net.Conn
}

func NewMessageHandler(conn net.Conn) *MessageHandler {
	m := &MessageHandler{
		conn: conn,
	}

	return m
}

func (m *MessageHandler) ReadN(buf []byte) error {
	bytesRead := uint64(0)
	for bytesRead < uint64(len(buf)) {
		n, err := m.conn.Read(buf[bytesRead:])
		if err != nil {
			return err
		}
		bytesRead += uint64(n)
	}
	return nil
}

func (m *MessageHandler) Read(p []byte) (n int, err error) {
	return m.conn.Read(p)
}

func (m *MessageHandler) Write(p []byte) (n int, err error) {
	return m.conn.Write(p)
}

func (m *MessageHandler) WriteN(buf []byte) error {
	bytesWritten := uint64(0)
	for bytesWritten < uint64(len(buf)) {
		n, err := m.conn.Write(buf[bytesWritten:])
		if err != nil {
			return err
		}
		bytesWritten += uint64(n)
	}
	return nil
}

func (m *MessageHandler) Send(wrapper *Wrapper) error {
	serialized, err := proto.Marshal(wrapper)
	if err != nil {
		return err
	}

	prefix := make([]byte, 8)
	binary.LittleEndian.PutUint64(prefix, uint64(len(serialized)))
	if err := m.WriteN(prefix); err != nil {
		return err
	}
	return m.WriteN(serialized)
}

func (m *MessageHandler) Receive() (*Wrapper, error) {
	prefix := make([]byte, 8)
	if err := m.ReadN(prefix); err != nil {
		return nil, err
	}

	payloadSize := binary.LittleEndian.Uint64(prefix)
	payload := make([]byte, payloadSize)
	if err := m.ReadN(payload); err != nil {
		return nil, err
	}

	wrapper := &Wrapper{}
	err := proto.Unmarshal(payload, wrapper)
	return wrapper, err
}

func (m *MessageHandler) Close() {
	m.conn.Close()
}

func (m *MessageHandler) TaskRequest(taskid uint64, chunkData []byte) error {
	msg := Task{TaskId: taskid, ChunkData: chunkData}
	wrapper := &Wrapper{
		Msg: &Wrapper_Task{Task: &msg},
	}
	return m.Send(wrapper)
}

func (m *MessageHandler) SendResult(taskid uint64, urlCounts map[string]uint64, domainCounts map[string]uint64, crawlerCounts map[string]uint64) error {
	msg := Result{TaskId: taskid, UrlCounts: urlCounts, DomainCounts: domainCounts, CrawlerCounts: crawlerCounts}
	wrapper := &Wrapper{
		Msg: &Wrapper_Result{Result: &msg},
	}

	return m.Send(wrapper)
}
