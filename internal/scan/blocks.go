package scan

import (
	"bytes"

	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

// Reworked is the file of a computed block that is not what frip works out.
type Reworked struct {
	Key, File string
	Content   []byte
	// Err is why the block was left alone.
	Err error
}

// Rework works out again the computed blocks that a repository has, and returns
// those that change. read is a file as it will be, "" when it is not there;
// repository is called only when there is a block.
func Rework(read func(file string) string, repository func() (strand.Repository, error)) ([]Reworked, error) {
	var out []Reworked
	for _, s := range strand.All() {
		for _, b := range strand.Blocks(s) {
			if !b.Computed() || len(strand.Held(s, ".", []string{b.File}, read)) == 0 {
				continue
			}
			re := Reworked{Key: strand.UnitKey(s, b.Name), File: b.File}
			unit := s.(strand.Unitizer).Units([]string{b.File}, stack.Languages())[0]
			old := []byte(read(b.File))
			ours, err := unit.Of(old)
			if err != nil {
				re.Err = err
				out = append(out, re)
				continue
			}
			r, err := repository()
			if err != nil {
				return nil, err
			}
			if text := []byte(b.Text(r)); !bytes.Equal(ours, text) {
				re.Content = unit.In(old, text)
				out = append(out, re)
			}
		}
	}
	return out, nil
}
