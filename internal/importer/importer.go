// Copyright 2026 Ekaterina Godulyan
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package importer

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"scoriadb/pkg/scoria"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

type importOptions struct {
	format string
	batch  int
	dbPath string
}

func NewCommand() *cobra.Command {
	opts := &importOptions{}

	cmd := &cobra.Command{
		Use:   "import [file]",
		Short: "Import logs from JSON Lines or plain text files",
		Long: `Import logs from a file or stdin into ScoriaDB.
Supports JSON Lines (each line is a JSON object) and plain text.
If no file is provided, reads from stdin.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runImport(opts, args)
		},
	}

	cmd.Flags().StringVarP(&opts.format, "format", "f", "auto", "Input format: auto, json, text")
	cmd.Flags().IntVarP(&opts.batch, "batch", "b", 5000, "Batch size for writes")
	cmd.Flags().StringVarP(&opts.dbPath, "db", "d", "./data", "Path to database directory")

	return cmd
}

func runImport(opts *importOptions, args []string) error {
	// Open input
	var input io.Reader
	if len(args) == 0 || args[0] == "-" {
		input = os.Stdin
		fmt.Fprintln(os.Stderr, "Reading from stdin...")
	} else {
		file, err := os.Open(args[0])
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}
		defer file.Close()
		input = file
	}

	// Open database
	db, err := scoria.Open(scoria.Options{WorkDir: opts.dbPath})
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Ensure raw column family exists
	cfdb, ok := db.(scoria.CFDB)
	if !ok {
		return fmt.Errorf("database does not support column families")
	}
	err = cfdb.CreateCF("raw")
	if err != nil {
		// Log unexpected errors; "already exists" is fine
		if !strings.Contains(err.Error(), "already exists") {
			fmt.Fprintf(os.Stderr, "CreateCF error: %v\n", err)
		}
	}

	// Create batch
	batch := cfdb.NewBatchForCF("raw")
	scanner := bufio.NewScanner(input)
	lineNum := 0
	imported := 0
	start := time.Now()

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		key, err := generateKey(line, opts.format)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning line %d: %v\n", lineNum+1, err)
			continue
		}

		batch.AddPut([]byte(key), []byte(line))
		lineNum++
		imported++

		if batch.Size() >= opts.batch {
			if err := batch.Commit(); err != nil {
				return fmt.Errorf("batch commit failed: %w", err)
			}
			batch.Clear()
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading input: %w", err)
	}

	// Commit remaining batch
	if batch.Size() > 0 {
		if err := batch.Commit(); err != nil {
			return fmt.Errorf("final batch commit failed: %w", err)
		}
	}

	elapsed := time.Since(start)
	rate := float64(imported) / elapsed.Seconds()
	fmt.Printf("Imported %d logs in %v (%.2f logs/sec)\n", imported, elapsed, rate)
	fmt.Fprintf(os.Stderr, "CFs after import: %v\n", cfdb.ListCFs())
	return nil
}
func generateKey(line, format string) (string, error) {
	var timestamp time.Time
	var err error

	if format == "auto" || format == "json" {
		var data map[string]interface{}
		if err = json.Unmarshal([]byte(line), &data); err == nil {
			// Try to extract timestamp
			if ts, ok := data["timestamp"]; ok {
				switch v := ts.(type) {
				case string:
					if t, e := time.Parse(time.RFC3339Nano, v); e == nil {
						timestamp = t
					} else if t, e := time.Parse(time.RFC3339, v); e == nil {
						timestamp = t
					} else if format == "json" {
						return "", fmt.Errorf("invalid timestamp format: %s", v)
					}
				case float64:
					// Unix timestamp
					timestamp = time.Unix(int64(v), 0)
				}
			}
		}
		if format == "json" && err != nil {
			return "", fmt.Errorf("invalid JSON: %w", err)
		}
	}

	if timestamp.IsZero() {
		timestamp = time.Now()
	}

	uuid := uuid.New().String()
	return fmt.Sprintf("logs:%s:%s", timestamp.Format(time.RFC3339Nano), uuid), nil
}