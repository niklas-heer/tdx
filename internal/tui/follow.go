package tui

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/niklas-heer/tdx/internal/markdown"
)

// replaceDocument shows a newer version of the open file. The cursor stays on
// the same task and section, so that the next key does not act on another one.
func (m *Model) replaceDocument(next *markdown.FileModel) {
	before, after := newOutline(&m.FileModel), newOutline(next)
	match := matchOutlines(before, after)
	m.SelectedIndex = match.follow(before.tasks, after.tasks, m.SelectedIndex)
	m.SectionCursor = match.follow(before.headings, after.headings, m.SectionCursor)
	m.applyChangedSettings(m.FileModel.Metadata, next.Metadata)
	m.FileModel = *next
	m.RefreshAvailableTags()
	m.InvalidateHeadingsCache()
	m.clearSections()
}

// applyChangedSettings applies the frontmatter settings that differ between two
// versions of the file. The others keep what was chosen in this session.
func (m *Model) applyChangedSettings(old, next *markdown.Metadata) {
	if old == nil {
		old = &markdown.Metadata{}
	}
	if next == nil {
		next = &markdown.Metadata{}
	}
	defaults, flags := m.Config().Defaults, m.Config().Flags
	if changed(old.ReadOnly, next.ReadOnly) {
		m.ReadOnly = flags.ReadOnly || valueOr(next.ReadOnly, defaults.ReadOnly)
	}
	if changed(old.ShowHeadings, next.ShowHeadings) {
		m.ShowHeadings = flags.ShowHeadings || valueOr(next.ShowHeadings, defaults.ShowHeadings)
	}
	if changed(old.FilterDone, next.FilterDone) {
		m.FilterDone = valueOr(next.FilterDone, defaults.FilterDone)
	}
	if changed(old.WordWrap, next.WordWrap) {
		m.WordWrap = valueOr(next.WordWrap, defaults.WordWrap)
	}
	if changed(old.MaxVisible, next.MaxVisible) {
		m.MaxVisibleOverride = valueOr(flags.MaxVisible, valueOr(next.MaxVisible, -1))
	}
	m.InvalidateDocumentTree()
}

func changed[T comparable](a, b *T) bool {
	return (a == nil) != (b == nil) || a != nil && *a != *b
}

func valueOr[T any](value *T, fallback T) T {
	if value == nil {
		return fallback
	}
	return *value
}

// outline is a file as a tree: subsections and tasks under their heading,
// subtasks under their task. Node 0 is the file itself.
type outline struct {
	nodes           []outlineNode
	tasks, headings []int // Node of each task and heading.
}

type outlineNode struct {
	heading  bool
	checked  bool
	text     string
	parent   int
	children []int
}

func newOutline(fm *markdown.FileModel) *outline {
	o := &outline{nodes: []outlineNode{{parent: -1}}}
	add := func(node outlineNode) int {
		o.nodes = append(o.nodes, node)
		index := len(o.nodes) - 1
		o.nodes[node.parent].children = append(o.nodes[node.parent].children, index)
		return index
	}
	headings := fm.GetHeadings()
	var open []int // Headings above the current line.
	section := 0
	enter := func(before int) {
		for ; len(o.headings) < len(headings) && headings[len(o.headings)].BeforeTodoIndex <= before; o.headings = append(o.headings, section) {
			heading := headings[len(o.headings)]
			for len(open) > 0 && headings[open[len(open)-1]].Level >= heading.Level {
				open = open[:len(open)-1]
			}
			parent := 0
			if len(open) > 0 {
				parent = o.headings[open[len(open)-1]]
			}
			open = append(open, len(o.headings))
			section = add(outlineNode{heading: true, text: heading.Text, parent: parent})
		}
	}
	for i, todo := range fm.Todos {
		enter(i)
		parent := section
		if todo.ParentIndex >= 0 && todo.ParentIndex < i {
			parent = o.tasks[todo.ParentIndex]
		}
		o.tasks = append(o.tasks, add(outlineNode{text: todo.Text, checked: todo.Checked, parent: parent}))
	}
	enter(len(fm.Todos))
	return o
}

// outlineMatch pairs the nodes of two versions of a file; -1 means no partner.
type outlineMatch struct {
	old, next    *outline
	toNext       []int
	toOld        []int
	oldID, newID []int // Equal for equal subtrees.
}

func matchOutlines(old, next *outline) *outlineMatch {
	m := &outlineMatch{
		old: old, next: next,
		toNext: slices.Repeat([]int{-1}, len(old.nodes)),
		toOld:  slices.Repeat([]int{-1}, len(next.nodes)),
	}
	ids := map[string]int{}
	m.oldID, m.newID = subtreeIDs(old, ids), subtreeIDs(next, ids)
	m.pair(0, 0)
	m.pairEqual(0)
	// Then the best evidence first: a text that exists only once, a similar text
	// in the same place, an equal text elsewhere, and last the place alone.
	m.pairMoved(true)
	m.pairEdited(false)
	m.pairMoved(false)
	m.pairEdited(true)
	return m
}

// subtreeIDs numbers the nodes so that equal subtrees have equal numbers.
func subtreeIDs(o *outline, ids map[string]int) []int {
	numbers := make([]int, len(o.nodes))
	for i := len(o.nodes) - 1; i >= 0; i-- { // Children follow their parent.
		node := o.nodes[i]
		var key strings.Builder
		for _, child := range node.children {
			key.WriteString(strconv.Itoa(numbers[child]) + ",")
		}
		key.WriteString(strconv.FormatBool(node.heading) + strconv.FormatBool(node.checked) + node.text)
		if _, ok := ids[key.String()]; !ok {
			ids[key.String()] = len(ids)
		}
		numbers[i] = ids[key.String()]
	}
	return numbers
}

func (m *outlineMatch) pair(old, next int) { m.toNext[old], m.toOld[next] = next, old }

// unpaired returns the children of a pair that have no partner yet.
func (m *outlineMatch) unpaired(old int) (before, after []int) {
	for _, child := range m.old.nodes[old].children {
		if m.toNext[child] < 0 {
			before = append(before, child)
		}
	}
	for _, child := range m.next.nodes[m.toNext[old]].children {
		if m.toOld[child] < 0 {
			after = append(after, child)
		}
	}
	return before, after
}

// pairEqual pairs the children of a pair that are unchanged, then those with
// the same text, and goes on below them.
func (m *outlineMatch) pairEqual(old int) {
	before, after := m.unpaired(old)
	m.align(before, after, func(a, b int) bool { return m.oldID[a] == m.newID[b] })
	before, after = m.unpaired(old)
	m.align(before, after, m.sameText)
	for _, child := range m.old.nodes[old].children {
		if m.toNext[child] >= 0 {
			m.pairEqual(child)
		}
	}
}

func (m *outlineMatch) sameText(a, b int) bool {
	x, y := m.old.nodes[a], m.next.nodes[b]
	return x.heading == y.heading && x.text == y.text
}

// alignLimit bounds the comparisons for one list of siblings.
const alignLimit = 1 << 20

// align pairs equal siblings: first in their common order, then moved ones.
func (m *outlineMatch) align(before, after []int, equal func(a, b int) bool) {
	for len(before) > 0 && len(after) > 0 && equal(before[0], after[0]) {
		m.pair(before[0], after[0])
		before, after = before[1:], after[1:]
	}
	for len(before) > 0 && len(after) > 0 && equal(before[len(before)-1], after[len(after)-1]) {
		m.pair(before[len(before)-1], after[len(after)-1])
		before, after = before[:len(before)-1], after[:len(after)-1]
	}
	if len(before)*len(after) > alignLimit {
		return // pairMoved still finds the tasks whose text is unique.
	}
	// The longest common subsequence keeps equal siblings in their order.
	width := len(after) + 1
	longest := make([]int, (len(before)+1)*width)
	for i := len(before) - 1; i >= 0; i-- {
		for j := len(after) - 1; j >= 0; j-- {
			if equal(before[i], after[j]) {
				longest[i*width+j] = longest[(i+1)*width+j+1] + 1
			} else {
				longest[i*width+j] = max(longest[(i+1)*width+j], longest[i*width+j+1])
			}
		}
	}
	for i, j := 0, 0; i < len(before) && j < len(after); {
		switch {
		case equal(before[i], after[j]):
			m.pair(before[i], after[j])
			i, j = i+1, j+1
		case longest[(i+1)*width+j] >= longest[i*width+j+1]:
			i++
		default:
			j++
		}
	}
	for _, a := range before {
		for _, b := range after {
			if m.toNext[a] < 0 && m.toOld[b] < 0 && equal(a, b) {
				m.pair(a, b)
			}
		}
	}
}

// pairMoved pairs nodes that went to another parent. Their text must occur just
// once in each version, or once among the nodes without a partner.
func (m *outlineMatch) pairMoved(unique bool) {
	type key struct {
		heading bool
		text    string
	}
	candidates := func(o *outline, partner []int) map[key][]int {
		found := map[key][]int{}
		for i, node := range o.nodes {
			if unique || partner[i] < 0 {
				k := key{node.heading, node.text}
				found[k] = append(found[k], i)
			}
		}
		return found
	}
	after := candidates(m.next, m.toOld)
	var moved []int
	for k, before := range candidates(m.old, m.toNext) {
		if next := after[k]; len(before) == 1 && len(next) == 1 && m.toNext[before[0]] < 0 && m.toOld[next[0]] < 0 {
			m.pair(before[0], next[0])
			moved = append(moved, before[0])
		}
	}
	slices.Sort(moved)
	for _, node := range moved {
		m.pairEqual(node)
	}
}

// pairEdited pairs siblings whose text changed, the most alike first. With
// byPlace, it also pairs the others in order if as many went as came. Both must
// be next to the same neighbour.
func (m *outlineMatch) pairEdited(byPlace bool) {
	for old := range m.old.nodes { // Parents come first.
		if m.toNext[old] < 0 {
			continue
		}
		before, after := m.unpaired(old)
		if len(before) == 0 || len(after) == 0 {
			continue
		}
		samePlace := m.places(old)
		if len(before)*len(after) <= alignLimit/64 {
			type candidate struct {
				a, b  int
				score float64
			}
			var candidates []candidate
			for _, a := range before {
				for _, b := range after {
					if score := m.likeness(a, b); score >= 0.5 && samePlace(a, b) {
						candidates = append(candidates, candidate{a, b, score})
					}
				}
			}
			slices.SortStableFunc(candidates, func(x, y candidate) int { return cmp.Compare(y.score, x.score) })
			for _, c := range candidates {
				if m.toNext[c.a] < 0 && m.toOld[c.b] < 0 {
					m.pair(c.a, c.b)
				}
			}
			before, after = m.unpaired(old)
		}
		if byPlace && len(before) == len(after) {
			for i := range before {
				if m.old.nodes[before[i]].heading == m.next.nodes[after[i]].heading && samePlace(before[i], after[i]) {
					m.pair(before[i], after[i])
				}
			}
		}
		for _, child := range m.old.nodes[old].children {
			if m.toNext[child] >= 0 {
				m.pairEqual(child)
			}
		}
	}
}

// places tells whether two unpaired children of a pair have the same paired
// sibling, or the same end of the list, directly before or after them.
func (m *outlineMatch) places(old int) func(a, b int) bool {
	next := m.toNext[old]
	type neighbours struct{ before, after int }
	scan := func(children []int, partner func(child int) int) map[int]neighbours {
		found := map[int]neighbours{}
		last := -1
		for _, child := range children {
			if at := partner(child); at >= 0 {
				last = at
			} else {
				found[child] = neighbours{before: last}
			}
		}
		last = -1
		for _, child := range slices.Backward(children) {
			if at := partner(child); at >= 0 {
				last = at
			} else {
				found[child] = neighbours{found[child].before, last}
			}
		}
		return found
	}
	// Name each neighbour by its node in the new version.
	before := scan(m.old.nodes[old].children, func(child int) int {
		if at := m.toNext[child]; at >= 0 && m.next.nodes[at].parent == next {
			return at
		}
		return -1
	})
	after := scan(m.next.nodes[next].children, func(child int) int {
		if at := m.toOld[child]; at >= 0 && m.old.nodes[at].parent == old {
			return child
		}
		return -1
	})
	return func(a, b int) bool {
		return before[a].before == after[b].before || before[a].after == after[b].after
	}
}

// likeness rates from 0 to 1 how much an old and a new sibling look like the
// same one: by the start and end of their text, or by what is below them.
func (m *outlineMatch) likeness(a, b int) float64 {
	x, y := m.old.nodes[a], m.next.nodes[b]
	if x.heading != y.heading {
		return 0
	}
	s, t := []rune(strings.Map(unicode.ToLower, x.text)), []rune(strings.Map(unicode.ToLower, y.text))
	shorter, longer := min(len(s), len(t)), max(len(s), len(t))
	same := 0
	for same < shorter && s[same] == t[same] {
		same++
	}
	for end := 0; same < shorter && s[len(s)-1-end] == t[len(t)-1-end]; end++ {
		same++
	}
	score := 0.0
	if shorter > 0 {
		// Of equally good matches, the one with less added text wins.
		score = 0.99*float64(same)/float64(shorter) + 0.01*float64(same)/float64(longer)
	}
	if len(x.children) > 0 && len(y.children) > 0 {
		texts := map[string]int{}
		for _, child := range x.children {
			texts[m.old.nodes[child].text]++
		}
		shared := 0
		for _, child := range y.children {
			if text := m.next.nodes[child].text; texts[text] > 0 {
				texts[text]--
				shared++
			}
		}
		score = max(score, float64(shared)/float64(max(len(x.children), len(y.children))))
	}
	return score
}

// follow returns where the selected task or heading is now. If it is gone, that
// is the sibling that took its place, else its nearest parent that is left.
func (m *outlineMatch) follow(before, after []int, selected int) int {
	if len(after) == 0 {
		return 0
	}
	if selected < 0 || selected >= len(before) {
		return min(max(selected, 0), len(after)-1)
	}
	heading := m.old.nodes[before[selected]].heading
	for node := before[selected]; node > 0; node = m.old.nodes[node].parent {
		if at := m.position(m.toNext[node], after); at >= 0 {
			return at
		}
		if m.old.nodes[node].heading != heading {
			continue
		}
		siblings := m.old.nodes[m.old.nodes[node].parent].children
		own := slices.Index(siblings, node)
		for _, sibling := range siblings[own+1:] {
			if m.old.nodes[sibling].heading == heading && m.toNext[sibling] >= 0 {
				return m.position(m.toNext[sibling], after)
			}
		}
		for _, sibling := range slices.Backward(siblings[:own]) {
			if m.old.nodes[sibling].heading == heading && m.toNext[sibling] >= 0 {
				return m.position(m.toNext[sibling], after)
			}
		}
	}
	return min(selected, len(after)-1)
}

// position returns the index of a node among the tasks or headings, or that of
// the first task below it if the node is a heading. It is -1 if there is none.
func (m *outlineMatch) position(node int, among []int) int {
	if node < 0 {
		return -1
	}
	at, found := slices.BinarySearch(among, node)
	if found {
		return at
	}
	if at < len(among) {
		for parent := m.next.nodes[among[at]].parent; parent > 0; parent = m.next.nodes[parent].parent {
			if parent == node {
				return at
			}
		}
	}
	return -1
}
