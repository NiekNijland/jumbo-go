package jumbo

import (
	"context"

	"github.com/NiekNijland/jumbo-go/internal/jsontree"
)

// Categories reads the category tree and the products of a category. The tree carries names and paths
// but no category ids: take the ids from Product.Categories.
type Categories struct {
	http *exchanger
}

// CategoryNode is a node of the category tree. Path is the upstream seoURL. Children is empty for a leaf
// and below the requested depth.
type CategoryNode struct {
	Name     string         `json:"name"`
	Path     *string        `json:"path"`
	Children []CategoryNode `json:"children"`
}

// Tree returns the category tree, depth levels (1 to 4). DefaultTreeDepth is 2.
func (c Categories) Tree(ctx context.Context, depth int) ([]CategoryNode, error) {
	if err := validateRange(depth, 1, maxDepth, "The depth"); err != nil {
		return nil, err
	}

	data, err := c.http.query(ctx, documentCategoriesTree, object{{"depth", depth}, {"megaMenuEnabled", true}})
	if err != nil {
		return nil, err
	}

	if !data.Has("categoriesTree") {
		return nil, malformed()
	}

	items, err := optionalObjects(data.Get("categoriesTree"))
	if err != nil {
		return nil, err
	}

	return parseNodes(items)
}

func parseNodes(items []*jsontree.Object) ([]CategoryNode, error) {
	nodes := make([]CategoryNode, 0, len(items))

	for _, item := range items {
		name, err := requiredString(item.Get("name"))
		if err != nil {
			return nil, err
		}

		children, err := optionalObjects(item.Get("children"))
		if err != nil {
			return nil, err
		}

		parsed, err := parseNodes(children)
		if err != nil {
			return nil, err
		}

		nodes = append(nodes, CategoryNode{Name: name, Path: optionalString(item.Get("seoURL")), Children: parsed})
	}

	return nodes, nil
}

// Products returns the products of a category by its id (for example 1460967906576), never by its path.
// The limit is 1 to 100 and soft upstream. DefaultLimit is 25.
func (c Categories) Products(ctx context.Context, categoryID string, offset, limit int) (ProductPage, error) {
	if err := validateCategoryID(categoryID); err != nil {
		return ProductPage{}, err
	}

	if err := validateOffset(offset); err != nil {
		return ProductPage{}, err
	}

	if err := validateLimit(limit, maxLimit); err != nil {
		return ProductPage{}, err
	}

	input := object{{"searchType", "category"}, {keySearchTerms, categoryID}, {keyOffSet, offset}, {keyLimit, limit}}

	data, err := c.http.query(ctx, documentSearchProducts, object{{keyInput, input}})
	if err != nil {
		return ProductPage{}, err
	}

	search, err := asObject(data.Get("searchProducts"))
	if err != nil {
		return ProductPage{}, err
	}

	return parsePage(search, offset, limit)
}
