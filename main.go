package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/josesfjunior/port_scan/models"
	"github.com/josesfjunior/port_scan/scanner"

	"github.com/spf13/cobra"
)

func parseHostSpec(spec string) (models.Host, error) {
	h := models.Host{}
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return h, errors.New("empty spec")
	}
	target := spec
	var portPart string
	if i := strings.Index(spec, ":"); i != -1 {
		target = spec[:i]
		portPart = spec[i+1:]
	}
	h.Target = target
	if portPart != "" {
		var numStr, typ string
		if j := strings.Index(portPart, "/"); j != -1 {
			numStr = portPart[:j]
			typ = portPart[j+1:]
		} else {
			numStr = portPart
			typ = "tcp"
		}
		n, err := strconv.Atoi(numStr)
		if err != nil {
			return h, fmt.Errorf("invalid port in spec %q: %v", spec, err)
		}
		p := models.Port{Type: strings.ToLower(strings.TrimSpace(typ)), Number: n}
		h.Port = &p
	}
	return h, nil
}

func parseJSONInput(data []byte) (models.Hosts, error) {
	var hs models.Hosts
	if err := json.Unmarshal(data, &hs); err == nil && len(hs.List) > 0 {
		return hs, nil
	}
	var slice []models.Host
	if err := json.Unmarshal(data, &slice); err == nil && len(slice) > 0 {
		return models.Hosts{List: slice}, nil
	}
	var h models.Host
	if err := json.Unmarshal(data, &h); err == nil && (h.Target != "" || h.Port != nil || (h.PortList != nil && len(h.PortList.List) > 0)) {
		return models.Hosts{List: []models.Host{h}}, nil
	}
	return models.Hosts{}, errors.New("could not interpret JSON as Host(s)")
}

func main() {
	// Flags for cobra
	var flagHost string
	var flagHosts string
	var flagJSON string
	var flagPretty bool
	var flagConcurrency int
	var flagTimeout int // seconds
	var flagOutput string

	rootCmd := &cobra.Command{
		Use:   "portscan",
		Short: "Convert hosts and check ports (controlled concurrency)",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Build Hosts input (priority: --json > --hosts > --host > stdin)
			var result models.Hosts

			if flagJSON != "" {
				jsonStr := flagJSON
				if strings.HasPrefix(jsonStr, "@") {
					fn := jsonStr[1:]
					b, err := os.ReadFile(fn)
					if err != nil {
						return fmt.Errorf("error reading file %s: %w", fn, err)
					}
					jsonStr = string(b)
				}
				hs, err := parseJSONInput([]byte(jsonStr))
				if err != nil {
					return fmt.Errorf("error parsing json: %w", err)
				}
				result = hs
			} else if flagHosts != "" {
				parts := strings.Split(flagHosts, ",")
				for _, p := range parts {
					h, err := parseHostSpec(p)
					if err != nil {
						return err
					}
					result.List = append(result.List, h)
				}
			} else if flagHost != "" {
				h, err := parseHostSpec(flagHost)
				if err != nil {
					return err
				}
				result.List = append(result.List, h)
			} else {
				// try stdin
				stat, _ := os.Stdin.Stat()
				if (stat.Mode() & os.ModeCharDevice) == 0 {
					b, err := io.ReadAll(os.Stdin)
					if err != nil {
						return err
					}
					if len(strings.TrimSpace(string(b))) == 0 {
						return errors.New("stdin is empty")
					}
					hs, err := parseJSONInput(b)
					if err != nil {
						return fmt.Errorf("error parsing json from stdin: %w", err)
					}
					result = hs
				} else {
					return errors.New("no input provided. use --host, --hosts or --json (or pass JSON via stdin)")
				}
			}

			// scanner config
			if flagConcurrency < 1 {
				flagConcurrency = 3
			}
			if flagTimeout < 1 {
				flagTimeout = 2
			}
			timeout := time.Duration(flagTimeout) * time.Second
			ctx := context.Background()

			// run scan (parallel)
			out := scanner.ScanHostsParallel(ctx, result, timeout, flagConcurrency)

			// marshal output JSON
			var b []byte
			var err error
			if flagPretty {
				b, err = json.MarshalIndent(out, "", "  ")
			} else {
				b, err = json.Marshal(out)
			}
			if err != nil {
				return err
			}

			// if output file provided, write to it; otherwise print to stdout
			if flagOutput != "" {
				if err := os.WriteFile(flagOutput, b, 0o644); err != nil {
					return fmt.Errorf("error writing output file %s: %w", flagOutput, err)
				}
				fmt.Fprintf(os.Stderr, "Wrote JSON to %s\n", flagOutput)
			} else {
				fmt.Println(string(b))
			}
			return nil
		},
	}

	rootCmd.Flags().StringVar(&flagHost, "host", "", "single host in form target[:port][/type] (e.g. example.com:80/tcp)")
	rootCmd.Flags().StringVar(&flagHosts, "hosts", "", "comma-separated hosts (e.g. h1:80/tcp,h2:22)")
	rootCmd.Flags().StringVar(&flagJSON, "json", "", "inline JSON or @file.json (accepts Host, []Host or {list:[...]})")
	rootCmd.Flags().BoolVar(&flagPretty, "pretty", true, "print indented JSON")
	rootCmd.Flags().IntVar(&flagConcurrency, "concurrency", 3, "how many TCP checks can run at the same time (default 3)")
	rootCmd.Flags().IntVar(&flagTimeout, "timeout", 2, "timeout per attempt in seconds (default 2)")
	rootCmd.Flags().StringVarP(&flagOutput, "output", "o", "", "write output JSON to file (e.g. -o result.json)")

	// Execute the command
	_ = rootCmd.Execute()
}
