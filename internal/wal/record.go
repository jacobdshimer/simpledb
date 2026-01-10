package wal

import "encoding/binary"

type LogRecord struct {
	data []byte
	size int
}

func NewLogRecord(data []byte) *LogRecord {
	return &LogRecord{data: data, size: len(data)}
}

func (lr *LogRecord) bytes() []byte {
	lengthBytes := make([]byte, 4)
	binary.NativeEndian.PutUint32(lengthBytes, uint32(lr.size))
	return append(lengthBytes, lr.data...)
}

func (lr *LogRecord) totalLength() int {
	return 4 + len(lr.data)
}
