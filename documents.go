package jumbo

// The GraphQL documents are fixed strings, one per operation, verified against the live service and byte
// identical in every port (see docs/data-sources.md). Never reformat, reorder or extend them, and never build
// a document from caller input: values travel as variables.
const (
	documentSearchProducts = `query SdkSearchProducts($input: ProductSearchInput!) {
  searchProducts(input: $input) {
    count
    start
    products {
      sku title subtitle brand link image weightMeasure netContent
      availability { isAvailable reason }
      price { price promoPrice pricePerUnit { price quantity unit } }
      promotions { id tags { text } start { iso } end { iso } }
    }
  }
}`

	documentSearchSuggestions = `query SdkSearchSuggestions($input: SearchSuggestionsInput!) {
  searchSuggestions(input: $input) {
    keywords { query displayText }
  }
}`

	documentProduct = `query SdkProduct($sku: String!) {
  product(sku: $sku) {
    sku title subtitle brand link image weightMeasure netContent
    ean rootCategory
    categories { id name path }
    ingredients storage
    productAllergens { contains mayContain }
    nutritionsTable { columns rows }
    nutriScore { value }
    images { image type }
    manufacturer { address phone website }
    availability { isAvailable reason }
    price { price promoPrice pricePerUnit { price quantity unit } }
    promotions { id tags { text } start { iso } end { iso } }
    quantityDetails { maxAmount minAmount stepAmount defaultAmount }
  }
}`

	documentProducts = `query SdkProducts($skus: [String!]!) {
  products(skus: $skus) {
    sku title subtitle brand link image weightMeasure netContent
    availability { isAvailable reason }
    price { price promoPrice pricePerUnit { price quantity unit } }
    promotions { id tags { text } start { iso } end { iso } }
  }
}`

	documentCategoriesTree = `query SdkCategoriesTree($depth: Int!, $megaMenuEnabled: Boolean!) {
  categoriesTree(depth: $depth, megaMenuEnabled: $megaMenuEnabled) {
    name seoURL
    children { name seoURL children { name seoURL children { name seoURL } } }
  }
}`

	documentPromotionTab = `query SdkPromotionTab($id: String!) {
  promotionTab(id: $id) {
    id
    runtimes {
      id title shortTitle
      sections { promotions { id title subtitle tags { text } url } }
    }
  }
}`

	documentPromotion = `query SdkPromotion($id: String!) {
  promotion(id: $id) {
    id title group isKiesAndMix url
    start { iso } end { iso }
    tags { text }
    products { sku }
  }
}`

	documentStoresByCoordinates = `query SdkStoresByCoordinates($input: StoresByCoordinatesInput!) {
  storesByCoordinates(input: $input) {
    totalCount totalPages page
    stores {
      storeId name distance websiteURL
      location { address { street houseNumber city postalCode } latitude longitude }
      openingHours {
        monday { opensAt closesAt } tuesday { opensAt closesAt } wednesday { opensAt closesAt }
        thursday { opensAt closesAt } friday { opensAt closesAt } saturday { opensAt closesAt }
        sunday { opensAt closesAt }
        exceptions { startsOn endsOn reason }
      }
      commerce { homeDelivery { available } collection { available } inStore { available } }
      facilities { locationType }
    }
  }
}`

	documentStore = `query SdkStore($storeId: String!) {
  storeV2(storeId: $storeId) {
    storeId name websiteURL
    location { address { street houseNumber city postalCode } latitude longitude }
    openingHours {
      monday { opensAt closesAt } tuesday { opensAt closesAt } wednesday { opensAt closesAt }
      thursday { opensAt closesAt } friday { opensAt closesAt } saturday { opensAt closesAt }
      sunday { opensAt closesAt }
      exceptions { startsOn endsOn reason }
    }
    commerce { homeDelivery { available } collection { available } inStore { available } }
    contact { phoneNumber }
    facilities { locationType pickUpType parking pharmacy selfScan selfCheckout }
  }
}`

	documentSearchRecipes = `query SdkSearchRecipes($input: RecipeSearchInput!) {
  searchRecipes(input: $input) {
    count start
    items {
      id title time link numberOfIngredients numberOfPersons calories course
      rating { count value }
    }
  }
}`

	documentRecipe = `query SdkRecipe($id: String!, $portions: Int) {
  recipe(id: $id, portions: $portions) {
    id title description time course dishType numberOfPersons fullImageUrl link
    instructions cookingTip kitchenUtensils { id name }
    ingredients { quantity name product { sku title price { price promoPrice } } }
  }
}`
)
