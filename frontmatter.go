package elegantpdf

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// frontMatter is the optional YAML block at the top of a document.
type frontMatter struct {
	Title    string `yaml:"title"`
	Subtitle string `yaml:"subtitle"`
	Lang     string `yaml:"lang"`
	Accent   string `yaml:"accent"`
	Footer   string `yaml:"footer"`
	TOC      bool   `yaml:"toc"`
	Meta     fields `yaml:"meta"`
}

// field is one label and value under the title.
type field struct{ Label, Value string }

// fields keeps the order in which the author wrote them, which a map would lose.
type fields []field

func (f *fields) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: meta must be a list of label: value pairs", n.Line)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if v.Kind != yaml.ScalarNode {
			return fmt.Errorf("line %d: meta %q must be plain text", v.Line, k.Value)
		}
		*f = append(*f, field{k.Value, v.Value})
	}
	return nil
}

func splitFrontMatter(src []byte) (frontMatter, []byte, error) {
	var fm frontMatter
	src = bytes.ReplaceAll(bytes.TrimPrefix(src, []byte("\ufeff")), []byte("\r\n"), []byte("\n"))
	rest, ok := bytes.CutPrefix(src, []byte("---\n"))
	if !ok {
		return fm, src, nil
	}
	head, body, ok := bytes.Cut(append([]byte("\n"), rest...), []byte("\n---\n"))
	if !ok {
		return fm, src, nil // a horizontal rule, not front matter
	}
	dec := yaml.NewDecoder(bytes.NewReader(head))
	dec.KnownFields(true)
	if err := dec.Decode(&fm); err != nil {
		return fm, nil, fmt.Errorf("%w: front matter: %w", ErrInvalidDocument, err)
	}
	return fm, body, nil
}
