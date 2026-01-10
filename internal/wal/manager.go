package wal

import (
	"encoding/binary"
	"iter"
	"simpledb/internal/file"
	"sync"
)

type Manager struct {
	fm           *file.Manager
	logFile      string
	logPage      *file.Page
	currentBlock *file.BlockID
	latestLSN    int
	lastSavedLSN int

	mu sync.Mutex
}

func NewManager(fm *file.Manager, logFile string) (*Manager, error) {
	m := &Manager{
		fm: fm, logFile: logFile,
		currentBlock: file.NewBlockID(logFile, 0),
	}

	m.logPage = file.NewPage(m.fm.BlockSize())

	logSize, err := m.fm.GetIndex(m.currentBlock)
	if err != nil {
		return nil, err
	}

	if logSize == 0 {
		// add new block
		_, err := m.logPage.WriteInt(0, m.fm.BlockSize())
		if err != nil {
			return nil, err
		}

		_, err = m.fm.Write(m.currentBlock, m.logPage)
		if err != nil {
			return nil, err
		}

	} else {
		//set current block to new block
		// read the current block
		m.currentBlock = file.NewBlockID(logFile, logSize-1)

		_, err = m.fm.Read(m.currentBlock, m.logPage)
		if err != nil {
			return nil, err
		}
	}

	return m, nil
}

func (m *Manager) Log(record *LogRecord) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// the first 4 bytes of the log page consists of the location of the
	// last record
	offsetBytes := make([]byte, 4)
	m.logPage.Read(0, offsetBytes)
	offset := binary.NativeEndian.Uint32(offsetBytes)

	// capacity is the offset - 4 due to the first 4 bytes
	// being used to hold the next offset
	capacity := int(offset) - 4
	if record.totalLength() > capacity {
		// flush
		err := m.Flush()
		if err != nil {
			return -1, err
		}

		// create new block
		m.logPage = file.NewPage(m.fm.BlockSize())
		m.currentBlock.MoveToNext()

		_, err = m.fm.Write(m.currentBlock, m.logPage)
		if err != nil {
			return -1, err
		}

		// get the boundary
		offset = uint32(m.fm.BlockSize())
		_, err = m.logPage.WriteInt(0, int(offset))
		if err != nil {
			return -1, err
		}
	}

	// get the boundary by taking the offset and subtracting the total length
	recPos := int(offset) - record.totalLength()

	_, err := m.logPage.Write(recPos, record.bytes())
	if err != nil {
		return -1, err
	}

	_, err = m.logPage.WriteInt(0, recPos)
	if err != nil {
		return -1, err
	}

	m.latestLSN++

	return m.latestLSN, nil
}

func (m *Manager) Iterate() (iter.Seq2[*LogRecord, error], error) {
	err := m.Flush()
	if err != nil {
		return nil, err
	}

	block := *m.currentBlock
	page := file.NewPage(m.fm.BlockSize())
	_, err = m.fm.Read(&block, page)

	if err != nil {
		return nil, err
	}

	currentPosBytes := make([]byte, 4)
	page.Read(0, currentPosBytes)
	currentPos := int(binary.NativeEndian.Uint32(currentPosBytes))

	return func(yield func(*LogRecord, error) bool) {
		for currentPos < m.fm.BlockSize() || block.Number() > 0 {
			if (currentPos) == m.fm.BlockSize() {
				block.MoveToPrevious()

				_, err := m.fm.Read(&block, page)

				if err != nil {
					yield(nil, err)
					return
				}

				posBytes := make([]byte, 4)
				page.Read(0, posBytes)
				currentPos = int(binary.NativeEndian.Uint32(posBytes))
			}

			lengthBytes := make([]byte, 4)
			page.Read(currentPos, lengthBytes)
			length := binary.NativeEndian.Uint32(lengthBytes)

			data := make([]byte, length)
			page.Read(currentPos+4, data)

			rec := NewLogRecord(data)

			currentPos = currentPos + rec.totalLength()

			if !yield(rec, nil) {
				return
			}
		}

	}, nil
}

func (m *Manager) Flush() error {
	_, err := m.fm.Write(m.currentBlock, m.logPage)
	if err != nil {
		return err
	}

	m.lastSavedLSN = m.latestLSN

	return nil
}
