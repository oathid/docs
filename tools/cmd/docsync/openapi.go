package main

import (
	"fmt"
	"regexp"
	"strings"

	yaml "go.yaml.in/yaml/v3"
)

// spec is one parsed OpenAPI document.
type spec struct {
	name   string // flow, admin, events or hooks
	root   *yaml.Node
	source source
	path   string
}

var httpMethods = []string{"get", "put", "post", "patch", "delete", "head", "options", "trace"}

// typesPage is the page of the schemas in components. A tag must not have this name.
const typesPage = "types.md"

// renderSpec makes the pages of one OpenAPI document: _index.md, one page
// for each tag (paths) or the webhooks on _index.md, and types.md.
func renderSpec(name, dir string, data []byte, s source, p string) (map[string][]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("not an OpenAPI document")
	}
	sp := &spec{name: name, root: doc.Content[0], source: s, path: p}
	if v := str(sp.root, "openapi"); !strings.HasPrefix(v, "3.1") {
		return nil, fmt.Errorf("OpenAPI version %q: docsync supports 3.1", v)
	}
	pages := map[string][]byte{}
	fm := func(title string, weight int, description string) frontMatter {
		return frontMatter{title: title, weight: weight, description: description, source: s, path: p}
	}
	summary := sentence(str(get(sp.root, "info"), "summary"))
	title := specTitle(sp)
	if get(sp.root, "paths") != nil {
		ops := sp.operations()
		tags := sp.tags(ops)
		pages["_index.md"] = page(fm(title, specWeight(name), summary), sp.pathsIndex(ops, tags))
		for i, t := range tags {
			if t.name+".md" == typesPage || t.name == "_index" {
				return nil, fmt.Errorf("the tag %q has the same page as the types: rename the tag or change typesPage", t.name)
			}
			pages[t.name+".md"] = page(fm(humanize(t.name), i+1, t.description), sp.tagPage(t, ops))
		}
	} else {
		pages["_index.md"] = page(fm(title, specWeight(name), summary), sp.webhooksIndex())
	}
	if schemas := get(get(sp.root, "components"), "schemas"); schemas != nil {
		pages[typesPage] = page(fm("Types", 100, fmt.Sprintf("The types of the %s, from the schemas of its OpenAPI document.", title)), sp.schemasPage(schemas))
	}
	return pages, nil
}

func specWeight(name string) int {
	return map[string]int{"flow": 1, "admin": 2, "events": 3, "hooks": 4}[name]
}

func specTitle(sp *spec) string {
	t := strings.TrimSpace(strings.TrimPrefix(str(get(sp.root, "info"), "title"), "OathID "))
	if t == "" {
		return sp.name
	}
	return strings.ToUpper(t[:1]) + t[1:]
}

// The YAML helpers follow aliases (&anchor and *alias).

func deref(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

func get(n *yaml.Node, key string) *yaml.Node {
	n = deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return deref(n.Content[i+1])
		}
	}
	return nil
}

type pair struct {
	key string
	val *yaml.Node
}

func pairs(n *yaml.Node) []pair {
	n = deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	var ps []pair
	for i := 0; i+1 < len(n.Content); i += 2 {
		ps = append(ps, pair{n.Content[i].Value, deref(n.Content[i+1])})
	}
	return ps
}

func items(n *yaml.Node) []*yaml.Node {
	n = deref(n)
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	out := make([]*yaml.Node, len(n.Content))
	for i, c := range n.Content {
		out[i] = deref(c)
	}
	return out
}

func str(n *yaml.Node, key string) string {
	v := get(n, key)
	if v == nil || v.Kind != yaml.ScalarNode {
		return ""
	}
	return v.Value
}

// resolve follows a local $ref. It returns the target and the last part of
// the reference, or the node itself and "".
func (sp *spec) resolve(n *yaml.Node) (*yaml.Node, string) {
	n = deref(n)
	for depth := 0; depth < 10; depth++ {
		ref := str(n, "$ref")
		if ref == "" || !strings.HasPrefix(ref, "#/") {
			return n, ""
		}
		target := sp.root
		parts := strings.Split(ref[2:], "/")
		for _, part := range parts {
			part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
			target = get(target, part)
		}
		if target == nil {
			return n, ""
		}
		if str(target, "$ref") == "" {
			return target, parts[len(parts)-1]
		}
		n = target
	}
	return n, ""
}

// operation is one method of one path.
type operation struct {
	method string
	path   string
	node   *yaml.Node
	params []*yaml.Node
	tag    string
	id     string
}

func (sp *spec) operations() []operation {
	var ops []operation
	for _, pp := range pairs(get(sp.root, "paths")) {
		item, _ := sp.resolve(pp.val)
		pathParams := items(get(item, "parameters"))
		for _, m := range httpMethods {
			op := get(item, m)
			if op == nil {
				continue
			}
			tag := "other"
			if t := items(get(op, "tags")); len(t) > 0 {
				tag = t[0].Value
			}
			id := str(op, "operationId")
			if id == "" {
				id = m + " " + pp.key
			}
			ops = append(ops, operation{
				method: strings.ToUpper(m),
				path:   pp.key,
				node:   op,
				params: sp.mergeParams(pathParams, items(get(op, "parameters"))),
				tag:    tag,
				id:     id,
			})
		}
	}
	return ops
}

// mergeParams lets an operation parameter replace a path parameter with the
// same name and location.
func (sp *spec) mergeParams(pathParams, opParams []*yaml.Node) []*yaml.Node {
	key := func(n *yaml.Node) string {
		r, _ := sp.resolve(n)
		return str(r, "in") + ":" + str(r, "name")
	}
	var out []*yaml.Node
	seen := map[string]bool{}
	for _, n := range opParams {
		seen[key(n)] = true
	}
	for _, n := range pathParams {
		if !seen[key(n)] {
			out = append(out, n)
		}
	}
	return append(out, opParams...)
}

type tag struct {
	name        string
	description string
}

// tags gives the tags in the order of the document, and then the tags that
// only the operations name.
func (sp *spec) tags(ops []operation) []tag {
	used := map[string]bool{}
	for _, op := range ops {
		used[op.tag] = true
	}
	var ts []tag
	seen := map[string]bool{}
	for _, t := range items(get(sp.root, "tags")) {
		name := str(t, "name")
		if used[name] && !seen[name] {
			ts = append(ts, tag{name, str(t, "description")})
			seen[name] = true
		}
	}
	for _, op := range ops {
		if !seen[op.tag] {
			ts = append(ts, tag{name: op.tag})
			seen[op.tag] = true
		}
	}
	return ts
}

func (sp *spec) pathsIndex(ops []operation, tags []tag) string {
	var b strings.Builder
	sp.writeInfo(&b)
	if servers := items(get(sp.root, "servers")); len(servers) > 0 {
		b.WriteString("## Servers {#servers}\n\n")
		b.WriteString("| URL | Description |\n|---|---|\n")
		for _, s := range servers {
			fmt.Fprintf(&b, "| `%s` | %s |\n", str(s, "url"), cell(str(s, "description")))
		}
		b.WriteString("\n")
		for _, s := range servers {
			for _, v := range pairs(get(s, "variables")) {
				fmt.Fprintf(&b, "The variable `{%s}` is %s Default: `%s`.\n\n", v.key, sentence(lowerFirst(str(v.val, "description"))), str(v.val, "default"))
			}
		}
	}
	sp.writeSecuritySchemes(&b)
	b.WriteString("## Operations {#operations}\n\n")
	b.WriteString("| Operation | Method and path |\n|---|---|\n")
	for _, t := range tags {
		for _, op := range ops {
			if op.tag == t.name {
				fmt.Fprintf(&b, "| [%s](%s.md#%s) | `%s %s` |\n", cell(opSummary(op)), t.name, anchor(op.id), op.method, op.path)
			}
		}
	}
	b.WriteString("\n")
	sp.writeDownload(&b)
	return b.String()
}

func (sp *spec) writeInfo(b *strings.Builder) {
	info := get(sp.root, "info")
	if s := str(info, "summary"); s != "" {
		b.WriteString(sentence(s) + "\n\n")
	}
	if d := str(info, "description"); d != "" {
		b.WriteString(strings.TrimSpace(d) + "\n\n")
	}
	if v := str(info, "version"); v != "" {
		fmt.Fprintf(b, "Version of the document: `%s`.\n\n", v)
	}
}

func (sp *spec) writeDownload(b *strings.Builder) {
	file := sp.path[strings.LastIndex(sp.path, "/")+1:]
	b.WriteString("## Download {#download}\n\n")
	fmt.Fprintf(b, "{{< openapi-download file=%q >}}\n", file)
}

func (sp *spec) writeSecuritySchemes(b *strings.Builder) {
	schemes := pairs(get(get(sp.root, "components"), "securitySchemes"))
	if len(schemes) == 0 {
		return
	}
	b.WriteString("## Authentication {#authentication}\n\n")
	for _, s := range schemes {
		n, _ := sp.resolve(s.val)
		fmt.Fprintf(b, "### `%s` {#security-%s}\n\n", s.key, anchor(s.key))
		fmt.Fprintf(b, "Type: %s.\n\n", schemeType(n))
		if d := str(n, "description"); d != "" {
			b.WriteString(strings.TrimSpace(d) + "\n\n")
		}
	}
	if global := get(sp.root, "security"); global != nil {
		fmt.Fprintf(b, "Unless an operation gives a different value, the authentication is: %s.\n\n", securityText(global, ""))
	}
}

func schemeType(n *yaml.Node) string {
	switch str(n, "type") {
	case "apiKey":
		return fmt.Sprintf("API key in the %s `%s`", str(n, "in"), str(n, "name"))
	case "http":
		t := "HTTP " + str(n, "scheme")
		if f := str(n, "bearerFormat"); f != "" {
			t += " (" + f + ")"
		}
		return t
	case "oauth2":
		return "OAuth 2.0"
	case "openIdConnect":
		return "OpenID Connect"
	case "mutualTLS":
		return "Mutual TLS"
	}
	return str(n, "type")
}

// securityText gives the security requirements as text. Each item of the
// list is an alternative. The schemes in one item apply together.
func securityText(n *yaml.Node, page string) string {
	reqs := items(n)
	if len(reqs) == 0 {
		return "none"
	}
	var alts []string
	for _, r := range reqs {
		var all []string
		for _, p := range pairs(r) {
			all = append(all, fmt.Sprintf("[`%s`](%s#%s)", p.key, page, "security-"+anchor(p.key)))
		}
		if len(all) == 0 {
			alts = append(alts, "none")
			continue
		}
		alts = append(alts, strings.Join(all, " and "))
	}
	return strings.Join(alts, " or ")
}

func opSummary(op operation) string {
	if s := str(op.node, "summary"); s != "" {
		return s
	}
	return op.method + " " + op.path
}

func (sp *spec) tagPage(t tag, ops []operation) string {
	var b strings.Builder
	if t.description != "" {
		b.WriteString(sentence(t.description) + "\n\n")
	}
	for _, op := range ops {
		if op.tag != t.name {
			continue
		}
		id := anchor(op.id)
		fmt.Fprintf(&b, "## %s {#%s}\n\n", opSummary(op), id)
		fmt.Fprintf(&b, "`%s %s`\n\n", op.method, op.path)
		if d := str(op.node, "description"); d != "" {
			b.WriteString(strings.TrimSpace(d) + "\n\n")
		}
		if get(op.node, "deprecated") != nil && str(op.node, "deprecated") == "true" {
			b.WriteString("This operation is deprecated.\n\n")
		}
		sec := get(op.node, "security")
		if sec == nil {
			sec = get(sp.root, "security")
		}
		if sec != nil {
			fmt.Fprintf(&b, "Authentication: %s.\n\n", securityText(sec, "_index.md"))
		}
		sp.writeParams(&b, op.params, id)
		if rb := get(op.node, "requestBody"); rb != nil {
			sp.writeRequestBody(&b, rb, id)
		}
		sp.writeResponses(&b, get(op.node, "responses"), id)
	}
	return b.String()
}

func (sp *spec) writeParams(b *strings.Builder, params []*yaml.Node, id string) {
	if len(params) == 0 {
		return
	}
	fmt.Fprintf(b, "### Parameters {#%s-parameters}\n\n", id)
	b.WriteString("| Name | In | Type | Required | Description |\n|---|---|---|---|---|\n")
	for _, raw := range params {
		p, _ := sp.resolve(raw)
		req := "No"
		if str(p, "required") == "true" {
			req = "Yes"
		}
		schema := get(p, "schema")
		desc := joinText(str(p, "description"), sp.facts(schema))
		fmt.Fprintf(b, "| `%s` | %s | %s | %s | %s |\n", str(p, "name"), str(p, "in"), cell(sp.typeOf(schema, typesPage)), req, cell(desc))
	}
	b.WriteString("\n")
}

func (sp *spec) writeRequestBody(b *strings.Builder, raw *yaml.Node, id string) {
	rb, _ := sp.resolve(raw)
	fmt.Fprintf(b, "### Request body {#%s-request-body}\n\n", id)
	if d := str(rb, "description"); d != "" {
		b.WriteString(strings.TrimSpace(d) + "\n\n")
	}
	req := "Optional"
	if str(rb, "required") == "true" {
		req = "Required"
	}
	for _, c := range pairs(get(rb, "content")) {
		schema := get(c.val, "schema")
		fmt.Fprintf(b, "%s. Content type: `%s`. Schema: %s.\n\n", req, c.key, sp.typeOf(schema, typesPage))
		sp.writeProperties(b, schema, typesPage)
	}
}

func (sp *spec) writeResponses(b *strings.Builder, responses *yaml.Node, id string) {
	rs := pairs(responses)
	if len(rs) == 0 {
		return
	}
	fmt.Fprintf(b, "### Responses {#%s-responses}\n\n", id)
	b.WriteString("| Status | Description | Body |\n|---|---|---|\n")
	for _, r := range rs {
		resp, _ := sp.resolve(r.val)
		desc := str(resp, "description")
		for _, h := range pairs(get(resp, "headers")) {
			hn, _ := sp.resolve(h.val)
			header := fmt.Sprintf("Header `%s` (%s)", h.key, sp.typeOf(get(hn, "schema"), typesPage))
			if d := str(hn, "description"); d != "" {
				header += ": " + sentence(d)
			}
			desc = joinText(desc, header)
		}
		var bodies []string
		for _, c := range pairs(get(resp, "content")) {
			bodies = append(bodies, fmt.Sprintf("%s (`%s`)", sp.typeOf(get(c.val, "schema"), typesPage), c.key))
		}
		body := strings.Join(bodies, ", ")
		if body == "" {
			body = "None"
		}
		status := r.key
		if status == "default" {
			status = "Other"
		} else {
			status = "`" + status + "`"
		}
		fmt.Fprintf(b, "| %s | %s | %s |\n", status, cell(desc), cell(body))
	}
	b.WriteString("\n")
}

func (sp *spec) webhooksIndex() string {
	var b strings.Builder
	sp.writeInfo(&b)
	sp.writeSecuritySchemes(&b)
	hooks := pairs(get(sp.root, "webhooks"))
	title := map[string]string{"events": "Events", "hooks": "Hooks"}[sp.name]
	if title == "" {
		title = "Webhooks"
	}
	fmt.Fprintf(&b, "## %s {#list}\n\n", title)
	b.WriteString("| Name | Summary |\n|---|---|\n")
	for _, h := range hooks {
		op := sp.webhookOperation(h.val)
		fmt.Fprintf(&b, "| [`%s`](#%s) | %s |\n", h.key, anchor(h.key), cell(str(op.node, "summary")))
	}
	b.WriteString("\n")
	for _, h := range hooks {
		op := sp.webhookOperation(h.val)
		id := anchor(h.key)
		fmt.Fprintf(&b, "## `%s` {#%s}\n\n", h.key, id)
		if s := str(op.node, "summary"); s != "" {
			b.WriteString(sentence(s) + "\n\n")
		}
		if d := str(op.node, "description"); d != "" {
			b.WriteString(strings.TrimSpace(d) + "\n\n")
		}
		fmt.Fprintf(&b, "OathID sends `%s` to the URL of the endpoint.\n\n", op.method)
		if sec := get(op.node, "security"); sec != nil {
			fmt.Fprintf(&b, "Authentication: %s.\n\n", securityText(sec, ""))
		}
		sp.writeParams(&b, op.params, id)
		if rb := get(op.node, "requestBody"); rb != nil {
			sp.writeRequestBody(&b, rb, id)
		}
		sp.writeResponses(&b, get(op.node, "responses"), id)
	}
	sp.writeDownload(&b)
	return b.String()
}

func (sp *spec) webhookOperation(item *yaml.Node) operation {
	item, _ = sp.resolve(item)
	for _, m := range httpMethods {
		if op := get(item, m); op != nil {
			return operation{method: strings.ToUpper(m), node: op, params: sp.mergeParams(items(get(item, "parameters")), items(get(op, "parameters")))}
		}
	}
	return operation{method: "POST", node: item}
}

func (sp *spec) schemasPage(schemas *yaml.Node) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The types of the %s, from the schemas of its OpenAPI document. Each type links to its definition.\n\n", specTitle(sp))
	for _, s := range pairs(schemas) {
		fmt.Fprintf(&b, "## %s {#%s}\n\n", s.key, schemaAnchor(s.key))
		n := s.val
		if d := str(n, "description"); d != "" {
			b.WriteString(strings.TrimSpace(d) + "\n\n")
		}
		switch {
		case get(n, "oneOf") != nil || get(n, "anyOf") != nil:
			kind, list := "oneOf", get(n, "oneOf")
			if list == nil {
				kind, list = "anyOf", get(n, "anyOf")
			}
			var alts []string
			for _, a := range items(list) {
				alts = append(alts, sp.typeOf(a, ""))
			}
			word := "One"
			if kind == "anyOf" {
				word = "One or more"
			}
			fmt.Fprintf(&b, "%s of these schemas: %s.\n\n", word, strings.Join(alts, ", "))
			if d := get(n, "discriminator"); d != nil {
				fmt.Fprintf(&b, "The member `%s` selects the schema:\n\n", str(d, "propertyName"))
				b.WriteString("| Value | Schema |\n|---|---|\n")
				for _, m := range pairs(get(d, "mapping")) {
					name := m.val.Value[strings.LastIndex(m.val.Value, "/")+1:]
					fmt.Fprintf(&b, "| `%s` | [%s](#%s) |\n", m.key, name, schemaAnchor(name))
				}
				b.WriteString("\n")
			}
		case len(sp.properties(n)) > 0:
			b.WriteString("Type: object.\n\n")
			sp.writeProperties(&b, n, "")
		default:
			fmt.Fprintf(&b, "Type: %s.", sp.typeOf(n, ""))
			if f := sp.facts(n); f != "" {
				b.WriteString(" " + f)
			}
			b.WriteString("\n\n")
		}
	}
	return b.String()
}

// property is one row of a properties table.
type property struct {
	name     string
	schema   *yaml.Node
	required bool
}

// properties gives the properties of an object schema, with the members of
// allOf merged in their order.
func (sp *spec) properties(n *yaml.Node) []property {
	n, _ = sp.resolve(n)
	var props []property
	required := map[string]bool{}
	var walk func(n *yaml.Node, depth int)
	walk = func(n *yaml.Node, depth int) {
		if depth > 5 {
			return
		}
		n, _ = sp.resolve(n)
		for _, part := range items(get(n, "allOf")) {
			walk(part, depth+1)
		}
		for _, r := range items(get(n, "required")) {
			required[r.Value] = true
		}
		for _, p := range pairs(get(n, "properties")) {
			replaced := false
			for i := range props {
				if props[i].name == p.key {
					props[i].schema = p.val
					replaced = true
				}
			}
			if !replaced {
				props = append(props, property{name: p.key, schema: p.val})
			}
		}
	}
	walk(n, 0)
	for i := range props {
		props[i].required = required[props[i].name]
	}
	return props
}

func (sp *spec) writeProperties(b *strings.Builder, schema *yaml.Node, page string) {
	rows := sp.propertyRows(schema, "", page, 0)
	if len(rows) == 0 {
		return
	}
	b.WriteString("| Property | Type | Required | Description |\n|---|---|---|---|\n")
	for _, r := range rows {
		b.WriteString(r)
	}
	b.WriteString("\n")
}

// propertyRows gives the rows of the properties of a schema. The properties
// of an inline object (no $ref) follow their parent, with a dotted name.
func (sp *spec) propertyRows(schema *yaml.Node, prefix, page string, depth int) []string {
	var rows []string
	for _, p := range sp.properties(schema) {
		req := "No"
		if p.required {
			req = "Yes"
		}
		name := prefix + p.name
		desc := joinText(str(p.schema, "description"), sp.facts(p.schema))
		rows = append(rows, fmt.Sprintf("| `%s` | %s | %s | %s |\n", name, cell(sp.typeOf(p.schema, page)), req, cell(desc)))
		if depth >= 3 || str(p.schema, "$ref") != "" || singleRef(p.schema) {
			continue
		}
		switch {
		case len(pairs(get(p.schema, "properties"))) > 0 || get(p.schema, "allOf") != nil:
			rows = append(rows, sp.propertyRows(p.schema, name+".", page, depth+1)...)
		case get(p.schema, "items") != nil && str(get(p.schema, "items"), "$ref") == "" && len(pairs(get(get(p.schema, "items"), "properties"))) > 0:
			rows = append(rows, sp.propertyRows(get(p.schema, "items"), name+"[].", page, depth+1)...)
		}
	}
	return rows
}

// typeOf gives the type of a schema as text. A $ref to a schema becomes a
// link to the schema on the schemas page.
func (sp *spec) typeOf(n *yaml.Node, page string) string {
	n = deref(n)
	if n == nil {
		return "any"
	}
	if ref := str(n, "$ref"); ref != "" {
		name := ref[strings.LastIndex(ref, "/")+1:]
		if strings.HasPrefix(ref, "#/components/schemas/") {
			return fmt.Sprintf("[%s](%s#%s)", name, page, schemaAnchor(name))
		}
		return name
	}
	if c := get(n, "const"); c != nil {
		return "`" + scalarText(c) + "`"
	}
	if list := items(get(n, "allOf")); len(list) == 1 && get(n, "properties") == nil {
		return sp.typeOf(list[0], page)
	}
	for _, kind := range []string{"oneOf", "anyOf", "allOf"} {
		if list := items(get(n, kind)); len(list) > 0 {
			var alts []string
			for _, a := range list {
				alts = append(alts, sp.typeOf(a, page))
			}
			word := map[string]string{"oneOf": "one of", "anyOf": "one or more of", "allOf": "all of"}[kind]
			return word + ": " + strings.Join(alts, ", ")
		}
	}
	var types []string
	nullable := false
	if t := get(n, "type"); t != nil {
		if t.Kind == yaml.SequenceNode {
			for _, x := range items(t) {
				if x.Value == "null" {
					nullable = true
				} else {
					types = append(types, x.Value)
				}
			}
		} else {
			types = append(types, t.Value)
		}
	}
	if len(types) == 0 {
		if get(n, "properties") != nil {
			types = []string{"object"}
		} else {
			types = []string{"any"}
		}
	}
	var parts []string
	for _, t := range types {
		switch t {
		case "array":
			parts = append(parts, "array of "+sp.typeOf(get(n, "items"), page))
		case "object":
			ap := get(n, "additionalProperties")
			switch {
			case ap != nil && ap.Kind == yaml.MappingNode:
				parts = append(parts, "map of "+sp.typeOf(ap, page))
			case ap != nil && ap.Value == "true" && get(n, "properties") == nil:
				parts = append(parts, "map")
			default:
				parts = append(parts, "object")
			}
		default:
			if f := str(n, "format"); f != "" {
				t += " (" + f + ")"
			}
			parts = append(parts, t)
		}
	}
	out := strings.Join(parts, " or ")
	if nullable {
		out += " or null"
	}
	return out
}

// facts gives the constraints and values of a schema as sentences.
func (sp *spec) facts(n *yaml.Node) string {
	n = deref(n)
	if n == nil {
		return ""
	}
	var fs []string
	if e := items(get(n, "enum")); len(e) > 0 {
		var vs []string
		for _, v := range e {
			vs = append(vs, "`"+scalarText(v)+"`")
		}
		fs = append(fs, "Values: "+strings.Join(vs, ", ")+".")
	}
	if d := get(n, "default"); d != nil {
		fs = append(fs, "Default: `"+scalarText(d)+"`.")
	}
	for _, k := range []struct{ key, text string }{
		{"minLength", "Minimum length"}, {"maxLength", "Maximum length"},
		{"minimum", "Minimum"}, {"maximum", "Maximum"},
		{"minItems", "Minimum items"}, {"maxItems", "Maximum items"},
	} {
		if v := str(n, k.key); v != "" {
			fs = append(fs, k.text+": "+v+".")
		}
	}
	if v := str(n, "pattern"); v != "" {
		fs = append(fs, "Pattern: `"+v+"`.")
	}
	if str(n, "readOnly") == "true" {
		fs = append(fs, "Read-only.")
	}
	if str(n, "writeOnly") == "true" {
		fs = append(fs, "Write-only.")
	}
	if str(n, "deprecated") == "true" {
		fs = append(fs, "Deprecated.")
	}
	if e := get(n, "example"); e != nil && e.Kind == yaml.ScalarNode {
		fs = append(fs, "Example: `"+e.Value+"`.")
	}
	return strings.Join(fs, " ")
}

func scalarText(n *yaml.Node) string {
	n = deref(n)
	switch n.Kind {
	case yaml.ScalarNode:
		return n.Value
	case yaml.SequenceNode:
		var vs []string
		for _, c := range items(n) {
			vs = append(vs, scalarText(c))
		}
		return "[" + strings.Join(vs, ", ") + "]"
	case yaml.MappingNode:
		var vs []string
		for _, p := range pairs(n) {
			vs = append(vs, p.key+": "+scalarText(p.val))
		}
		return "{" + strings.Join(vs, ", ") + "}"
	}
	return ""
}

// cell makes text safe for one cell of a Markdown table.
func cell(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	if s == "" {
		return " "
	}
	return s
}

func joinText(parts ...string) string {
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, sentence(p))
	}
	return strings.Join(out, " ")
}

// sentence adds a full stop to a text that has no end punctuation.
func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	switch s[len(s)-1] {
	case '.', '!', '?', ':', '`', ')':
		return s
	}
	return s + "."
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

var (
	camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	acronymEnd    = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
	notAnchor     = regexp.MustCompile(`[^a-z0-9]+`)
)

// anchor gives an HTML ID from a name: startFlow becomes start-flow.
func anchor(s string) string {
	s = acronymEnd.ReplaceAllString(s, "$1-$2")
	s = camelBoundary.ReplaceAllString(s, "$1-$2")
	return strings.Trim(notAnchor.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

func schemaAnchor(name string) string { return "type-" + anchor(name) }

var acronyms = map[string]string{"api": "API", "oidc": "OIDC", "oauth": "OAuth", "jwks": "JWKS"}

// humanize gives a title from a tag: flow-definitions becomes "Flow definitions".
func humanize(tagName string) string {
	words := strings.FieldsFunc(tagName, func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
	for i, w := range words {
		if a, ok := acronyms[strings.ToLower(w)]; ok {
			words[i] = a
		} else if i == 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// singleRef reports whether a schema is only a reference in allOf, for example
// to add a default value or a description to a referenced schema.
func singleRef(n *yaml.Node) bool {
	list := items(get(n, "allOf"))
	return len(list) == 1 && str(list[0], "$ref") != "" && get(n, "properties") == nil
}
