package file

type BlockID struct {
	filename string
	number   int
}

func NewBlockID(filename string, number int) *BlockID {
	return &BlockID{filename, number}
}

func (b *BlockID) Number() int { return b.number }

func (b *BlockID) MoveToNext() {
	b.number++
}

func (b *BlockID) MoveToPrevious() {
	b.number--
}
