package integration_test

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/Makpoc/gomigen/internal/app"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	testDataRelPath  = "./testdata"
	generatedDirName = "_generated"
)

var _ = Describe("Integration", func() {
	Describe("table tests", func() {
		const (
			tableTestDataRelPath = testDataRelPath + "/" + "tabletests"
			pkgName              = "interfaces"

			outDirRelPath       = tableTestDataRelPath + "/" + generatedDirName
			generatedDirRelPath = outDirRelPath + "/" + pkgName + "mw"

			interfacesDirRelPath = tableTestDataRelPath + "/" + "interfaces"
			goldFilesDirRelPath  = tableTestDataRelPath + "/" + "goldfiles"
		)
		BeforeEach(func() {
			// Comment out this line to keep all generated files after execution
			// (e.g. if you want to use them as gold-files *after careful review*
			Expect(cleanupGeneratedFiles(generatedDirRelPath)).To(Succeed())
		})

		DescribeTable("",
			func(interfaceName string) {
				a := app.New(interfacesDirRelPath, interfaceName,
					app.WithVersion("test"), app.WithOutputDirectory(outDirRelPath),
					app.WithLogger(log.New(GinkgoWriter, "", log.LstdFlags)),
				)

				err := a.Run()
				Expect(err).ToNot(HaveOccurred())

				fileName := interfaceName + ".go"
				genFilePath := filepath.Join(generatedDirRelPath, snakeCase(fileName))
				goldFilePath := filepath.Join(goldFilesDirRelPath, snakeCase(fileName))

				compareFileContent(genFilePath, goldFilePath)
			},
			Entry(nil, "SingleMethodNoArgsNoReturns"),
			Entry(nil, "SingleMethodWithArgNoReturns"),
			Entry(nil, "SingleMethodWithArgAndReturn"),
			Entry(nil, "ContextFirstArgument"),
			Entry(nil, "ReturnsSingleError"),
			Entry(nil, "ReturnsMultipleValuesWithError"),
			Entry(nil, "ReturnsMultipleValuesNoError"),
			Entry(nil, "ContextFirstArgumentReturnsError"),
			Entry(nil, "ContextFirstArgumentReturnsErrorNamedVars"),
			Entry(nil, "TwoMethodsOneWithContextAndError"),
			Entry(nil, "MapInArgAndReturn"),
			Entry(nil, "ChanInArgAndReturn"),
			Entry(nil, "SliceInArgAndReturn"),
			Entry(nil, "VariadicArgument"),
			Entry(nil, "EmbeddedInterface"),
			Entry(nil, "CustomInterfaceInArgAndReturn"),
			Entry(nil, "EmptyInterface"),
			Entry(nil, "InnerPackageReference"),
			Entry(nil, "EmbedStandardInterface"),
			Entry(nil, "EmbedCustomInterface"),
			Entry(nil, "ComposeMultipleInterface"),
			Entry(nil, "ExtendsAnotherInterface"),
			Entry(nil, "ComposeOverlappingInterfaces"),
			Entry(nil, "AliasedInterface"),
		)
	})
	Describe("duplicate packages", func() {
		const (
			pkgName        = "packagecollision"
			testDirRelpath = testDataRelPath + "/" + pkgName

			outDirRelPath       = testDirRelpath + "/" + generatedDirName
			generatedDirRelPath = outDirRelPath + "/" + pkgName + "mw"

			goldfilesDirRelPath = testDirRelpath + "/" + "goldfiles"
		)
		BeforeEach(func() {
			// Comment out this line to keep all generated files after execution
			// (e.g. if you want to use them as gold-files *after careful review*
			Expect(cleanupGeneratedFiles(generatedDirRelPath)).To(Succeed())
		})
		It("aliases the duplicated package imports", func() {
			interfaceName := "Compare"
			a := app.New(testDirRelpath, interfaceName,
				app.WithVersion("test"),
				app.WithOutputDirectory(outDirRelPath),
				app.WithLogger(log.New(GinkgoWriter, "", log.LstdFlags)),
			)

			err := a.Run()
			Expect(err).ToNot(HaveOccurred())

			fileName := interfaceName + ".go"
			genFilePath := filepath.Join(generatedDirRelPath, snakeCase(fileName))
			goldFilePath := filepath.Join(goldfilesDirRelPath, snakeCase(fileName))

			compareFileContent(genFilePath, goldFilePath)
		})
	})
	Describe("interface lookup", func() {
		const brokenPkgRelPath = testDataRelPath + "/" + "brokenpackage"

		BeforeEach(func() {
			Expect(cleanupGeneratedFiles(brokenPkgRelPath + "/" + generatedDirName + "/" + "brokenpackagemw")).To(Succeed())
		})

		run := func(pkgDirRelPath, interfaceName string) error {
			return app.New(pkgDirRelPath, interfaceName,
				app.WithVersion("test"),
				app.WithOutputDirectory(pkgDirRelPath+"/"+generatedDirName),
				app.WithLogger(log.New(GinkgoWriter, "", log.LstdFlags)),
			).Run()
		}

		It("returns a not found error for a missing interface", func() {
			err := run(testDataRelPath+"/tabletests/interfaces", "Missing")
			Expect(err).To(MatchError(`failed to parse interface "Missing": ` +
				"failed to find interface Missing in package " +
				"github.com/Makpoc/gomigen/test/integration/testdata/tabletests/interfaces"))
		})
		It("returns the package load errors when the package fails to load", func() {
			err := run(testDataRelPath+"/unloadablepackage", "Excluded")
			Expect(err).To(MatchError(ContainSubstring("build constraints exclude all Go files")))
		})
		It("generates middleware when an unrelated declaration fails to compile", func() {
			err := run(brokenPkgRelPath, "Valid")
			Expect(err).ToNot(HaveOccurred())
		})
	})

	Describe("aborting wrapped method invocation", func() {
		It("skips next and OnExit and returns abort error with zero values", func() {
			tmpDir := GinkgoT().TempDir()
			svcDir := filepath.Join(tmpDir, "svc")
			Expect(os.MkdirAll(svcDir, 0o755)).To(Succeed())

			src := `package svc

import "context"

type Service interface {
	Void()
	OnlyErr(ctx context.Context) error
	ValueAndErr(ctx context.Context, x int) (string, error)
	NoErr(x int) (int, string)
}
`
			Expect(os.WriteFile(filepath.Join(svcDir, "service.go"), []byte(src), 0o600)).To(Succeed())

			// Write a minimal go.mod referencing the local gomigen module via replace.
			repoRoot, err := filepath.Abs("../..")
			Expect(err).ToNot(HaveOccurred())
			goMod := fmt.Sprintf("module example.com/aborttest\n\ngo 1.23.0\n\nrequire github.com/Makpoc/gomigen v0.0.0\n\nreplace github.com/Makpoc/gomigen => %s\n", filepath.ToSlash(repoRoot))
			Expect(os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0o600)).To(Succeed())

			binName := "gomigen"
			if runtime.GOOS == "windows" {
				binName += ".exe"
			}
			binPath := filepath.Join(tmpDir, binName)
			buildCmd := exec.Command("go", "build", "-o", binPath, "./cmd/gomigen")
			buildCmd.Dir = repoRoot
			buildOut, err := buildCmd.CombinedOutput()
			Expect(err).ToNot(HaveOccurred(), string(buildOut))

			genCmd := exec.Command(binPath, "-out", "mw", "./svc", "Service")
			genCmd.Dir = tmpDir
			genOut, err := genCmd.CombinedOutput()
			Expect(err).ToNot(HaveOccurred(), string(genOut))

			testSrc := `package svcmw_test

import (
	"context"
	"errors"
	"testing"

	"example.com/aborttest/mw/svcmw"
	"example.com/aborttest/svc"
	"github.com/Makpoc/gomigen/types"
)

type fakeSvc struct{ called int }

func (f *fakeSvc) Void()                                          { f.called++ }
func (f *fakeSvc) OnlyErr(context.Context) error                  { f.called++; return nil }
func (f *fakeSvc) ValueAndErr(context.Context, int) (string, error) { f.called++; return "ok", nil }
func (f *fakeSvc) NoErr(x int) (int, string)                      { f.called++; return x, "ok" }

type abortHook struct {
	abort bool
	err   error
	exits int
}

func (h *abortHook) OnEntry(ctx context.Context, _ types.MethodInfo) context.Context {
	if h.abort {
		return types.WithAbort(ctx, h.err)
	}
	return ctx
}

func (h *abortHook) OnExit(context.Context, types.MethodInfo, error) {
	h.exits++
}

func TestAbortBehavior(t *testing.T) {
	var _ svc.Service = (*svcmw.ServiceMiddleware)(nil)
	sentinel := errors.New("audit failed")
	next := &fakeSvc{}
	hook := &abortHook{abort: true, err: sentinel}
	mw := svcmw.NewServiceMiddleware(next, hook)

	mw.Void()
	if err := mw.OnlyErr(context.Background()); !errors.Is(err, sentinel) {
		t.Fatalf("OnlyErr = %v, want %v", err, sentinel)
	}
	v, err := mw.ValueAndErr(context.Background(), 42)
	if v != "" || !errors.Is(err, sentinel) {
		t.Fatalf("ValueAndErr = (%q, %v), want (\"\", %v)", v, err, sentinel)
	}
	n, s := mw.NoErr(7)
	if n != 0 || s != "" {
		t.Fatalf("NoErr = (%d, %q), want (0, \"\")", n, s)
	}
	if next.called != 0 {
		t.Fatalf("next.called = %d, want 0", next.called)
	}
	if hook.exits != 0 {
		t.Fatalf("hook.exits = %d, want 0", hook.exits)
	}

	hook.abort = false
	mw.Void()
	if err := mw.OnlyErr(context.Background()); err != nil {
		t.Fatalf("OnlyErr = %v, want nil", err)
	}
	v, err = mw.ValueAndErr(context.Background(), 42)
	if v != "ok" || err != nil {
		t.Fatalf("ValueAndErr = (%q, %v), want (\"ok\", nil)", v, err)
	}
	n, s = mw.NoErr(7)
	if n != 7 || s != "ok" {
		t.Fatalf("NoErr = (%d, %q), want (7, \"ok\")", n, s)
	}
	if next.called != 4 {
		t.Fatalf("next.called = %d, want 4", next.called)
	}
	if hook.exits != 4 {
		t.Fatalf("hook.exits = %d, want 4", hook.exits)
	}
}
`
			Expect(os.WriteFile(filepath.Join(tmpDir, "mw", "svcmw", "abort_test.go"), []byte(testSrc), 0o600)).To(Succeed())

			cmd := exec.Command("go", "test", "-v", "./mw/svcmw")
			cmd.Dir = tmpDir
			out, err := cmd.CombinedOutput()
			Expect(err).ToNot(HaveOccurred(), string(out))
		})
	})
})

func compareFileContent(genFilePath, goldFilePath string) {
	genFileContent, err := os.ReadFile(genFilePath)
	Expect(err).ToNot(HaveOccurred())
	goldFileContent, err := os.ReadFile(goldFilePath)
	Expect(err).ToNot(HaveOccurred())

	ExpectWithOffset(1, string(genFileContent)).To(Equal(string(goldFileContent)))
}

func cleanupGeneratedFiles(dir string) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to list files in %q: %w", dir, err)
	}
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".go") {
			fpath := filepath.Join(dir, f.Name())
			err := os.Remove(fpath)
			if err != nil {
				return fmt.Errorf("failed to delete file %q: %w", fpath, err)
			}
		}
	}
	return nil
}

var wordRE = regexp.MustCompile("([A-Z])")

func snakeCase(s string) string {
	return strings.ToLower(strings.TrimPrefix(wordRE.ReplaceAllString(s, "_${1}"), "_"))
}
