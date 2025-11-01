package gleak

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gleak"
	"github.com/onsi/gomega/gleak/goroutine"
)

var _ = Describe("IgnoringTopFunction matcher", func() {

	It("returns an error for an invalid actual", func() {
		m := gleak.IgnoringTopFunction("foo.bar")
		Expect(m.Match(nil)).Error().To(MatchError("IgnoringTopFunction matcher expects a Goroutine or *Goroutine.  Got:\n    <nil>: nil"))
	})

	It("matches a toplevel function by full name", func() {
		m := gleak.IgnoringTopFunction("foo.bar")
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo.bar",
		})).To(BeTrue())
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "main.main",
		})).To(BeFalse())

		m = gleak.IgnoringTopFunction("foo.bar(*implementation[...]).baz")
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo.bar(*implementation[...]).baz",
		})).To(BeTrue())
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "main.main",
		})).To(BeFalse())
	})

	It("matches a toplevel function by prefix", func() {
		m := gleak.IgnoringTopFunction("foo...")
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo.bar",
		})).To(BeTrue())
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo",
		})).To(BeFalse())
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "spanish.inquisition",
		})).To(BeFalse())

		m = gleak.IgnoringTopFunction("foo.bar(*implementation[...])...")
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo.bar(*implementation[...]).baz",
		})).To(BeTrue())
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo",
		})).To(BeFalse())
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "spanish.inquisition",
		})).To(BeFalse())
	})

	It("matches a toplevel function by name and state prefix", func() {
		m := gleak.IgnoringTopFunction("foo.bar [worried]")
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo.bar",
			State:       "worried, stalled",
		})).To(BeTrue())
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo.bar",
			State:       "uneasy, anxious",
		})).To(BeFalse())

		m = gleak.IgnoringTopFunction("foo.bar(*implementation[...]) [worried]")
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo.bar(*implementation[...])",
			State:       "worried, stalled",
		})).To(BeTrue())
		Expect(m.Match(goroutine.Goroutine{
			TopFunction: "foo.bar(*implementation[...])",
			State:       "uneasy, anxious",
		})).To(BeFalse())
	})

	It("returns failure messages", func() {
		m := gleak.IgnoringTopFunction("foo.bar")
		Expect(m.FailureMessage(goroutine.Goroutine{ID: 42, TopFunction: "foo"})).To(Equal(
			"Expected\n    <goroutine.Goroutine>: {ID: 42, State: \"\", TopFunction: \"foo\", CreatorFunction: \"\", BornAt: \"\"}\nto have the topmost function \"foo.bar\""))
		Expect(m.NegatedFailureMessage(goroutine.Goroutine{ID: 42, TopFunction: "foo"})).To(Equal(
			"Expected\n    <goroutine.Goroutine>: {ID: 42, State: \"\", TopFunction: \"foo\", CreatorFunction: \"\", BornAt: \"\"}\nnot to have the topmost function \"foo.bar\""))

		m = gleak.IgnoringTopFunction("foo.bar [worried]")
		Expect(m.FailureMessage(goroutine.Goroutine{ID: 42, TopFunction: "foo"})).To(Equal(
			"Expected\n    <goroutine.Goroutine>: {ID: 42, State: \"\", TopFunction: \"foo\", CreatorFunction: \"\", BornAt: \"\"}\nto have the topmost function \"foo.bar\" and the state \"worried\""))

		m = gleak.IgnoringTopFunction("foo...")
		Expect(m.FailureMessage(goroutine.Goroutine{ID: 42, TopFunction: "foo"})).To(Equal(
			"Expected\n    <goroutine.Goroutine>: {ID: 42, State: \"\", TopFunction: \"foo\", CreatorFunction: \"\", BornAt: \"\"}\nto have the prefix \"foo.\" for its topmost function"))
	})

})
