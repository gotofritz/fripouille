package strand

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Block is a unit that is some lines in a file of the repository's own, for a
// tool that reads one file only. The lines are between two markers that name
// the unit. It belongs to the whole repository, also in a strand whose other
// units belong to components.
type Block struct {
	// Name is the unit's, and File is in the top folder of the repository.
	Name, File string
	key        string
	// empty is a new file, before the block is put in.
	empty string
	// place is where a first block goes in content, and its indentation. It
	// is false when there is no such place.
	place func(content string) (at int, indent string, ok bool)
	// entry is what a line sets, "" for nothing: the block and the rest of the
	// file need it once.
	entry func(line string) string
	// compute is what the block holds in a repository, when frip works that
	// out. Nil for a block with versions.
	compute func(r Repository) string
}

// Computed reports whether frip works out what the block holds. Such a unit has
// no versions, and is not recorded.
func (b Block) Computed() bool { return b.compute != nil }

// Text is what the computed block should hold in r, "" when r needs none.
func (b Block) Text(r Repository) string { return b.compute(r) }

// Computed reports whether the unit of s called name is a computed block.
func Computed(s Strand, name string) bool {
	b, ok := BlockOf(s, name)
	return ok && b.Computed()
}

// Blocks are the units of s that are blocks, sorted by name.
func Blocks(s Strand) []Block {
	b, ok := s.(interface{ Blocks() []Block })
	if !ok {
		return nil
	}
	return b.Blocks()
}

// OfRepository reports whether the unit of s called name belongs to the whole
// repository, and is recorded under component ".".
func OfRepository(s Strand, name string) bool {
	_, block := BlockOf(s, name)
	return block || RepositoryWide(s)
}

// BlockOf is the block that is the unit of s called name, if it is one.
func BlockOf(s Strand, name string) (Block, bool) {
	for _, b := range Blocks(s) {
		if b.Name == name {
			return b, true
		}
	}
	return Block{}, false
}

// Held is files, those of the component comp, without the ones that would have
// a block of s and do not. A block with broken markers counts as there. Units
// needs this of files, because it does not see what is in them.
func Held(s Strand, comp string, files []string, read func(file string) string) []string {
	blocks := Blocks(s)
	if len(blocks) == 0 {
		return files
	}
	return slices.DeleteFunc(slices.Clone(files), func(f string) bool {
		return slices.ContainsFunc(blocks, func(b Block) bool {
			if b.File != f {
				return false
			}
			_, there, err := findBlock(read(f), b.key)
			return comp != "." || !there && err == nil
		})
	})
}

// Broken says, by file, what is wrong with the markers in files, those of
// component ".".
func Broken(s Strand, files []string, read func(file string) string) map[string]string {
	out := map[string]string{}
	for _, b := range Blocks(s) {
		if !contains(files, b.File) {
			continue
		}
		if _, _, err := findBlock(read(b.File), b.key); err != nil {
			out[b.File] = err.Error()
		}
	}
	return out
}

// Put adds a first block with text to content, which has none, and changes no
// line that is there. It is false when there is no place for one.
func (b Block) Put(content, text string) (string, bool) {
	if content == "" {
		content = b.empty
	}
	at, indent, ok := b.place(content)
	if !ok {
		return content, false
	}
	block := b.Lines(indent, text)
	above, below := content[:at], content[at:]
	if above != "" && !strings.HasSuffix(above, "\n") {
		above += "\n"
	}
	if above == "" && below != "" {
		block += "\n"
	}
	return above + withEnds(block, content) + below, true
}

// Lines is the block with its markers, for a version's text.
func (b Block) Lines(indent, text string) string {
	return indentBy(indent, "# frip:begin "+b.key+"\n"+text+"# frip:end "+b.key+"\n")
}

// Repeats lists the lines, or what they set, that are both in content's block
// and outside it.
func (b Block) Repeats(content string) []string {
	bl, there, err := findBlock(content, b.key)
	if err != nil || !there {
		return nil
	}
	shared := map[string]bool{}
	for _, line := range normalise(content[bl.start:bl.end]) {
		if e := b.entry(line); e != "" {
			shared[strings.Trim(e, "/")] = true
		}
	}
	var out []string
	for _, line := range normalise(content[:bl.start] + content[bl.end:]) {
		if e := b.entry(line); e != "" && shared[strings.Trim(e, "/")] && !contains(out, e) {
			out = append(out, e)
		}
	}
	return out
}

// Of is the part of content, one of the unit's files in a repository, that a
// version of the unit holds: for a block, its lines without the indentation
// they share.
func (u Unit) Of(content []byte) ([]byte, error) {
	if u.Block == "" {
		return content, nil
	}
	text := string(content)
	b, there, err := findBlock(text, u.Block)
	switch {
	case err != nil:
		return nil, fmt.Errorf("%s: %w", u.Main, err)
	case !there:
		return nil, fmt.Errorf("%s has no block %s", u.Main, u.Block)
	}
	lines := strings.SplitAfter(strings.ReplaceAll(text[b.start:b.end], "\r\n", "\n"), "\n")
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			lines[i] = strings.TrimLeft(l, " \t")
		} else {
			lines[i] = strings.TrimPrefix(l, b.indent)
		}
	}
	return []byte(strings.Join(lines, "")), nil
}

// In is content, one of the unit's files in a repository, with part as what a
// version of the unit holds. All else in the file stays.
func (u Unit) In(content, part []byte) []byte {
	if u.Block == "" {
		return part
	}
	text := string(content)
	b, there, err := findBlock(text, u.Block)
	if err != nil || !there {
		return content
	}
	marker := text[strings.LastIndex(text[:b.start-1], "\n")+1:]
	return []byte(text[:b.start] + withEnds(indentBy(b.indent, string(part)), marker) + text[b.end:])
}

// Line is how many lines of content are above the first of the unit's.
func (u Unit) Line(content []byte) int {
	if u.Block == "" {
		return 0
	}
	b, _, _ := findBlock(string(content), u.Block) //nolint:errcheck // without a block there is nothing above it
	return strings.Count(string(content[:b.start]), "\n")
}

// found is where the lines between two markers are, without the markers.
type found struct {
	start, end int
	// indent is what the lines share, or the marker's when there are none.
	indent string
}

// findBlock finds the block of the unit called key. It is an error when a
// marker lacks its other half, or when there are two blocks.
func findBlock(content, key string) (found, bool, error) {
	begin, end := "# frip:begin "+key, "# frip:end "+key
	var b found
	first, open := 0, false // the line of the block's begin, and whether it lacks its end
	at := 0
	for i, line := range strings.SplitAfter(content, "\n") {
		switch strings.TrimSpace(line) {
		case begin:
			if first > 0 {
				return found{}, false, fmt.Errorf("it has more than one block, at lines %d and %d: %s", first, i+1, key)
			}
			first, open = i+1, true
			b.start, b.indent = at+len(line), indentOf(line)
		case end:
			if !open {
				return found{}, false, fmt.Errorf("%s at line %d has no %s", end, i+1, begin)
			}
			b.end, open = at, false
		}
		at += len(line)
	}
	if open {
		return found{}, false, fmt.Errorf("%s at line %d has no %s", begin, first, end)
	}
	if first == 0 {
		return found{}, false, nil
	}
	shared, some := "", false
	for _, line := range strings.Split(content[b.start:b.end], "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if in := indentOf(line); !some {
			shared, some = in, true
		} else {
			for !strings.HasPrefix(in, shared) {
				shared = shared[:len(shared)-1]
			}
		}
	}
	if some {
		b.indent = shared
	}
	return b, true, nil
}

func indentOf(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
}

// indentBy puts indent before every line of text that is not empty.
func indentBy(indent, text string) string {
	lines := strings.SplitAfter(text, "\n")
	for i, l := range lines {
		if strings.TrimSpace(l) != "" {
			lines[i] = indent + l
		}
	}
	return strings.Join(lines, "")
}

// withEnds is text with the line ends that content has on its first line.
func withEnds(text, content string) string {
	if first, _, _ := strings.Cut(content, "\n"); strings.HasSuffix(first, "\r") {
		return strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

// atTop is the place of a block whose lines the repository's own can undo.
func atTop(string) (int, string, bool) { return 0, "", true }

// below is the place of the first items of the list called name, a key at the
// margin of a YAML file.
func below(name string) func(content string) (int, string, bool) {
	key := regexp.MustCompile(`(?m)^` + name + `:[ \t]*(#.*)?\r?$`)
	return func(content string) (int, string, bool) { return firstItem(content, key.FindStringIndex(content)) }
}

func firstItem(content string, key []int) (int, string, bool) {
	if key == nil {
		return 0, "", false
	}
	at := len(content)
	if end := strings.Index(content[key[0]:], "\n"); end >= 0 {
		at = key[0] + end + 1
	}
	for _, line := range normalise(content[at:]) {
		text := strings.TrimSpace(line)
		if strings.HasPrefix(text, "-") {
			return at, indentOf(line), true
		}
		if text != "" && !strings.HasPrefix(text, "#") {
			break // the next key: the list is empty
		}
	}
	return at, "  ", true
}

// ignorePattern is the pattern in a line of .gitignore.
func ignorePattern(line string) string {
	if strings.HasPrefix(line, "#") {
		return ""
	}
	return line
}

// hookID is the hook that a line of .pre-commit-config.yaml starts.
func hookID(line string) string {
	m := regexp.MustCompile(`^\s*-\s+id:\s*["']?([\w.-]+)`).FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	return m[1]
}
