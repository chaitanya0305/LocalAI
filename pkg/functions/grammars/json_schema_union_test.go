package grammars

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A type list such as ["object", "null"] is how OpenAI strict mode writes an
// optional field: the value is either the structured one or null. The
// grammar must keep both alternatives.
var _ = Describe("JSON schema type unions with structured types", func() {
	rule := func(grammar, name string) string {
		for _, line := range strings.Split(grammar, "\n") {
			if r, ok := strings.CutPrefix(line, name+" ::= "); ok {
				return r
			}
		}
		Fail("no rule " + name + " in grammar:\n" + grammar)
		return ""
	}

	It("keeps null for a nullable object with properties", func() {
		grammar, err := NewJSONSchemaConverter("").GrammarFromBytes([]byte(`{
			"type": "object",
			"properties": {
				"address": {
					"type": ["object", "null"],
					"properties": {"city": {"type": "string"}}
				}
			}
		}`))
		Expect(err).ToNot(HaveOccurred())

		Expect(rule(grammar, "root-address")).To(Equal(`(root-address-object | "null" space)`))
		Expect(rule(grammar, "root-address-object")).To(Equal(`"{" space "\"city\"" space ":" space string "}" space`))
	})

	It("keeps null for a nullable array with items", func() {
		grammar, err := NewJSONSchemaConverter("").GrammarFromBytes([]byte(`{
			"type": ["array", "null"],
			"items": {"type": "integer"}
		}`))
		Expect(err).ToNot(HaveOccurred())

		Expect(rule(grammar, "root")).To(Equal(`(root-array | "null" space)`))
		Expect(rule(grammar, "root-array")).To(Equal(`"[" space (integer ("," space integer)*)? "]" space`))
	})

	It("keeps null for a nullable string with length bounds", func() {
		grammar, err := NewJSONSchemaConverter("").GrammarFromBytes([]byte(`{
			"type": ["string", "null"],
			"maxLength": 5
		}`))
		Expect(err).ToNot(HaveOccurred())

		Expect(rule(grammar, "root")).To(Equal(`(root-string | "null" space)`))
		Expect(rule(grammar, "root-string")).To(Equal(`"\"" char{0,5} "\"" space`))
	})

	It("applies the structure to the object alternative only, whatever the order", func() {
		grammar, err := NewJSONSchemaConverter("").GrammarFromBytes([]byte(`{
			"type": ["null", "object"],
			"properties": {"a": {"type": "boolean"}}
		}`))
		Expect(err).ToNot(HaveOccurred())

		Expect(rule(grammar, "root")).To(Equal(`("null" space | root-object)`))
		Expect(rule(grammar, "root-object")).To(Equal(`"{" space "\"a\"" space ":" space boolean "}" space`))
	})

	It("still rejects an unknown type in the list", func() {
		_, err := NewJSONSchemaConverter("").GrammarFromBytes([]byte(`{"type": ["string", "bogus"]}`))
		Expect(err).To(HaveOccurred())
	})
})
