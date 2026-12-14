package ui_test

import (
	"bytes"
	"context"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/bmartel/alacris-go"
	"github.com/bmartel/alacris-go/ui"
)

func TestButtonRenders(t *testing.T) {
	got := render(t, ui.Button(ui.ButtonProps{Variant: "tonal"}).Text("Save"))
	for _, want := range []string{`<ui-button`, `variant="tonal"`, `Save`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}

func TestPendingListsEveryTag(t *testing.T) {
	p := ui.Pending()
	files, err := fs.Glob(alacris.Assets(), "ui/components/ui-*.js")
	if err != nil || len(files) == 0 {
		t.Fatalf("listing vendored components: %v", err)
	}
	var want []string
	for _, file := range files {
		want = append(want, strings.TrimSuffix(path.Base(file), ".js"))
	}
	slices.Sort(want)
	if !slices.Equal(p.Tags, want) {
		t.Errorf("Pending tags = %v, want %v", p.Tags, want)
	}
	got := render(t, p)
	for _, tag := range want {
		if !strings.Contains(got, tag+":not(:defined)") {
			t.Errorf("pending stylesheet missing %s", tag)
		}
	}
}

func TestButtonVarsRefuseUnknownKeys(t *testing.T) {
	el := ui.Button(ui.ButtonProps{}).Apply(ui.ButtonVars, map[string]string{
		"--ui-button-colour": "red",
	})
	var b bytes.Buffer
	err := el.Render(templ.InitializeContext(context.Background()), &b)
	if err == nil {
		t.Fatalf("unknown var was accepted: %s", b.String())
	}
	if !strings.Contains(err.Error(), "not part of this theming contract") {
		t.Errorf("error = %v", err)
	}
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var b bytes.Buffer
	if err := c.Render(templ.InitializeContext(context.Background()), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}
