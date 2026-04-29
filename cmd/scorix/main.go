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

package main

import (
	"fmt"
	"os"

	"github.com/f4ga/sla/internal/importer"
	"github.com/f4ga/sla/internal/query"
	"github.com/spf13/cobra"
)

var dbPath string

func main() {
	rootCmd := &cobra.Command{
		Use:   "sla",
		Short: "Scoria Log Analyzer - high-performance log import, storage, and analysis",
		Long: `SLA (Scoria Log Analyzer) is a CLI tool for high-performance import,
storage, and analysis of logs using the embedded ScoriaDB database.
It demonstrates the advantages of ScoriaDB over traditional analyzers:
single binary, fast import, indexed field search, and real-time aggregation.`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// Ensure data directory exists
			if err := os.MkdirAll(dbPath, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to create data directory: %v\n", err)
				os.Exit(1)
			}
		},
	}

	rootCmd.PersistentFlags().StringVarP(&dbPath, "db", "d", "./data", "path to database directory")

	// Add subcommands
	rootCmd.AddCommand(importer.NewCommand())

	// Add query command
	rootCmd.AddCommand(query.NewCommand())

	// Placeholder commands for future implementation
	rootCmd.AddCommand(&cobra.Command{
		Use:   "stats",
		Short: "Aggregate logs with grouping and functions",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Stats command not yet implemented")
		},
	})
	rootCmd.AddCommand(&cobra.Command{
		Use:   "serve",
		Short: "Start gRPC server for remote access",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Serve command not yet implemented")
		},
	})

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}