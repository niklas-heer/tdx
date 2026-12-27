package markdown

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Metadata represents per-file configuration options from YAML frontmatter
type Metadata struct {
	FilterDone   *bool `yaml:"filter-done,omitempty"`   // Filter out completed tasks
	MaxVisible   *int  `yaml:"max-visible,omitempty"`   // Maximum visible tasks
	ShowHeadings *bool `yaml:"show-headings,omitempty"` // Show headings between tasks
	ReadOnly     *bool `yaml:"read-only,omitempty"`     // Open in read-only mode
	WordWrap     *bool `yaml:"word-wrap,omitempty"`     // Enable word wrapping
}

// frontmatterRegex matches YAML frontmatter at the start of a file
// Format: ---\n...yaml...\n---\n
var frontmatterRegex = regexp.MustCompile(`(?s)^---\s*\n(.*?)\n---\s*\n`)

// ParseMetadata extracts YAML frontmatter from markdown content
// Returns the metadata and the content without frontmatter
func ParseMetadata(content string) (*Metadata, string, error) {
	matches := frontmatterRegex.FindStringSubmatch(content)
	if len(matches) < 2 {
		// No frontmatter found
		return &Metadata{}, content, nil
	}

	yamlContent := matches[1]
	contentWithoutFrontmatter := strings.TrimPrefix(content, matches[0])

	metadata := &Metadata{}
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(yamlContent), &document); err != nil {
		metadata.ReadOnly = protectionInBrokenYAML(yamlContent)
		return metadata, contentWithoutFrontmatter, err
	}
	var settings []setting
	if len(document.Content) > 0 {
		settings = mappingSettings(document.Content[0], map[*yaml.Node]bool{})
	}
	var problems []error
	for _, setting := range settings {
		problems = append(problems, metadata.set(setting.key, setting.value))
	}
	if manualSave := protection(settings, "manual-save"); manualSave != nil {
		metadata.ReadOnly = manualSave // The newer name wins.
	} else {
		metadata.ReadOnly = protection(settings, "read-only")
	}
	return metadata, contentWithoutFrontmatter, errors.Join(problems...)
}

type setting struct {
	key   string
	value *yaml.Node
}

// mappingSettings lists the keys and values of a mapping, and those it takes
// over from others with <<. Its own keys win.
func mappingSettings(node *yaml.Node, seen map[*yaml.Node]bool) (settings []setting) {
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	if node.Kind != yaml.MappingNode || seen[node] {
		return nil
	}
	seen[node] = true
	own := map[string]bool{}
	var merged []*yaml.Node
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		switch {
		case key.Tag != "!!merge":
			settings = append(settings, setting{key.Value, value})
			own[key.Value] = true
		case value.Kind == yaml.SequenceNode:
			merged = append(merged, value.Content...)
		default:
			merged = append(merged, value)
		}
	}
	for _, other := range merged {
		found := mappingSettings(other, seen)
		for _, setting := range found {
			if !own[setting.key] {
				settings = append(settings, setting)
			}
		}
		for _, setting := range found {
			own[setting.key] = true // The first mapping wins.
		}
	}
	return settings
}

var (
	commentRegex    = regexp.MustCompile(`(?m)(?:^|[ \t])#.*$`)
	protectionRegex = regexp.MustCompile(`(read-only|manual-save)["']?\s*:\s*([^\s,}]*)`)
)

// protectionInBrokenYAML looks for read-only and manual-save in frontmatter that
// does not parse. A mistake elsewhere must not open the file to writes, so
// anything but a plain false protects it.
func protectionInBrokenYAML(content string) *bool {
	found := map[string]*bool{}
	for _, match := range protectionRegex.FindAllStringSubmatch(commentRegex.ReplaceAllString(content, ""), -1) {
		on := !strings.EqualFold(match[2], "false")
		if known := found[match[1]]; known == nil || on {
			found[match[1]] = &on
		}
	}
	if manualSave := found["manual-save"]; manualSave != nil {
		return manualSave
	}
	return found["read-only"]
}

// set stores one setting. A value of the wrong type changes nothing.
func (m *Metadata) set(key string, value *yaml.Node) error {
	var err error
	switch key {
	case "filter-done":
		err = decodeSetting(value, &m.FilterDone)
	case "max-visible":
		err = decodeSetting(value, &m.MaxVisible)
	case "show-headings":
		err = decodeSetting(value, &m.ShowHeadings)
	case "word-wrap":
		err = decodeSetting(value, &m.WordWrap)
	case "read-only", "manual-save":
		var ignored *bool // See protection.
		err = decodeSetting(value, &ignored)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return nil
}

func decodeSetting[T any](value *yaml.Node, target **T) error {
	var decoded *T
	if err := value.Decode(&decoded); err != nil {
		return err
	}
	if decoded != nil {
		*target = decoded
	}
	return nil
}

// protection reads read-only or manual-save, which guard the file from writes.
// If the value is unclear, the file stays protected. It is nil if not set.
func protection(settings []setting, key string) *bool {
	var protected *bool
	for _, setting := range settings {
		if setting.key != key {
			continue
		}
		var value *bool
		if decodeSetting(setting.value, &value) != nil {
			on := true
			value = &on
		}
		if value != nil && (protected == nil || *value) {
			protected = value
		}
	}
	return protected
}

// SerializeMetadata adds YAML frontmatter to markdown content
func SerializeMetadata(metadata *Metadata, content string) string {
	// Don't add frontmatter if all fields are nil (no configuration)
	if metadata.IsEmpty() {
		return content
	}

	var buf bytes.Buffer
	buf.WriteString("---\n")

	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(metadata); err != nil {
		// If encoding fails, just return content without frontmatter
		return content
	}
	_ = encoder.Close()

	buf.WriteString("---\n")
	buf.WriteString(content)

	return buf.String()
}

// IsEmpty returns true if all metadata fields are nil
func (m *Metadata) IsEmpty() bool {
	return m.FilterDone == nil &&
		m.MaxVisible == nil &&
		m.ShowHeadings == nil &&
		m.ReadOnly == nil &&
		m.WordWrap == nil
}

// GetBool returns the value of a bool pointer or the default if nil
func (m *Metadata) GetBool(field string, defaultValue bool) bool {
	switch field {
	case "filter-done":
		if m.FilterDone != nil {
			return *m.FilterDone
		}
	case "show-headings":
		if m.ShowHeadings != nil {
			return *m.ShowHeadings
		}
	case "read-only":
		if m.ReadOnly != nil {
			return *m.ReadOnly
		}
	case "word-wrap":
		if m.WordWrap != nil {
			return *m.WordWrap
		}
	}
	return defaultValue
}

// GetInt returns the value of an int pointer or the default if nil
func (m *Metadata) GetInt(field string, defaultValue int) int {
	switch field {
	case "max-visible":
		if m.MaxVisible != nil {
			return *m.MaxVisible
		}
	}
	return defaultValue
}

// Clone isolates per-file settings in document snapshots.
func (m *Metadata) Clone() *Metadata {
	if m == nil {
		return nil
	}
	return &Metadata{FilterDone: copyPointer(m.FilterDone), MaxVisible: copyPointer(m.MaxVisible), ShowHeadings: copyPointer(m.ShowHeadings), ReadOnly: copyPointer(m.ReadOnly), WordWrap: copyPointer(m.WordWrap)}
}
