package scaffold

import (
	"fmt"
	"io"
)

func PrintPostScaffoldInstructions(out io.Writer, opts Options) {
	n := opts.Names
	tag := n.PluralKebab
	fmt.Fprintf(out, "\nNext steps (manual wiring):\n\n")
	fmt.Fprintf(out, "1. Mount routes in internal/handler/router.go:\n")
	fmt.Fprintf(out, "   - Add *handler.%s to handler.Dependencies\n", n.PascalSingular+"Handler")
	fmt.Fprintf(out, "   - Register POST/GET %s, GET/DELETE %s/{%s}\n\n",
		"/api/v1/"+tag, "/api/v1/"+tag, n.ParamID)
	fmt.Fprintf(out, "2. Wire dependencies and OpenAPI tag in cmd/api/main.go:\n")
	fmt.Fprintf(out, "   - Add // @tag.name %s and // @tag.description %s operations.\n", tag, n.PascalSingular)
	fmt.Fprintf(out, "   - gormrepo.New%sRepo(db)\n", n.PascalSingular)
	fmt.Fprintf(out, "   - service.New%sService(...)\n", n.PascalSingular)
	fmt.Fprintf(out, "   - handler.New%sHandler(...)\n\n", n.PascalSingular)
	fmt.Fprintf(out, "3. Add contract cases in internal/handler/contract_test.go for:\n")
	fmt.Fprintf(out, "   - create%s, list%s, get%s, delete%s\n\n",
		n.PascalSingular, n.PascalPlural, n.PascalSingular, n.PascalSingular)
	fmt.Fprintf(out, "4. Regenerate OpenAPI types and verify:\n")
	fmt.Fprintf(out, "   make generate && make check\n\n")
	fmt.Fprintf(out, "5. Build UI features consuming webui/src/hooks/use%s.ts (tested in use%s.test.tsx).\n",
		n.PascalPlural, n.PascalPlural)
}
