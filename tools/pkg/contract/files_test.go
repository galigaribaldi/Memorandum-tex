package contract_test

import (
	"reflect"
	"testing"

	"github.com/galigaribaldi/Memorandum-tex/tools/pkg/contract"
)

func TestForbiddenShellEscapeLines(t *testing.T) {
	data := []byte("% \\write18{comentado}\n" +
		"\\usepackage{minted}\n" +
		"texto \\% no inicia comentario \\write18{activo}\n" +
		"\\usetikzlibrary{babel,external} % activo\n" +
		"\\\\% \\tikzexternalize queda comentado\n" +
		"\\ShellEscape{activo}\n")
	want := []int{2, 3, 4, 6}
	if got := contract.ForbiddenShellEscapeLines(data); !reflect.DeepEqual(got, want) {
		t.Fatalf("ForbiddenShellEscapeLines() = %v; se esperaba %v", got, want)
	}
}

func TestForbiddenShellEscapeLinesSafe(t *testing.T) {
	data := []byte("% \\usepackage{minted}\ntexto normal\n% \\tikzexternalize\n")
	if got := contract.ForbiddenShellEscapeLines(data); len(got) != 0 {
		t.Fatalf("los comentarios no deben activar V39: %v", got)
	}
}
