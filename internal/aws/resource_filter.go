package aws

import "github.com/kosli-dev/cli/internal/filters"

func appendMatchingAWSResources[T any](selected, resources []T, filter *filters.CompiledResourceFilter, name func(T) string) ([]T, error) {
	if !filter.IsSet() {
		return append(selected, resources...), nil
	}
	for _, resource := range resources {
		included, err := filter.ShouldInclude(name(resource))
		if err != nil {
			return selected, err
		}
		if included {
			selected = append(selected, resource)
		}
	}
	return selected, nil
}
