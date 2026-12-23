package svg

import (
	"sort"
	"strings"
)

type cssCompound struct {
	Element string
	ID      string
	Classes []string
}

type cssCombinator uint8

const (
	cssDescendant cssCombinator = iota
	cssChild
)

type cssSelector struct {
	Parts []cssCompound
	Links []cssCombinator
}

type cssSpecificity struct {
	IDs, Classes, Elements int
}

func (a cssSpecificity) less(b cssSpecificity) bool {
	if a.IDs != b.IDs {
		return a.IDs < b.IDs
	}
	if a.Classes != b.Classes {
		return a.Classes < b.Classes
	}
	return a.Elements < b.Elements
}

type cssRule struct {
	Selector    cssSelector
	Props       map[string]string
	Specificity cssSpecificity
	Order       int
}

func (p *parserState) collectCSS(node *xmlNode) {
	if node == nil {
		return
	}
	if node.Name == "style" {
		rules := parseCSSRules(node.Text)
		for i := range rules {
			// Document order is global, not reset for each style element.
			rules[i].Order += len(p.cssRules)
		}
		p.cssRules = append(p.cssRules, rules...)
	}
	for _, child := range node.Children {
		p.collectCSS(child)
	}
}

func parseCSSRules(raw string) []cssRule {
	raw = stripCSSComments(raw)
	out := make([]cssRule, 0, 16)
	for _, block := range strings.Split(raw, "}") {
		parts := strings.SplitN(strings.TrimSpace(block), "{", 2)
		if len(parts) != 2 {
			continue
		}
		props := parseStyleDeclarations(parts[1])
		if len(props) == 0 {
			continue
		}
		for _, selRaw := range strings.Split(parts[0], ",") {
			sel, spec, ok := parseSelector(selRaw)
			if !ok {
				continue
			}
			out = append(out, cssRule{Selector: sel, Props: props, Specificity: spec, Order: len(out)})
		}
	}
	return out
}

func stripCSSComments(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		if strings.HasPrefix(raw[i:], "/*") {
			end := strings.Index(raw[i+2:], "*/")
			if end < 0 {
				break
			}
			i += 2 + end + 2
			continue
		}
		b.WriteByte(raw[i])
		i++
	}
	return b.String()
}

func cssNameByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' ||
		b == '-' || b == '_' || b >= 0x80
}

func parseCompound(raw string) (cssCompound, cssSpecificity, bool) {
	var c cssCompound
	var spec cssSpecificity
	i := 0
	if len(raw) == 0 {
		return c, spec, false
	}
	if raw[0] == '*' {
		i++
	} else if raw[0] != '.' && raw[0] != '#' {
		for i < len(raw) && cssNameByte(raw[i]) {
			i++
		}
		if i == 0 {
			return c, spec, false
		}
		c.Element = strings.ToLower(raw[:i])
		spec.Elements++
	}
	for i < len(raw) {
		prefix := raw[i]
		if prefix != '.' && prefix != '#' {
			return c, spec, false
		}
		i++
		start := i
		for i < len(raw) && cssNameByte(raw[i]) {
			i++
		}
		if start == i {
			return c, spec, false
		}
		name := raw[start:i]
		if prefix == '#' {
			if c.ID != "" && c.ID != name {
				return c, spec, false
			}
			c.ID = name
			spec.IDs++
		} else {
			c.Classes = append(c.Classes, name)
			spec.Classes++
		}
	}
	return c, spec, true
}

func parseSelector(raw string) (cssSelector, cssSpecificity, bool) {
	var sel cssSelector
	var spec cssSpecificity
	tokens := strings.Fields(strings.ReplaceAll(strings.TrimSpace(raw), ">", " > "))
	if len(tokens) == 0 || len(tokens) > 64 {
		return sel, spec, false
	}
	next := cssDescendant
	for _, token := range tokens {
		if token == ">" {
			if len(sel.Parts) == 0 || next == cssChild {
				return sel, spec, false
			}
			next = cssChild
			continue
		}
		compound, s, ok := parseCompound(token)
		if !ok {
			return sel, spec, false
		}
		if len(sel.Parts) > 0 {
			sel.Links = append(sel.Links, next)
		}
		sel.Parts = append(sel.Parts, compound)
		spec.IDs += s.IDs
		spec.Classes += s.Classes
		spec.Elements += s.Elements
		next = cssDescendant
	}
	return sel, spec, next != cssChild && len(sel.Parts) > 0
}

func (p *parserState) mergedAttrs(node *xmlNode) map[string]string {
	out := make(map[string]string, len(node.Attrs)+8)
	for k, v := range node.Attrs {
		out[k] = v
	}
	if len(p.cssRules) > 0 {
		matched := make([]cssRule, 0, 8)
		for _, rule := range p.cssRules {
			if cssRuleMatches(rule.Selector, node) {
				matched = append(matched, rule)
			}
		}
		sort.SliceStable(matched, func(i, j int) bool {
			if matched[i].Specificity != matched[j].Specificity {
				return matched[i].Specificity.less(matched[j].Specificity)
			}
			return matched[i].Order < matched[j].Order
		})
		for _, rule := range matched {
			for k, v := range rule.Props {
				out[k] = v
			}
		}
	}
	return out
}

func cssCompoundMatches(sel cssCompound, node *xmlNode) bool {
	if node == nil || node.Name == "__root__" {
		return false
	}
	if sel.Element != "" && node.Name != sel.Element {
		return false
	}
	// SVG ID and class tokens are case-sensitive.
	if sel.ID != "" && strings.TrimSpace(node.Attrs["id"]) != sel.ID {
		return false
	}
	if len(sel.Classes) != 0 {
		have := map[string]bool{}
		for _, c := range strings.Fields(node.Attrs["class"]) {
			have[c] = true
		}
		for _, c := range sel.Classes {
			if !have[c] {
				return false
			}
		}
	}
	return true
}

func cssRuleMatches(sel cssSelector, node *xmlNode) bool {
	if len(sel.Parts) == 0 {
		return false
	}
	type state struct {
		Node *xmlNode
		Part int
	}
	cache := make(map[state]bool)
	seen := make(map[state]bool)
	var match func(*xmlNode, int) bool
	match = func(n *xmlNode, i int) (result bool) {
		if n == nil || !cssCompoundMatches(sel.Parts[i], n) {
			return false
		}
		if i == 0 {
			return true
		}
		key := state{n, i}
		if seen[key] {
			return cache[key]
		}
		seen[key] = true
		defer func() { cache[key] = result }()
		if sel.Links[i-1] == cssChild {
			return match(n.Parent, i-1)
		}
		for parent := n.Parent; parent != nil; parent = parent.Parent {
			if match(parent, i-1) {
				return true
			}
		}
		return false
	}
	return match(node, len(sel.Parts)-1)
}
