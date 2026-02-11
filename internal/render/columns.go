package render

import "github.com/millancore/dkl/internal/container"

type column struct {
	key    string
	header string
	width  int
	get    func(container.Container) string
	color  func(string) string
}

var allColumns = []column{
	{key: "id", header: "ID", get: func(c container.Container) string { return c.ShortID() }},
	{key: "name", header: "NAME", get: func(c container.Container) string { return c.ShortName() }},
	{key: "image", header: "IMAGE", get: func(c container.Container) string { return c.ShortImage() }},
	{key: "state", header: "STATE", get: func(c container.Container) string { return c.State }, color: stateColor},
	{key: "status", header: "STATUS", get: func(c container.Container) string { return c.Status }},
	{key: "ports", header: "PORTS", get: func(c container.Container) string { return c.ShortPorts() }},
	{key: "command", header: "COMMAND", get: func(c container.Container) string { return c.Command }},
	{key: "networks", header: "NETWORKS", get: func(c container.Container) string { return c.Networks }},
}

var defaultColumns = []string{"id", "name", "image", "state", "status", "ports"}

func resolveColumns(selected []string) []column {
	if len(selected) == 0 {
		selected = defaultColumns
	}

	index := make(map[string]column, len(allColumns))
	for _, col := range allColumns {
		index[col.key] = col
	}

	var result []column
	for _, key := range selected {
		if col, ok := index[key]; ok {
			result = append(result, col)
		}
	}
	return result
}
