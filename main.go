package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/millancore/dkl/internal/container"
	"github.com/millancore/dkl/internal/render"
)

type options struct {
	columns    []string
	detail     bool
	dockerArgs []string
}

func main() {
	opts := parseArgs()

	args := append([]string{"ps", "--format", "{{json .}}"}, opts.dockerArgs...)
	out, err := exec.Command("docker", args...).Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error running docker ps: %v\n", err)
		os.Exit(1)
	}

	raw := strings.TrimSpace(string(out))
	if raw == "" {
		fmt.Println("No containers found.")
		return
	}

	var containers []container.Container
	for _, line := range strings.Split(raw, "\n") {
		var c container.Container
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			fmt.Fprintf(os.Stderr, "error parsing container: %v\n", err)
			continue
		}
		containers = append(containers, c)
	}

	if len(containers) == 0 {
		fmt.Println("No containers found.")
		return
	}

	if opts.detail {
		render.Detail(containers, opts.columns)
	} else {
		render.Table(containers, opts.columns)
	}
}

func parseArgs() options {
	var opts options

	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]

		switch {
		case arg == "--help" || arg == "-h":
			printUsage()
			os.Exit(0)

		case arg == "--detail" || arg == "-d":
			opts.detail = true

		case arg == "--compact" || arg == "-c":
			opts.columns = []string{"id", "name", "state", "ports"}

		case strings.HasPrefix(arg, "--col="):
			opts.columns = splitColumns(strings.TrimPrefix(arg, "--col="))

		case arg == "--col" && i+1 < len(os.Args):
			i++
			opts.columns = splitColumns(os.Args[i])

		default:
			opts.dockerArgs = append(opts.dockerArgs, arg)
		}
	}

	return opts
}

func splitColumns(s string) []string {
	var cols []string
	for _, c := range strings.Split(s, ",") {
		c = strings.TrimSpace(c)
		if c != "" {
			cols = append(cols, strings.ToLower(c))
		}
	}
	return cols
}

func printUsage() {
	fmt.Print(`dkl - a better docker ps

Usage: dkl [options] [docker ps flags...]

Options:
  --compact, -c      Show only id, name, state and ports
  --col=COL1,COL2    Show only specific columns
  --detail, -d       Show full details for each container (vertical layout)
  --help, -h         Show this help

Available columns:
  id, name, image, state, status, ports, command, networks

Examples:
  dkl                          Default table view
  dkl -c                       Compact view (id, name, state, ports)
  dkl --col=id,name,ports      Show only ID, name and ports
  dkl --detail                 Full details per container
  dkl -d --col=ports,command   Detail view with only ports and command
  dkl -a                       Include stopped containers (passed to docker)
  dkl --filter name=redis      Filter containers (passed to docker)
`)
}
