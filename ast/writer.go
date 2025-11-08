package ast

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Writer handles writing AST nodes back to ICU message format
type Writer struct {
	w io.Writer
}

// NewWriter creates a new Writer that writes to w
func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

// WriteMessage writes a complete message to the writer
func (w *Writer) WriteMessage(msg *Message) error {
	for _, part := range msg.Parts {
		if err := w.writeNode(part); err != nil {
			return err
		}
	}
	return nil
}

// writeNode writes a single node to the writer
func (w *Writer) writeNode(n Node) error {
	switch n := n.(type) {
	case *Text:
		return w.writeText(n)
	case *Placeholder:
		return w.writePlaceholder(n)
	default:
		return fmt.Errorf("unsupported node type: %T", n)
	}
}

func (w *Writer) writeText(t *Text) error {
	_, err := io.WriteString(w.w, escapeText(t.Value))
	return err
}

func (w *Writer) writePlaceholder(p *Placeholder) error {
	// Handle simple placeholder without type or options
	if p.Type == "" && len(p.Args) == 0 && len(p.Options) == 0 && len(p.Cases) == 0 {
		_, err := fmt.Fprintf(w.w, "{%s}", p.Name)
		return err
	}

	parts := []string{"{" + p.Name}

	// Add type if present
	if p.Type != "" {
		parts = append(parts, ", "+p.Type)

		// Special handling for different types
		switch p.Type {
		case "plural", "selectordinal":
			// Handle offset option for plural/selectordinal
			if offset, ok := p.Options["offset"].(int); ok && offset > 0 {
				parts = append(parts, fmt.Sprintf(", offset:%d", offset))
			}

			// Write the type and options
			if _, err := io.WriteString(w.w, strings.Join(parts, "")+" "); err != nil {
				return err
			}

			// Write each case
			for i, c := range p.Cases {
				if i > 0 {
					if _, err := io.WriteString(w.w, " "); err != nil {
						return err
					}
				}

				// Write selector
				selector := c.Selector
				if !c.Explicit {
					selector = " " + selector
				}

				if _, err := io.WriteString(w.w, selector+"{"); err != nil {
					return err
				}

				// Write case value
				if err := w.writeNode(c.Value); err != nil {
					return err
				}

				if _, err := io.WriteString(w.w, "}"); err != nil {
					return err
				}
			}

			// Close the placeholder
			_, err := io.WriteString(w.w, "}")
			return err

		case "select":
			// Write the type
			if _, err := io.WriteString(w.w, strings.Join(parts, "")+", "); err != nil {
				return err
			}

			// Write each case
			first := true
			for _, c := range p.Cases {
				if !first {
					if _, err := io.WriteString(w.w, " "); err != nil {
						return err
					}
				}
				first = false

				// Write selector and value
				if _, err := io.WriteString(w.w, c.Selector+"{"); err != nil {
					return err
				}

				if err := w.writeNode(c.Value); err != nil {
					return err
				}

				if _, err := io.WriteString(w.w, "}"); err != nil {
					return err
				}
			}

			// Close the placeholder
			_, err := io.WriteString(w.w, "}")
			return err

		case "number", "date", "time":
			// Handle number, date, and time functions
			for _, arg := range p.Args {
				parts = append(parts, ", "+arg)
			}

			// Add options
			for k, v := range p.Options {
				switch k {
				case "timeZone", "locale", "style":
					if s, ok := v.(string); ok && s != "" {
						parts = append(parts, fmt.Sprintf(", %s: %s", k, s))
					}
				case "offset":
					if n, ok := v.(int); ok && n > 0 {
						parts = append(parts, fmt.Sprintf(", offset:%d", n))
					}
				default:
					parts = append(parts, fmt.Sprintf(", %s:%v", k, v))
				}
			}

			// Join all parts and write
			if _, err := io.WriteString(w.w, strings.Join(parts, "")); err != nil {
				return err
			}

			// Close the placeholder
			_, err := io.WriteString(w.w, "}")
			return err

		default:
			// Handle custom functions
			for _, arg := range p.Args {
				parts = append(parts, ", "+arg)
			}

			// Add options
			for k, v := range p.Options {
				parts = append(parts, fmt.Sprintf(", %s:%v", k, v))
			}

			// Join all parts and write
			if _, err := io.WriteString(w.w, strings.Join(parts, "")); err != nil {
				return err
			}

			// Close the placeholder
			_, err := io.WriteString(w.w, "}")
			return err
		}
	}

	// Simple placeholder with just name and options
	// Add arguments
	for _, arg := range p.Args {
		parts = append(parts, ", "+arg)
	}

	// Add options
	for k, v := range p.Options {
		parts = append(parts, fmt.Sprintf(", %s:%v", k, v))
	}

	// Join all parts and write
	if _, err := io.WriteString(w.w, strings.Join(parts, "")); err != nil {
		return err
	}

	// Close the placeholder
	_, err := io.WriteString(w.w, "}")
	return err
}

// escapeText escapes special characters in text
func escapeText(s string) string {
	// Replace { with {{ and } with }} to escape them
	return strings.NewReplacer(
		"{", "{{",
		"}", "}}",
	).Replace(s)
}

// escapeAttr escapes special characters in attribute values
func escapeAttr(s string) string {
	// Replace " with &quot; and ' with &apos;
	return strings.NewReplacer(
		"\"", "&quot;",
		"'", "&apos;",
	).Replace(s)
}

// WriteToFile writes the message to a file
func WriteToFile(filename string, msg *Message) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := NewWriter(file)
	return writer.WriteMessage(msg)
}

// String returns the string representation of a message
func String(msg *Message) string {
	var sb strings.Builder
	writer := NewWriter(&sb)
	if err := writer.WriteMessage(msg); err != nil {
		return fmt.Sprintf("<error: %v>", err)
	}
	return sb.String()
}
