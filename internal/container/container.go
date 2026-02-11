package container

import "strings"

type Container struct {
	ID      string `json:"ID"`
	Names   string `json:"Names"`
	Image   string `json:"Image"`
	Command string `json:"Command"`
	State   string `json:"State"`
	Status  string `json:"Status"`
	Ports   string `json:"Ports"`
	Networks string `json:"Networks"`
}

// ShortID returns the first 12 characters of the container ID.
func (c Container) ShortID() string {
	if len(c.ID) > 12 {
		return c.ID[:12]
	}
	return c.ID
}

// ShortPorts simplifies port mappings for display.
// "0.0.0.0:80->80/tcp, [::]:80->80/tcp" becomes "80->80"
func (c Container) ShortPorts() string {
	if c.Ports == "" {
		return ""
	}

	seen := make(map[string]bool)
	var result []string

	for _, mapping := range strings.Split(c.Ports, ", ") {
		mapping = strings.TrimSpace(mapping)

		// Skip IPv6 duplicates like [::]:80->80/tcp
		if strings.HasPrefix(mapping, "[::]:") {
			continue
		}

		// "0.0.0.0:80->80/tcp" -> "0.0.0.0:80->80"
		mapping = strings.TrimSuffix(mapping, "/tcp")
		mapping = strings.TrimSuffix(mapping, "/udp")

		if !seen[mapping] {
			seen[mapping] = true
			result = append(result, mapping)
		}
	}

	return strings.Join(result, ", ")
}

// ShortName strips compose project prefix if present.
// "myproject-redis-1" stays as-is (already short enough).
func (c Container) ShortName() string {
	return c.Names
}

// ShortImage returns just image:tag without registry prefix.
func (c Container) ShortImage() string {
	parts := strings.Split(c.Image, "/")
	return parts[len(parts)-1]
}
