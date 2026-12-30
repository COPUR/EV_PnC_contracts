package contracts

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func load(t *testing.T, p string) M {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var d M
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	return d
}

func pointer(doc any, p string) (any, error) {
	if p == "" {
		return doc, nil
	}
	if !strings.HasPrefix(p, "#/") {
		return nil, fmt.Errorf("unsupported reference %q", p)
	}
	cur := doc
	for _, part := range strings.Split(p[2:], "/") {
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		m, ok := cur.(M)
		if !ok {
			return nil, fmt.Errorf("unresolved reference %q", p)
		}
		cur, ok = m[part]
		if !ok {
			return nil, fmt.Errorf("unresolved reference %q", p)
		}
	}
	return cur, nil
}

func resolved(doc M, s M) (M, error) {
	for depth := 0; depth < 30; depth++ {
		ref, ok := s["$ref"].(string)
		if !ok {
			return s, nil
		}
		v, err := pointer(doc, ref)
		if err != nil {
			return nil, err
		}
		next, ok := v.(M)
		if !ok {
			return nil, fmt.Errorf("reference %q is not a schema", ref)
		}
		s = next
	}
	return nil, fmt.Errorf("reference cycle")
}

func contains(v any, want string) bool {
	a, _ := v.([]any)
	for _, x := range a {
		if x == want {
			return true
		}
	}
	return false
}

func checkConsumer(doc M, c consumer) error {
	v, err := pointer(doc, c.Pointer)
	if err != nil {
		return err
	}
	root, ok := v.(M)
	if !ok {
		return fmt.Errorf("consumer target is not a schema")
	}
	for path, typ := range c.Fields {
		cur := root
		for _, part := range strings.Split(path, ".") {
			cur, err = resolved(doc, cur)
			if err != nil {
				return err
			}
			props, _ := cur["properties"].(M)
			next, ok := props[part].(M)
			if !ok {
				return fmt.Errorf("%s needs missing field %s", c.Consumer, path)
			}
			if !contains(cur["required"], part) {
				return fmt.Errorf("%s needs %s to be required", c.Consumer, path)
			}
			cur = next
		}
		cur, err = resolved(doc, cur)
		if err != nil {
			return err
		}
		if cur["type"] != typ {
			return fmt.Errorf("%s needs %s of type %s, got %v", c.Consumer, path, typ, cur["type"])
		}
	}
	return validate(doc, root, c.Fixture, "$", 0)
}

func validate(doc M, s M, v any, path string, depth int) error {
	if depth > 50 {
		return fmt.Errorf("%s: nesting too deep", path)
	}
	s, err := resolved(doc, s)
	if err != nil {
		return err
	}
	fail := func(reason string) error { return fmt.Errorf("%s: %s", path, reason) }
	if c, ok := s["const"]; ok && !reflect.DeepEqual(c, v) {
		return fail("unexpected constant")
	}
	if e, ok := s["enum"].([]any); ok {
		found := false
		for _, x := range e {
			if reflect.DeepEqual(x, v) {
				found = true
			}
		}
		if !found {
			return fail("value not in enum")
		}
	}
	switch s["type"] {
	case "object":
		m, ok := v.(M)
		if !ok {
			return fail("expected object")
		}
		req, _ := s["required"].([]any)
		for _, k := range req {
			if _, ok := m[k.(string)]; !ok {
				return fail("missing " + k.(string))
			}
		}
		props, _ := s["properties"].(M)
		for k, x := range m {
			if p, ok := props[k].(M); ok {
				if err := validate(doc, p, x, path+"."+k, depth+1); err != nil {
					return err
				}
			} else if s["additionalProperties"] == false {
				return fail("unexpected field " + k)
			}
		}
	case "string":
		x, ok := v.(string)
		if !ok {
			return fail("expected string")
		}
		n := float64(utf8.RuneCountInString(x))
		if min, ok := s["minLength"].(float64); ok && n < min {
			return fail("string too short")
		}
		if max, ok := s["maxLength"].(float64); ok && n > max {
			return fail("string too long")
		}
		if p, ok := s["pattern"].(string); ok {
			re, err := regexp.Compile(p)
			if err != nil {
				return err
			}
			if !re.MatchString(x) {
				return fail("pattern mismatch")
			}
		}
		if s["format"] == "date-time" {
			if _, err := time.Parse(time.RFC3339Nano, x); err != nil {
				return fail("invalid date-time")
			}
		}
	case "number", "integer":
		x, ok := v.(float64)
		if !ok {
			return fail("expected number")
		}
		if s["type"] == "integer" && math.Trunc(x) != x {
			return fail("expected integer")
		}
		if min, ok := s["minimum"].(float64); ok && x < min {
			return fail("below minimum")
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return fail("expected boolean")
		}
	case nil:
	default:
		return fail(fmt.Sprintf("unsupported schema type %v", s["type"]))
	}
	return nil
}

const root = "../.."

func TestConsumerContracts(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root, "consumers", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no consumer contracts found: %v", err)
	}
	covered := map[string]bool{}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			var c consumer
			if err := json.Unmarshal(b, &c); err != nil {
				t.Fatal(err)
			}
			if c.Consumer == "" || c.Contract == "" {
				t.Fatal("consumer and contract are required")
			}
			doc := load(t, filepath.Join(root, filepath.FromSlash(c.Contract)))
			covered[c.Contract] = true
			if err := checkConsumer(doc, c); err != nil {
				t.Fatal(err)
			}
			if c.ForbidPersonalData {
				target, _ := pointer(doc, c.Pointer)
				if hasPII(t, doc, target, 0) {
					t.Fatal("consumer must not receive personal data")
				}
				m, _ := target.(M)
				if m["additionalProperties"] != false {
					t.Fatal("anonymous contract must reject additional properties")
				}
			}
		})
	}
	contracts := contractFiles(t)
	for _, f := range contracts {
		if !covered[f] {
			t.Errorf("%s has no consumer contract test", f)
		}
	}
}

func hasPII(t *testing.T, doc M, v any, depth int) bool {
	if depth > 50 {
		t.Fatal("schema nesting too deep")
	}
	m, ok := v.(M)
	if !ok {
		return false
	}
	if m["pii"] == true {
		return true
	}
	m, err := resolved(doc, m)
	if err != nil {
		t.Fatal(err)
		return false
	}
	if m["pii"] == true {
		return true
	}
	props, _ := m["properties"].(M)
	for _, p := range props {
		if hasPII(t, doc, p, depth+1) {
			return true
		}
	}
	return false
}

func contractFiles(t *testing.T) []string {
	var out []string
	for _, dir := range []string{"kernel", "protocols", "openapi", "asyncapi"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if strings.HasSuffix(p, ".json") {
				rel, err := filepath.Rel(root, p)
				if err != nil {
					return err
				}
				out = append(out, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func TestReferencesAndVersions(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	version := strings.TrimSpace(string(b))
	if !regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$").MatchString(version) {
		t.Fatalf("invalid version %q", version)
	}
	pom, err := os.ReadFile(filepath.Join(root, "pom.xml"))
	if err != nil {
		t.Fatal(err)
	}
	start := "<artifactId>ev-pnc-contracts</artifactId>"
	if !strings.Contains(strings.Join(strings.Fields(string(pom)), ""), start+"<version>"+version+"</version>") {
		t.Fatal("Maven version differs from VERSION")
	}
	for _, f := range contractFiles(t) {
		doc := load(t, filepath.Join(root, f))
		if info, ok := doc["info"].(M); ok && info["version"] != version {
			t.Errorf("%s: API version differs from VERSION", f)
		}
		var walk func(any)
		walk = func(v any) {
			switch x := v.(type) {
			case M:
				if ref, ok := x["$ref"].(string); ok {
					if _, err := pointer(doc, ref); err != nil {
						t.Errorf("%s: %v", f, err)
					}
				}
				if p, ok := x["pii"]; ok {
					if _, ok := p.(bool); !ok {
						t.Errorf("%s: pii must be boolean", f)
					}
				}
				props, _ := x["properties"].(M)
				req, _ := x["required"].([]any)
				for _, k := range req {
					if _, ok := props[k.(string)]; !ok {
						t.Errorf("%s: required field %v is not defined", f, k)
					}
				}
				for _, child := range x {
					walk(child)
				}
			case []any:
				for _, child := range x {
					walk(child)
				}
			}
		}
		walk(doc)
	}
}

func TestConsumerCheckRejectsBreakingChanges(t *testing.T) {
	newDoc := func() M {
		return M{
			"type":       "object",
			"required":   []any{"amount"},
			"properties": M{"amount": M{"type": "string"}},
		}
	}
	c := consumer{Consumer: "Payments", Fields: map[string]string{"amount": "string"}, Fixture: M{"amount": "1.00"}}
	if err := checkConsumer(newDoc(), c); err != nil {
		t.Fatal(err)
	}
	missing := newDoc()
	delete(missing["properties"].(M), "amount")
	optional := newDoc()
	optional["required"] = []any{}
	changed := newDoc()
	changed["properties"].(M)["amount"] = M{"type": "number"}
	for name, doc := range map[string]M{"removed": missing, "optional": optional, "changed type": changed} {
		if err := checkConsumer(doc, c); err == nil {
			t.Errorf("%s field was accepted", name)
		}
	}
}
