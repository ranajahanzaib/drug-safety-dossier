// Package labels parses Structured Product Label XML into stable sections and
// compares versions with deterministic text normalization.
package labels

import (
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"
)

type node struct {
	Name    string
	Attr    map[string]string
	Content []content
}
type content struct {
	Text  string
	Child *node
}
type Section struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	Text       string `json:"text"`
	Normalized string `json:"normalizedText"`
}
type Change struct {
	Code              string   `json:"code"`
	Name              string   `json:"name"`
	TitleBefore       string   `json:"titleBefore,omitempty"`
	TitleAfter        string   `json:"titleAfter,omitempty"`
	Kind              string   `json:"kind"`
	Priority          string   `json:"priority"`
	Before            string   `json:"before,omitempty"`
	After             string   `json:"after,omitempty"`
	RemovedWords      []string `json:"removedWords,omitempty"`
	AddedWords        []string `json:"addedWords,omitempty"`
	WordDiffTruncated bool     `json:"wordDiffTruncated,omitempty"`
}
type Comparison struct {
	SectionCountBefore int      `json:"sectionCountBefore"`
	SectionCountAfter  int      `json:"sectionCountAfter"`
	ChangedCount       int      `json:"changedCount"`
	Changes            []Change `json:"changes"`
	Algorithm          string   `json:"algorithm"`
}

func Parse(r io.Reader) ([]Section, error) {
	decoder := xml.NewDecoder(r)
	var root *node
	stack := []*node{}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode SPL XML: %w", err)
		}
		switch value := token.(type) {
		case xml.StartElement:
			n := &node{Name: value.Name.Local, Attr: map[string]string{}}
			for _, a := range value.Attr {
				n.Attr[a.Name.Local] = a.Value
			}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.Content = append(parent.Content, content{Child: n})
			} else {
				root = n
			}
			stack = append(stack, n)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Content = append(stack[len(stack)-1].Content, content{Text: string(value)})
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("SPL XML has no document root")
	}
	out := []Section{}
	collectSections(root, &out)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Code == out[j].Code {
			return out[i].Title < out[j].Title
		}
		return out[i].Code < out[j].Code
	})
	return out, nil
}

func collectSections(n *node, out *[]Section) {
	if n.Name == "section" {
		var codeNode, titleNode, textNode *node
		for _, part := range n.Content {
			child := part.Child
			if child == nil {
				continue
			}
			switch child.Name {
			case "code":
				if codeNode == nil {
					codeNode = child
				}
			case "title":
				if titleNode == nil {
					titleNode = child
				}
			case "text":
				if textNode == nil {
					textNode = child
				}
			}
		}
		if codeNode != nil && codeNode.Attr["code"] != "" && textNode != nil {
			code := codeNode.Attr["code"]
			title := ""
			name := codeNode.Attr["displayName"]
			if titleNode != nil {
				title = normalize(flatten(titleNode))
			}
			body := normalize(flatten(textNode))
			if body != "" {
				*out = append(*out, Section{Code: code, Name: name, Title: title, Text: body, Normalized: body})
			}
		}
	}
	for _, part := range n.Content {
		if part.Child != nil {
			collectSections(part.Child, out)
		}
	}
}

func flatten(n *node) string {
	var b strings.Builder
	var walk func(*node)
	walk = func(current *node) {
		if current.Name == "section" && current != n {
			return
		}
		for _, part := range current.Content {
			if part.Child == nil {
				b.WriteString(part.Text)
				continue
			}
			walk(part.Child)
		}
	}
	walk(n)
	return b.String()
}
func normalize(text string) string {
	value := strings.Join(strings.Fields(strings.ReplaceAll(strings.ReplaceAll(text, "\u00a0", " "), "\r", " ")), " ")
	for _, p := range []string{".", ",", ";", ":", "!", "?", ")", "]"} {
		value = strings.ReplaceAll(value, " "+p, p)
	}
	value = strings.ReplaceAll(value, "( ", "(")
	value = strings.ReplaceAll(value, "[ ", "[")
	return value
}

func Compare(before, after []Section) Comparison {
	left := make(map[string]Section, len(before))
	right := make(map[string]Section, len(after))
	for _, section := range before {
		left[section.Code] = section
	}
	for _, section := range after {
		right[section.Code] = section
	}
	codes := map[string]bool{}
	for code := range left {
		codes[code] = true
	}
	for code := range right {
		codes[code] = true
	}
	ordered := make([]string, 0, len(codes))
	for code := range codes {
		ordered = append(ordered, code)
	}
	sort.Strings(ordered)
	result := Comparison{SectionCountBefore: len(before), SectionCountAfter: len(after), Algorithm: "SPL section code matching; whitespace-normalized text; deterministic bounded word LCS v1", Changes: []Change{}}
	for _, code := range ordered {
		old, hasOld := left[code]
		newer, hasNew := right[code]
		if hasOld && hasNew && old.Title == newer.Title && old.Normalized == newer.Normalized {
			continue
		}
		change := Change{Code: code, Priority: priority(old.Name + " " + old.Title + " " + newer.Name + " " + newer.Title)}
		switch {
		case !hasOld:
			change.Kind = "added"
			change.TitleAfter = newer.Title
			change.Name = newer.Name
			change.After = newer.Text
		case !hasNew:
			change.Kind = "removed"
			change.TitleBefore = old.Title
			change.Name = old.Name
			change.Before = old.Text
		default:
			change.Kind = "modified"
			change.TitleBefore = old.Title
			change.TitleAfter = newer.Title
			change.Name = newer.Name
			if change.Name == "" {
				change.Name = old.Name
			}
			change.Before = old.Text
			change.After = newer.Text
			removed, added, truncated := wordDiff(old.Normalized, newer.Normalized, 1500)
			change.RemovedWords = removed
			change.AddedWords = added
			change.WordDiffTruncated = truncated
		}
		result.Changes = append(result.Changes, change)
	}
	result.ChangedCount = len(result.Changes)
	return result
}

func priority(section string) string {
	value := strings.ToUpper(section)
	switch {
	case strings.Contains(value, "BOXED WARNING"), strings.Contains(value, "CONTRAINDICATION"), strings.Contains(value, "WARNINGS AND PRECAUTIONS"):
		return "high"
	case strings.Contains(value, "INDICATION"), strings.Contains(value, "DRUG INTERACTION"), strings.Contains(value, "DOSAGE AND ADMINISTRATION"), strings.Contains(value, "USE IN SPECIFIC POPULATIONS"):
		return "elevated"
	case strings.Contains(value, "ADVERSE REACTION"):
		return "standard"
	case strings.Contains(value, "PRODUCT DATA ELEMENTS"):
		return "informational"
	default:
		return "standard"
	}
}

func wordDiff(before, after string, limit int) (removed, added []string, truncated bool) {
	a := strings.Fields(before)
	b := strings.Fields(after)
	if len(a) > limit || len(b) > limit {
		return nil, nil, true
	}
	cols := len(b) + 1
	table := make([]uint16, (len(a)+1)*cols)
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			index := i*cols + j
			if a[i] == b[j] {
				table[index] = table[(i+1)*cols+j+1] + 1
			} else {
				down := table[(i+1)*cols+j]
				right := table[i*cols+j+1]
				if down > right {
					table[index] = down
				} else {
					table[index] = right
				}
			}
		}
	}
	for i, j := 0, 0; i < len(a) || j < len(b); {
		if i < len(a) && j < len(b) && a[i] == b[j] {
			i++
			j++
			continue
		}
		if i < len(a) && (j == len(b) || table[(i+1)*cols+j] >= table[i*cols+j+1]) {
			removed = append(removed, a[i])
			i++
		} else if j < len(b) {
			added = append(added, b[j])
			j++
		}
	}
	return removed, added, false
}
