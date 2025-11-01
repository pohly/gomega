package gleak

import (
	"sort"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gleak"
	"github.com/onsi/gomega/gleak/goroutine"
)

var _ = Describe("utilities", func() {

	Context("G(oroutine) descriptions", func() {

		It("returns an error for actual <nil>", func() {
			Expect(func() { _, _ = gleak.G(nil, "foo") }).NotTo(Panic())
			Expect(gleak.G(nil, "foo")).Error().To(MatchError("foo matcher expects a Goroutine or *Goroutine.  Got:\n    <nil>: nil"))
		})

		It("returns an error when passing something that's not a goroutine by any means", func() {
			Expect(func() { _, _ = gleak.G("foobar", "foo") }).NotTo(Panic())
			Expect(gleak.G("foobar", "foo")).Error().To(MatchError("foo matcher expects a Goroutine or *Goroutine.  Got:\n    <string>: foobar"))
		})

		It("returns a goroutine", func() {
			actual := goroutine.Goroutine{ID: 42}
			g, err := gleak.G(actual, "foo")
			Expect(err).NotTo(HaveOccurred())
			Expect(g.ID).To(Equal(uint64(42)))

			g, err = gleak.G(&actual, "foo")
			Expect(err).NotTo(HaveOccurred())
			Expect(g.ID).To(Equal(uint64(42)))
		})

	})

	It("returns a list of Goroutine IDs in textual format", func() {
		Expect(goids(nil)).To(BeEmpty())
		Expect(goids([]goroutine.Goroutine{
			{ID: 666},
			{ID: 42},
		})).To(Equal("42, 666"))
		Expect(goids([]goroutine.Goroutine{
			{ID: 42},
		})).To(Equal("42"))
	})

})

// goids returns a (sorted) list of Goroutine IDs in textual format.
func goids(gs []goroutine.Goroutine) string {
	ids := make([]uint64, len(gs))
	for idx, g := range gs {
		ids[idx] = g.ID
	}
	sort.Sort(gleak.Uint64Slice(ids))
	var buff strings.Builder
	for idx, id := range ids {
		if idx > 0 {
			buff.WriteString(", ")
		}
		buff.WriteString(strconv.FormatInt(int64(id), 10))
	}
	return buff.String()
}
