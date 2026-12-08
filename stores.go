package jumbo

import (
	"context"
)

// Stores reads stores by coordinates (ten per page, nearest first) and one store by id, with opening
// hours converted to Europe/Amsterdam local times.
type Stores struct {
	http  *exchanger
	clock Clock
}

// Near returns one page of stores near a point, nearest first. Coordinates are sent as strings, as
// upstream requires (at most six decimals). Page is 0 to 50.
func (s Stores) Near(ctx context.Context, latitude, longitude float64, page int) (StorePage, error) {
	if err := validateLatitude(latitude); err != nil {
		return StorePage{}, err
	}

	if err := validateLongitude(longitude); err != nil {
		return StorePage{}, err
	}

	if err := validateRange(page, 0, maxPage, "The page"); err != nil {
		return StorePage{}, err
	}

	input := object{
		{"latitude", formatCoordinate(latitude)},
		{"longitude", formatCoordinate(longitude)},
		{"page", page},
	}

	data, err := s.http.query(ctx, documentStoresByCoordinates, object{{keyInput, input}})
	if err != nil {
		return StorePage{}, err
	}

	search, err := asObject(data.Get("storesByCoordinates"))
	if err != nil {
		return StorePage{}, err
	}

	items, err := optionalObjects(search.Get("stores"))
	if err != nil {
		return StorePage{}, err
	}

	today := s.today()
	stores := make([]Store, 0, len(items))

	for _, item := range items {
		store, err := parseStore(item, today)
		if err != nil {
			return StorePage{}, err
		}

		stores = append(stores, store)
	}

	totalCount, err := requiredCount(search.Get("totalCount"))
	if err != nil {
		return StorePage{}, err
	}

	totalPages, err := requiredCount(search.Get("totalPages"))
	if err != nil {
		return StorePage{}, err
	}

	returned := page
	if reported := optionalInteger(search.Get("page")); reported != nil {
		returned = *reported
	}

	return StorePage{Stores: stores, TotalCount: totalCount, TotalPages: totalPages, Page: returned}, nil
}

// Get returns one store by id (for example 4735), with phone number and facilities; an unknown id is
// ReasonNotFound.
func (s Stores) Get(ctx context.Context, storeID string) (Store, error) {
	if err := validateStoreID(storeID); err != nil {
		return Store{}, err
	}

	data, err := s.http.query(ctx, documentStore, object{{"storeId", storeID}})
	if err != nil {
		return Store{}, err
	}

	value, err := presentValue(data, "storeV2", "Store not found.")
	if err != nil {
		return Store{}, err
	}

	store, err := asObject(value)
	if err != nil {
		return Store{}, err
	}

	return parseStore(store, s.today())
}

func (s Stores) today() string {
	return amsterdamDateAt(s.clock.Now())
}
