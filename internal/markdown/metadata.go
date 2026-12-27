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
	settings, err := frontmatterSettings(yamlContent)
	problems := []error{err}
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
	value *yaml.Node // nil if the value is not valid YAML
}

// settingRegex matches a line that starts with one of tdx's own keys.
var settingRegex = regexp.MustCompile(`(?m)^["']?(filter-done|max-visible|show-headings|word-wrap|read-only|manual-save)["']?[ \t]*:(?:[ \t].*)?\r?$`)

// frontmatterSettings lists the top-level keys and values in order. Other
// programs keep their own keys here, and one mistake among them must not switch
// off read-only, so tdx's keys are still read from YAML that does not parse.
func frontmatterSettings(content string) ([]setting, error) {
	var document yaml.Node
	err := yaml.Unmarshal([]byte(content), &document)
	if err == nil {
		return mappingSettings(&document), nil
	}
	var settings []setting
	for _, match := range settingRegex.FindAllStringSubmatch(content, -1) {
		var line yaml.Node
		if yaml.Unmarshal([]byte(match[0]), &line) != nil {
			settings = append(settings, setting{key: match[1]})
			continue
		}
		settings = append(settings, mappingSettings(&line)...)
	}
	return settings, err
}

func mappingSettings(document *yaml.Node) (settings []setting) {
	if len(document.Content) == 0 || document.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	pairs := document.Content[0].Content
	for i := 0; i+1 < len(pairs); i += 2 {
		settings = append(settings, setting{pairs[i].Value, pairs[i+1]})
	}
	return settings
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
	if value == nil {
		return errors.New("not valid YAML")
	}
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
