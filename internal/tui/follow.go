package tui

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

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
	headings := slices.Clone(m.GetHeadings())
	m.FileModel = *next
	m.RefreshAvailableTags()
	m.InvalidateHeadingsCache()
	// Focus and folds refer to headings by position.
	if !sameHeadings(headings, m.GetHeadings()) {
		m.clearSections()
	}
	m.InvalidateDocumentTree()
	m.adjustSelectionForFilter()
}

// applyChangedSettings applies the frontmatter settings that differ between two
// versions of the file, or two files. The others keep what was chosen in this
// session, and so does manual save unless the new version sets it.
func (m *Model) applyChangedSettings(old, next *markdown.Metadata) {
	old, next = cmp.Or(old, &markdown.Metadata{}), cmp.Or(next, &markdown.Metadata{})
	defaults, flags := m.Config().Defaults, m.Config().Flags
	if changed(old.ReadOnly, next.ReadOnly) {
		chosen := m.ReadOnly && !valueOr(old.ReadOnly, defaults.ReadOnly)
		m.ReadOnly = flags.ReadOnly || valueOr(next.ReadOnly, defaults.ReadOnly || chosen)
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

func protectionChanged(old, next *markdown.Metadata) bool {
	return changed(cmp.Or(old, &markdown.Metadata{}).ReadOnly, cmp.Or(next, &markdown.Metadata{}).ReadOnly)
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
	old, next *outline
	toNext    []int
	toOld     []int
	// Numbers that are equal for equal subtrees and for equal texts.
	oldTree, newTree, oldText, newText []int
	// Lowercase texts, made when first compared, and the comparisons left.
	oldLower, newLower map[int][]rune
	budget             int
}

func matchOutlines(old, next *outline) *outlineMatch {
	m := &outlineMatch{
		old: old, next: next,
		toNext: slices.Repeat([]int{-1}, len(old.nodes)),
		toOld:  slices.Repeat([]int{-1}, len(next.nodes)),
	}
	ids := map[string]int{}
	m.oldTree, m.oldText = nodeIDs(old, ids)
	m.newTree, m.newText = nodeIDs(next, ids)
	m.oldLower, m.newLower = map[int][]rune{}, map[int][]rune{}
	m.budget = maxComparisons
	m.pair(0, 0)
	// A task with subtasks that exists just once is itself wherever it is, even
	// if another one with the same text took its place.
	m.pairMovedTrees()
	m.pairEqual(0)
	// Then the best evidence first: a new but very similar text in the same
	// place, a text that exists only once, the subtasks below, a similar text in
	// the same place, an equal text elsewhere, and last the place alone.
	m.pairEdited(0.8, true)
	m.pairMoved(true)
	m.pairParents()
	m.pairEdited(0.5, false)
	m.pairMoved(false)
	m.pairEdited(0, false)
	return m
}

// nodeIDs numbers the nodes so that equal subtrees, and equal texts of the same
// kind, have equal numbers.
func nodeIDs(o *outline, ids map[string]int) (trees, texts []int) {
	number := func(key string) int {
		if _, ok := ids[key]; !ok {
			ids[key] = len(ids)
		}
		return ids[key]
	}
	trees, texts = make([]int, len(o.nodes)), make([]int, len(o.nodes))
	for i := len(o.nodes) - 1; i >= 0; i-- { // Children follow their parent.
		node := o.nodes[i]
		texts[i] = number(strconv.FormatBool(node.heading) + node.text)
		key := strconv.AppendBool(nil, node.checked)
		for _, part := range append([]int{i}, node.children...) {
			id := texts[i]
			if part != i {
				id = trees[part]
			}
			key = strconv.AppendInt(append(key, ','), int64(id), 10)
		}
		trees[i] = number(string(key))
	}
	return trees, texts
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
	m.align(before, after, m.oldTree, m.newTree)
	before, after = m.unpaired(old)
	m.align(before, after, m.oldText, m.newText)
	for _, child := range m.old.nodes[old].children {
		if m.toNext[child] >= 0 {
			m.pairEqual(child)
		}
	}
}

// Limits that keep a reload fast when a large file was rewritten.
const (
	maxEdits       = 1000  // Insertions and deletions in one list of siblings.
	maxComparisons = 50000 // Of similar texts in the whole file.
)

// align pairs siblings with equal IDs: first in their common order, then the
// moved ones.
func (m *outlineMatch) align(before, after, oldID, newID []int) {
	for len(before) > 0 && len(after) > 0 && oldID[before[0]] == newID[after[0]] {
		m.pair(before[0], after[0])
		before, after = before[1:], after[1:]
	}
	for len(before) > 0 && len(after) > 0 && oldID[before[len(before)-1]] == newID[after[len(after)-1]] {
		m.pair(before[len(before)-1], after[len(after)-1])
		before, after = before[:len(before)-1], after[:len(after)-1]
	}
	for _, at := range commonOrder(len(before), len(after), func(i, j int) bool { return oldID[before[i]] == newID[after[j]] }) {
		m.pair(before[at[0]], after[at[1]])
	}
	left := map[int][]int{}
	for _, node := range after {
		if m.toOld[node] < 0 {
			left[newID[node]] = append(left[newID[node]], node)
		}
	}
	for _, node := range before {
		if same := left[oldID[node]]; m.toNext[node] < 0 && len(same) > 0 {
			m.pair(node, same[0])
			left[oldID[node]] = same[1:]
		}
	}
}

// commonOrder returns the pairs of a longest common subsequence of two lists
// with n and k entries. It is Myers' algorithm: fast when few entries differ,
// and without a result when more than maxEdits do.
func commonOrder(n, k int, equal func(i, j int) bool) (pairs [][2]int) {
	limit := min(n+k, maxEdits)
	furthest := make([]int, 2*limit+3) // By diagonal i-j, shifted by limit+1.
	var steps [][]int
	for edits := 0; edits <= limit; edits++ {
		// Only these diagonals matter to the previous step.
		steps = append(steps, slices.Clone(furthest[limit+1-edits:limit+2+edits]))
		for diagonal := -edits; diagonal <= edits; diagonal += 2 {
			at := limit + 1 + diagonal
			i := furthest[at-1] + 1
			if diagonal == -edits || diagonal != edits && furthest[at-1] < furthest[at+1] {
				i = furthest[at+1]
			}
			j := i - diagonal
			for i < n && j < k && j >= 0 && equal(i, j) {
				i, j = i+1, j+1
			}
			furthest[at] = i
			if i < n || j < k {
				continue
			}
			// Walk back from the end.
			i, j = n, k
			for ; edits >= 0; edits-- {
				step := steps[edits] // Diagonal d is at d+edits.
				previousI, previousJ := 0, 0
				if edits > 0 {
					d := i - j
					previous := d - 1
					if d == -edits || d != edits && step[d-1+edits] < step[d+1+edits] {
						previous = d + 1
					}
					previousI = step[previous+edits]
					previousJ = previousI - previous
				}
				for i > previousI && j > previousJ {
					i, j = i-1, j-1
					pairs = append(pairs, [2]int{i, j})
				}
				i, j = previousI, previousJ
			}
			return pairs
		}
	}
	return nil
}

// pairMovedTrees pairs nodes that are the same with everything below them, here
// or under another parent, if nothing else in either version looks like them.
func (m *outlineMatch) pairMovedTrees() {
	find := func(o *outline, trees []int) map[int]int {
		found := map[int]int{}
		for i, node := range o.nodes {
			if len(node.children) == 0 {
				continue
			}
			if _, twice := found[trees[i]]; twice {
				found[trees[i]] = -1
			} else {
				found[trees[i]] = i
			}
		}
		return found
	}
	before, after := find(m.old, m.oldTree), find(m.next, m.newTree)
	for i, tree := range m.oldTree { // Parents come first.
		next, ok := after[tree]
		if ok && next >= 0 && before[tree] == i && m.toNext[i] < 0 && m.toOld[next] < 0 {
			m.pair(i, next)
			m.pairEqual(i)
		}
	}
}

// pairParents pairs nodes whose children all went to the same new parent.
func (m *outlineMatch) pairParents() {
	for i := len(m.old.nodes) - 1; i > 0; i-- { // Children come first.
		node := m.old.nodes[i]
		if m.toNext[i] >= 0 || len(node.children) == 0 {
			continue
		}
		next := -1
		for n, child := range node.children {
			parent := -1
			if at := m.toNext[child]; at >= 0 {
				parent = m.next.nodes[at].parent
			}
			if n > 0 && parent != next || parent <= 0 {
				next = -1
				break
			}
			next = parent
		}
		if next > 0 && m.toOld[next] < 0 && m.next.nodes[next].heading == node.heading {
			m.pair(i, next)
			m.pairEqual(i)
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

// pairEdited pairs siblings whose text changed, the most alike first, if they
// are at least so alike. For 0, it pairs the others in order if as many went as
// came. Both must be next to the same neighbour. With fresh, the new text must
// not have been in the file before, or it is another task that moved.
func (m *outlineMatch) pairEdited(alike float64, fresh bool) {
	known := map[int]bool{}
	if fresh {
		for _, text := range m.oldText {
			known[text] = true
		}
	}
	type candidate struct {
		a, b  int
		score float64
	}
	for old := range m.old.nodes { // Parents come first.
		if m.toNext[old] < 0 {
			continue
		}
		before, after := m.unpaired(old)
		if len(before) == 0 || len(after) == 0 {
			continue
		}
		samePlace := m.places(old)
		var candidates []candidate
		if alike == 0 {
			for i := range before {
				if len(before) == len(after) && m.old.nodes[before[i]].heading == m.next.nodes[after[i]].heading && samePlace(before[i], after[i]) {
					candidates = append(candidates, candidate{a: before[i], b: after[i]})
				}
			}
		} else if m.budget >= len(before)*len(after) {
			m.budget -= len(before) * len(after)
			for _, a := range before {
				for _, b := range after {
					if known[m.newText[b]] || !samePlace(a, b) {
						continue
					}
					if score := m.likeness(a, b); score >= alike {
						candidates = append(candidates, candidate{a, b, score})
					}
				}
			}
			slices.SortStableFunc(candidates, func(x, y candidate) int { return cmp.Compare(y.score, x.score) })
		}
		for _, c := range candidates {
			if m.toNext[c.a] < 0 && m.toOld[c.b] < 0 {
				m.pair(c.a, c.b)
				m.pairEqual(c.a)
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
	s, t := lower(m.oldLower, a, x.text), lower(m.newLower, b, y.text)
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

func lower(known map[int][]rune, node int, text string) []rune {
	runes, ok := known[node]
	if !ok {
		runes = []rune(strings.ToLower(text))
		known[node] = runes
	}
	return runes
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
