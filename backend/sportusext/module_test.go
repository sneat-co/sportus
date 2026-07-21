package sportusext

import (
	"testing"

	"github.com/sneat-co/sneat-go-core/extension"
	"github.com/sneat-co/sportus/backend/const4sportus"
)

func TestExtension(t *testing.T) {
	m := Extension()
	extension.AssertExtension(t, m, extension.Expected{
		ExtID:         const4sportus.ExtensionID,
		HandlersCount: 8,
		DelayersCount: 0,
	})
}
