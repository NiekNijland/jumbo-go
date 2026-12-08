package jumbo

import "github.com/NiekNijland/jumbo-go/internal/jsontree"

// presentValue reads a field that must be present: a missing key is an invalid response, a null value is
// the unknown-id answer and becomes ReasonNotFound with the given message.
func presentValue(data *jsontree.Object, key, notFoundMessage string) (any, error) {
	if !data.Has(key) {
		return nil, malformed()
	}

	value := data.Get(key)
	if value == nil {
		return nil, notFound(notFoundMessage, 0)
	}

	return value, nil
}
