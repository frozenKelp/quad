package generate

import (
	"fmt"

	"github.com/frozenKelp/quad-tool/internal/annotation"
	"github.com/frozenKelp/quad-tool/internal/vars"
)

// Render produces the deployable form of a source unit: strip QUAD annotation
// lines (built-in + registered user annotations), then expand ${VAR} from the
// resolved cascade vars. An undefined reference is an error; $$ is a literal $.
func Render(srcContent string, resolvedVars map[string]string, registry map[string]annotation.Def) (string, error) {
	stripped := annotation.Strip(srcContent, registry)
	return vars.Substitute(stripped, func(name string) (string, error) {
		v, ok := resolvedVars[name]
		if !ok {
			return "", fmt.Errorf("undefined variable %q", name)
		}
		return v, nil
	})
}
