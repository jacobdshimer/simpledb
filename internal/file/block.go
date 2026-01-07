package file

type BlockID struct {
	filename string
	number   int64
}

func NewBlockID(filename string, number int64) *BlockID {
	return &BlockID{filename, number}
}

func (b *BlockID) Number() int64 { return b.number }
