package gleak

import (
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/onsi/gomega/gleak"
	"github.com/onsi/gomega/gleak/goroutine"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Note: Go's stack dumps (backtraces) always contain forward slashes, even on
// Windows. The following tests thus work the same both on *nix and Windows.

var _ = Describe("HaveLeaked", func() {

	It("renders indented goroutine information including (malformed) backtrace", func() {
		// 		gs := []goroutine.Goroutine{
		// 			{
		// 				ID:    42,
		// 				State: "stoned",
		// 				Backtrace: `main.foo.func1()
		// 		/home/foo/test.go:6 +0x28
		// created by main.foo
		// 		/home/foo/test.go:5 +0x64
		// `,
		// 			},
		// 		}
		// 		m := gleak.HaveLeaked().(*gleak.HaveLeakedMatcher)
		// TODO
		// 	Expect(m.listGoroutines(gs, 1)).To(Equal(`    goroutine 42 [stoned]
		// main.foo.func1() at foo/test.go:6
		// created by main.foo at foo/test.go:5`))

		// 		gs = []goroutine.Goroutine{
		// 			{
		// 				ID:    42,
		// 				State: "stoned",
		// 				Backtrace: `main.foo.func1()
		// 		/home/foo/test.go:6 +0x28
		// created by main.foo
		// 		/home/foo/test.go:5 +0x64`,
		// 			},
		// 		}
		// TODO
		// 	Expect(m.listGoroutines(gs, 1)).To(Equal(`    goroutine 42 [stoned]
		// main.foo.func1() at foo/test.go:6
		// created by main.foo at foo/test.go:5`))

		// 		gs = []goroutine.Goroutine{
		// 			{
		// 				ID:    42,
		// 				State: "stoned",
		// 				Backtrace: `main.foo.func1()
		// 		/home/foo/test.go:6 +0x28
		// created by main.foo
		// 		/home/foo/test.go:5`,
		// 			},
		// 		}
		// TODO
		// 	Expect(m.listGoroutines(gs, 1)).To(Equal(`    goroutine 42 [stoned]
		// main.foo.func1() at foo/test.go:6
		// created by main.foo at foo/test.go:5`))

		// 		gs = []goroutine.Goroutine{
		// 			{
		// 				ID:    42,
		// 				State: "stoned",
		// 				Backtrace: `main.foo.func1()
		// 		/home/foo/test.go:6 +0x28
		// created by main.foo`,
		// 			},
		// 		}
		// TODO
		// 	Expect(m.listGoroutines(gs, 1)).To(Equal(`    goroutine 42 [stoned]
		// main.foo.func1() at foo/test.go:6
		// created by main.foo`))
	})

	It("considers testing and runtime goroutines not to be leaks", func() {
		Eventually(goroutine.Goroutines).WithTimeout(2*time.Second).WithPolling(250*time.Millisecond).
			ShouldNot(gleak.HaveLeaked(), "should not find any leaks by default")
	})

	When("using signals", func() {

		It("doesn't find leaks", func() {
			c := make(chan os.Signal, 1)
			signal.Notify(c, os.Interrupt)
			Eventually(goroutine.Goroutines).WithTimeout(2*time.Second).WithPolling(250*time.Millisecond).
				ShouldNot(gleak.HaveLeaked(), "found signal.Notify leaks")

			signal.Reset(os.Interrupt)
			Eventually(goroutine.Goroutines).WithTimeout(2*time.Second).WithPolling(250*time.Millisecond).
				ShouldNot(gleak.HaveLeaked(), "found signal.Reset leaks")
		})

	})

	It("checks against list of expected goroutines", func() {
		By("taking a snapshot")
		gs := goroutine.Goroutines()
		m := gleak.HaveLeaked(gs)

		By("starting a goroutine")
		done := make(chan struct{})
		var once sync.Once
		go func() {
			<-done
		}()
		defer once.Do(func() { close(done) })

		By("detecting the goroutine")
		Expect(m.Match(goroutine.Goroutines())).To(BeTrue())

		By("terminating the goroutine and ensuring it has terminated")
		once.Do(func() { close(done) })
		Eventually(func() (bool, error) {
			return m.Match(goroutine.Goroutines())
		}).Should(BeFalse())
	})

	Context("failure messages", func() {

		var snapshot []goroutine.Goroutine

		BeforeEach(func() {
			snapshot = goroutine.Goroutines()
			done := make(chan struct{})
			go func() {
				<-done
			}()
			DeferCleanup(func() {
				close(done)
				Eventually(goroutine.Goroutines).ShouldNot(gleak.HaveLeaked(snapshot))
			})
		})

		It("returns a failure message", func() {
			m := gleak.HaveLeaked(snapshot)
			gs := goroutine.Goroutines()
			Expect(m.Match(gs)).To(BeTrue())
			Expect(m.FailureMessage(gs)).To(MatchRegexp(`Expected to leak 1 goroutines:
    goroutine \d+ \[.+\]
        .* at .*:\d+
        created by .* at .*:\d+`))
		})

		It("returns a negated failure message", func() {
			m := gleak.HaveLeaked(snapshot)
			gs := goroutine.Goroutines()
			Expect(m.Match(gs)).To(BeTrue())
			Expect(m.NegatedFailureMessage(gs)).To(MatchRegexp(`Expected not to leak 1 goroutines:
    goroutine \d+ \[.+\]
        .* at .*:\d+
        created by .* at .*:\d+`))
		})

		When("things go wrong", func() {

			It("rejects unsupported filter args types", func() {
				Expect(func() { _ = gleak.HaveLeaked(42) }).To(PanicWith(
					"HaveLeaked expected a string, []Goroutine, or GomegaMatcher, but got:\n    <int>: 42"))
			})

			It("accepts plain strings as filters", func() {
				m := gleak.HaveLeaked("foo.bar")
				Expect(m.Match([]goroutine.Goroutine{
					{TopFunction: "foo.bar"},
				})).To(BeFalse())
			})

			It("expects actual to be a slice of Goroutine", func() {
				m := gleak.HaveLeaked()
				Expect(m.Match(nil)).Error().To(MatchError(
					"HaveLeaked matcher expects an array or slice of goroutines.  Got:\n    <nil>: nil"))
				Expect(m.Match("foo!")).Error().To(MatchError(
					"HaveLeaked matcher expects an array or slice of goroutines.  Got:\n    <string>: foo!"))
				Expect(m.Match([]string{"foo!"})).Error().To(MatchError(
					"HaveLeaked matcher expects an array or slice of goroutines.  Got:\n    <[]string | len:1, cap:1>: [\"foo!\"]"))
			})

			It("handles filter matcher errors", func() {
				m := gleak.HaveLeaked(HaveField("foobar", BeNil()))
				Expect(m.Match([]goroutine.Goroutine{
					{ID: 0},
				})).Error().To(HaveOccurred())
			})

		})

	})

	Context("wrapped around test nodes", func() {

		var snapshot []goroutine.Goroutine

		When("not leaking", func() {

			BeforeEach(func() {
				snapshot = goroutine.Goroutines()
			})

			AfterEach(func() {
				Eventually(goroutine.Goroutines).ShouldNot(gleak.HaveLeaked(snapshot))
			})

			It("doesn't leak in test", func() {
				// nothing
			})

		})

		When("leaking", func() {

			done := make(chan struct{})

			BeforeEach(func() {
				snapshot = goroutine.Goroutines()
			})

			AfterEach(func() {
				Expect(goroutine.Goroutines()).To(gleak.HaveLeaked(snapshot))
				close(done)
				Eventually(goroutine.Goroutines).ShouldNot(gleak.HaveLeaked(snapshot))
			})

			It("leaks in test", func() {
				go func() {
					<-done
				}()
			})

		})

	})

	Context("handling file names and paths in backtraces", func() {

		When("ReportFilenameWithPath is true", Ordered, func() {

			var oldState bool

			BeforeAll(func() {
				oldState = gleak.ReportFilenameWithPath
				gleak.ReportFilenameWithPath = true
				DeferCleanup(func() {
					gleak.ReportFilenameWithPath = oldState
				})
			})

			It("doesn't shorten filenames", func() {
				Expect(gleak.FormatFilename("/home/foo/bar/baz.go")).To(Equal("/home/foo/bar/baz.go"))
			})

		})

		When("ReportFilenameWithPath is false", Ordered, func() {

			var oldState bool

			BeforeAll(func() {
				oldState = gleak.ReportFilenameWithPath
				gleak.ReportFilenameWithPath = false
				DeferCleanup(func() {
					gleak.ReportFilenameWithPath = oldState
				})
			})

			It("does return only package and filename, but no path", func() {
				Expect(gleak.FormatFilename("/home/foo/bar/baz.go")).To(Equal("bar/baz.go"))
				Expect(gleak.FormatFilename("/bar/baz.go")).To(Equal("bar/baz.go"))
				Expect(gleak.FormatFilename("/baz.go")).To(Equal("baz.go"))
				Expect(gleak.FormatFilename("/")).To(Equal("/"))
			})

		})

	})

})
