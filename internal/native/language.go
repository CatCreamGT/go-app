package native

import (
	"strings"

	"github.com/egoist/mygo"
)

func isEnglish() bool { return strings.HasPrefix(mygo.App.Locale(), "en") }
