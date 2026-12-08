package jumbo

import (
	"github.com/NiekNijland/jumbo-go/internal/jsontree"
)

// Store is a Jumbo store. Store ids are not unique per address (a store and its online fulfilment node
// can share one). Latitude, longitude and distance, which Jumbo sends as strings, are numbers here.
// Phone and Facilities are only set for a single store (Stores.Get); Facilities is nil for list results.
type Store struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	URL          *string          `json:"url"`
	Street       *string          `json:"street"`
	HouseNumber  *string          `json:"houseNumber"`
	City         *string          `json:"city"`
	PostalCode   *string          `json:"postalCode"`
	Latitude     *Number          `json:"latitude"`
	Longitude    *Number          `json:"longitude"`
	DistanceKm   *Number          `json:"distanceKm"`
	OpeningHours OpeningHours     `json:"openingHours"`
	Exceptions   []StoreException `json:"exceptions"`
	HomeDelivery *bool            `json:"homeDelivery"`
	Collection   *bool            `json:"collection"`
	InStore      *bool            `json:"inStore"`
	LocationType *string          `json:"locationType"`
	Phone        *string          `json:"phone"`
	Facilities   *StoreFacilities `json:"facilities"`
}

// OpeningHours are the regular opening hours per weekday. Special days are Store.Exceptions.
type OpeningHours struct {
	Monday    DayHours `json:"monday"`
	Tuesday   DayHours `json:"tuesday"`
	Wednesday DayHours `json:"wednesday"`
	Thursday  DayHours `json:"thursday"`
	Friday    DayHours `json:"friday"`
	Saturday  DayHours `json:"saturday"`
	Sunday    DayHours `json:"sunday"`
}

// Day returns the hours of a lower-case weekday such as "monday".
func (h OpeningHours) Day(weekday string) (DayHours, bool) {
	switch weekday {
	case "monday":
		return h.Monday, true
	case "tuesday":
		return h.Tuesday, true
	case "wednesday":
		return h.Wednesday, true
	case "thursday":
		return h.Thursday, true
	case "friday":
		return h.Friday, true
	case "saturday":
		return h.Saturday, true
	case "sunday":
		return h.Sunday, true
	default:
		return DayHours{}, false
	}
}

// DayHours are the opening hours of one weekday. The UTC values are what upstream sends as "HH:MM" (seconds
// dropped); OpensAt and ClosesAt are the Europe/Amsterdam local times for the next occurrence of that
// weekday on or after the reference date (the date of the client clock in Amsterdam). All four are nil when
// the store is closed that day or upstream sends nothing usable.
type DayHours struct {
	OpensAtUTC  *string `json:"opensAtUtc"`
	ClosesAtUTC *string `json:"closesAtUtc"`
	OpensAt     *string `json:"opensAt"`
	ClosesAt    *string `json:"closesAt"`
}

// StoreException is a special day (holiday hours). The timestamps are Jumbo's UTC strings verbatim;
// StartsOn is nil for a day the store is closed all day.
type StoreException struct {
	StartsOn *string `json:"startsOn"`
	EndsOn   *string `json:"endsOn"`
	Reason   *string `json:"reason"`
}

// StoreFacilities are the facilities of a single store (Stores.Get).
type StoreFacilities struct {
	PickUpType   *string `json:"pickUpType"`
	Parking      *string `json:"parking"`
	Pharmacy     *bool   `json:"pharmacy"`
	SelfScan     *bool   `json:"selfScan"`
	SelfCheckout *bool   `json:"selfCheckout"`
}

// StorePage is one page (ten stores, nearest first) of a store search by coordinates. TotalPages is the
// upstream value.
type StorePage struct {
	Stores     []Store `json:"stores"`
	TotalCount int     `json:"totalCount"`
	TotalPages int     `json:"totalPages"`
	Page       int     `json:"page"`
}

// weekdayNames lists the weekdays Monday first, as they are keyed upstream and in OpeningHours.
func weekdayNames() [daysPerWeek]string {
	return [...]string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
}

// storeSections are the nested objects of a store that must be objects when present.
type storeSections struct {
	location, address, hours, commerce, facilities, contact *jsontree.Object
}

func readStoreSections(item *jsontree.Object) (storeSections, error) {
	var sections storeSections

	for _, target := range []struct {
		key    string
		parent *jsontree.Object
		into   **jsontree.Object
	}{
		{"location", item, &sections.location},
		{"openingHours", item, &sections.hours},
		{"commerce", item, &sections.commerce},
		{"facilities", item, &sections.facilities},
		{"contact", item, &sections.contact},
	} {
		value, err := section(target.parent, target.key)
		if err != nil {
			return storeSections{}, err
		}

		*target.into = value
	}

	address, err := section(sections.location, "address")
	if err != nil {
		return storeSections{}, err
	}

	sections.address = address

	return sections, nil
}

// commerceFlags are the availability flags of a store.
type commerceFlags struct {
	homeDelivery, collection, inStore *bool
}

func parseCommerce(commerce *jsontree.Object) (commerceFlags, error) {
	var flags commerceFlags

	for _, target := range []struct {
		key  string
		into **bool
	}{
		{"homeDelivery", &flags.homeDelivery},
		{"collection", &flags.collection},
		{"inStore", &flags.inStore},
	} {
		value, err := available(commerce, target.key)
		if err != nil {
			return commerceFlags{}, err
		}

		*target.into = value
	}

	return flags, nil
}

func parseStore(item *jsontree.Object, today string) (Store, error) {
	sections, err := readStoreSections(item)
	if err != nil {
		return Store{}, err
	}

	id, err := requiredString(item.Get("storeId"))
	if err != nil {
		return Store{}, err
	}

	name, err := requiredString(item.Get("name"))
	if err != nil {
		return Store{}, err
	}

	openingHours, err := parseOpeningHours(sections.hours, today)
	if err != nil {
		return Store{}, err
	}

	exceptions, err := parseExceptions(sections.hours.Get("exceptions"))
	if err != nil {
		return Store{}, err
	}

	flags, err := parseCommerce(sections.commerce)
	if err != nil {
		return Store{}, err
	}

	return Store{
		ID:           id,
		Name:         name,
		URL:          absoluteURL(item.Get("websiteURL")),
		Street:       optionalString(sections.address.Get("street")),
		HouseNumber:  optionalString(sections.address.Get("houseNumber")),
		City:         optionalString(sections.address.Get("city")),
		PostalCode:   optionalString(sections.address.Get("postalCode")),
		Latitude:     numberFromAny(sections.location.Get("latitude")),
		Longitude:    numberFromAny(sections.location.Get("longitude")),
		DistanceKm:   numberFromAny(item.Get("distance")),
		OpeningHours: openingHours,
		Exceptions:   exceptions,
		HomeDelivery: flags.homeDelivery,
		Collection:   flags.collection,
		InStore:      flags.inStore,
		LocationType: optionalString(sections.facilities.Get("locationType")),
		Phone:        optionalString(sections.contact.Get("phoneNumber")),
		Facilities:   parseFacilities(sections.facilities),
	}, nil
}

func available(commerce *jsontree.Object, key string) (*bool, error) {
	entry, err := section(commerce, key)
	if err != nil {
		return nil, err
	}

	return optionalBool(entry.Get("available")), nil
}

func parseOpeningHours(hours *jsontree.Object, today string) (OpeningHours, error) {
	var days [daysPerWeek]DayHours

	for index, weekday := range weekdayNames() {
		day, err := parseDayHours(hours.Get(weekday), nextWeekday(today, index+1))
		if err != nil {
			return OpeningHours{}, err
		}

		days[index] = day
	}

	return OpeningHours{
		Monday: days[0], Tuesday: days[1], Wednesday: days[2], Thursday: days[3],
		Friday: days[4], Saturday: days[5], Sunday: days[6],
	}, nil
}

func parseDayHours(value any, date string) (DayHours, error) {
	hours, err := asObjectOrAbsent(value)
	if err != nil {
		return DayHours{}, err
	}

	opens := hourMinute(hours.Get("opensAt"))
	closes := hourMinute(hours.Get("closesAt"))

	return DayHours{
		OpensAtUTC:  opens,
		ClosesAtUTC: closes,
		OpensAt:     localHourMinute(date, opens),
		ClosesAt:    localHourMinute(date, closes),
	}, nil
}

func localHourMinute(date string, utc *string) *string {
	if utc == nil {
		return nil
	}

	local := amsterdamLocalHourMinute(date, *utc)

	return &local
}

func parseExceptions(value any) ([]StoreException, error) {
	items, err := optionalObjects(value)
	if err != nil {
		return nil, err
	}

	exceptions := make([]StoreException, 0, len(items))

	for _, item := range items {
		exceptions = append(exceptions, StoreException{
			StartsOn: optionalString(item.Get("startsOn")),
			EndsOn:   optionalString(item.Get("endsOn")),
			Reason:   optionalString(item.Get("reason")),
		})
	}

	return exceptions, nil
}

// parseFacilities returns nil unless upstream sent at least one of the detail fields (a list result has
// only locationType).
func parseFacilities(facilities *jsontree.Object) *StoreFacilities {
	detail := false

	for _, key := range []string{"pickUpType", "parking", "pharmacy", "selfScan", "selfCheckout"} {
		detail = detail || facilities.Has(key)
	}

	if !detail {
		return nil
	}

	return &StoreFacilities{
		PickUpType:   optionalString(facilities.Get("pickUpType")),
		Parking:      optionalString(facilities.Get("parking")),
		Pharmacy:     optionalBool(facilities.Get("pharmacy")),
		SelfScan:     optionalBool(facilities.Get("selfScan")),
		SelfCheckout: optionalBool(facilities.Get("selfCheckout")),
	}
}
