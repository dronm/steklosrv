package productresolver

import (
	"strings"

	"github.com/dronm/steklomarket/internal/productparse"
	"github.com/dronm/steklomarket/internal/productsource"
)

// StoreInput converts a resolved product into a persistent parse-result payload.
func (r Result) StoreInput(
	source productsource.Product,
	productID *int,
	parserVersion string,
) productparse.StoreInput {
	var parserVersionPointer *string
	if parserVersion = strings.TrimSpace(parserVersion); parserVersion != "" {
		parserVersionPointer = &parserVersion
	}

	return productparse.StoreInput{
		ProductSource:     source.Source,
		ProductSourceCode: source.SourceCode,
		ProductID:         productID,
		ParserVersion:     parserVersionPointer,
		SourceSnapshot:    source,
		CandidateSnapshot: r.Product,
		Issues:            append([]productparse.Issue(nil), r.Issues...),
	}
}
