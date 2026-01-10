package file

import (
	"os"
	"path/filepath"
	"sync"
)

type Manager struct {
	directory string
	blockSize int
	openFiles map[string]*os.File
	mu        sync.Mutex
}

func NewManager(directory string, blockSize int) *Manager {
	return &Manager{
		directory: directory,
		blockSize: blockSize,
		openFiles: make(map[string]*os.File),
	}
}

// Close all currently opened files
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, f := range m.openFiles {
		if err := f.Close(); err != nil {
			return err
		}
	}

	return nil
}

// Read the contents of the file in the BlockID into the Page
func (m *Manager) Read(blockID *BlockID, page *Page) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	f, err := m.getFile(blockID.filename)
	if err != nil {
		return 0, err
	}

	return f.ReadAt(page.Bytes(), int64(blockID.number*m.blockSize))
}

// Writes the contents of the page into the file within the BlockID
func (m *Manager) Write(blockID *BlockID, page *Page) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	f, err := m.getFile(blockID.filename)
	if err != nil {
		return 0, err
	}

	return f.WriteAt(page.Bytes(), int64(blockID.number*m.blockSize))
}

// getFile either retrieves the file from the cache of files or returns a new one after creating it
func (m *Manager) getFile(filename string) (*os.File, error) {
	f, ok := m.openFiles[filename]
	if !ok {
		// didn't find the file, open one
		path := filepath.Join(m.directory, filename)

		var err error
		// create the file with permissions
		// READ+WRITE
		// create the file if it doesn't exist
		// open for synchronous I/O
		f, err = os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_SYNC, 0666)

		if err != nil {
			return nil, err
		}

		m.openFiles[filename] = f
	}

	return f, nil
}

func (m *Manager) BlockSize() int { return m.blockSize }

// GetIndex retrieves the current index for the file
func (m *Manager) GetIndex(blockID *BlockID) (int, error) {
	f, err := m.getFile(blockID.filename)
	if err != nil {
		return 0, err
	}

	fi, err := f.Stat()
	if err != nil {
		return 0, err
	}

	return int(fi.Size() / int64(m.blockSize)), nil
}
