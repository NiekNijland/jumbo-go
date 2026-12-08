package jumbo_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	jumbo "github.com/NiekNijland/jumbo-go"
	"github.com/NiekNijland/jumbo-go/jumbotest"
)

// documentHashes pin the documents byte for byte to docs/jumbo-graphql-documents.md of the spec, which is
// the single source for every port.
var documentHashes = map[string]string{
	"SdkSearchProducts":      "207cb47064be9d57960d196b54e1fa2ef7ef70dae832c3e16bd3dc68e61e20f0",
	"SdkSearchSuggestions":   "9c5998066979e3e7f196cc237d88afbeed98ee27a09ee36e67c9fc172216e2a6",
	"SdkProduct":             "682e979059a855be4f3e48dc0c0edc071131b62b7b4d65e0e850208064ff43aa",
	"SdkProducts":            "dabd74d247a404b132758192976c7dccc5db906a1e2543a3a1729b000369e352",
	"SdkCategoriesTree":      "de7c2957d5c07ecc339484240be982bf4b3a85340e2a1d6a053a219b8eb39095",
	"SdkPromotionTab":        "2a51ae0ce22efc6f90eba0183d371414f4c15acccca9ce057a5d7cad9cbcfb11",
	"SdkPromotion":           "55289c173d6de5594352f489c601e4ec8ba82c9ec79b7078b580a6b78f77733f",
	"SdkStoresByCoordinates": "c5e70aa67132deba67d5bf8287f964c7c38ec9350ccd84c28744493db80ac19f",
	"SdkStore":               "22ac577393bff2e59bc6b5e32b9a9558c4c51bb0701d4f2bc6915e5d967842d2",
	"SdkSearchRecipes":       "d70bc15ba77015e6d0a550cf6e5fde14d9cbd27e70fef8d55eb5141809c30be7",
	"SdkRecipe":              "beae933b4d15b5f034387130cc7be3314e906a1d4b78750f90a2b52caa0df3c5",
}

func TestEveryDocumentIsANamedQueryWithoutTrailingWhitespace(t *testing.T) {
	t.Parallel()

	documents := jumbo.Documents()
	equal(t, len(documents), 11)

	for name, document := range documents {
		if !strings.HasPrefix(document, "query "+name+"(") {
			t.Errorf("%s does not start with its operation name", name)
		}

		equal(t, strings.TrimRight(document, " \t\r\n"), document)
		notContains(t, document, "\r")
		notContains(t, document, "\t")
		notContains(t, document, string(rune(0x2014)))
		notContains(t, document, "__schema")
		notContains(t, document, "mutation")
		equal(t, strings.Count(document, "{"), strings.Count(document, "}"))
	}
}

func TestEveryDocumentMatchesItsPinnedHash(t *testing.T) {
	t.Parallel()

	for name, document := range jumbo.Documents() {
		sum := sha256.Sum256([]byte(document))

		if got := hex.EncodeToString(sum[:]); got != documentHashes[name] {
			t.Errorf("document %s changed: sha256 %s, pinned %s", name, got, documentHashes[name])
		}
	}
}

func TestTheFakeOperationNamesMatchTheDocuments(t *testing.T) {
	t.Parallel()

	names := []string{
		jumbotest.OperationSearchProducts, jumbotest.OperationSearchSuggestions, jumbotest.OperationProduct,
		jumbotest.OperationProducts, jumbotest.OperationCategoriesTree, jumbotest.OperationPromotionTab,
		jumbotest.OperationPromotion, jumbotest.OperationStoresByCoordinates, jumbotest.OperationStore,
		jumbotest.OperationSearchRecipes, jumbotest.OperationRecipe,
	}

	equal(t, len(names), len(jumbo.Documents()))

	for _, name := range names {
		if _, known := jumbo.Documents()[name]; !known {
			t.Errorf("no document for operation %s", name)
		}
	}
}

func TestEveryOperationSendsItsOwnDocument(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	h := newHarness(t, jumbo.WithReadAttempts(1))

	calls := map[string]func() error{
		"SdkSearchProducts":      func() error { _, err := h.Client.Products().Search(ctx, searchOptions(t, "x")); return err },
		"SdkSearchSuggestions":   func() error { _, err := h.Client.Products().Suggest(ctx, "x"); return err },
		"SdkProduct":             func() error { _, err := h.Client.Products().Get(ctx, "1AB"); return err },
		"SdkProducts":            func() error { _, err := h.Client.Products().Many(ctx, []string{"1AB"}); return err },
		"SdkCategoriesTree":      func() error { _, err := h.Client.Categories().Tree(ctx, 2); return err },
		"SdkPromotionTab":        func() error { _, err := h.Client.Promotions().Current(ctx); return err },
		"SdkPromotion":           func() error { _, err := h.Client.Promotions().Get(ctx, "1"); return err },
		"SdkStoresByCoordinates": func() error { _, err := h.Client.Stores().Near(ctx, 52, 5, 0); return err },
		"SdkStore":               func() error { _, err := h.Client.Stores().Get(ctx, "1"); return err },
		"SdkSearchRecipes":       func() error { _, err := h.Client.Recipes().Search(ctx, "x", 0, 1); return err },
		"SdkRecipe":              func() error { _, err := h.Client.Recipes().Get(ctx, "1"); return err },
	}

	equal(t, len(calls), 11)

	for operation, call := range calls {
		_ = call()

		requests := h.Transport.RequestsFor(operation)
		equal(t, len(requests), 1)
		equal(t, jumbotest.Payload(requests[0])["query"].(string), jumbo.Documents()[operation])
	}

	equal(t, len(h.Transport.Requests()), 11)
}
