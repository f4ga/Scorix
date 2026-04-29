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

package query

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"scoriadb/pkg/scoria"
	"github.com/spf13/cobra"
)

type queryOptions struct {
	from    string
	to      string
	level   string
	message string
	where   []string
	limit   int
	output  string
	dbPath  string
}

func NewCommand() *cobra.Command {
	opts := &queryOptions{}

	cmd := &cobra.Command{
		Use:   "query",
		Short: "Search logs with filters",
		Long: `Search logs stored in ScoriaDB with filters by time, level, message, and arbitrary JSON fields.
Uses prefix Scan for efficient time‑range queries.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQuery(opts)
		},
	}

	cmd.Flags().StringVarP(&opts.from, "from", "f", "-10y", "Start of time range (RFC3339 or relative like -1h)")
	cmd.Flags().StringVarP(&opts.to, "to", "t", "now", "End of time range (RFC3339 or 'now')")
	cmd.Flags().StringVarP(&opts.level, "level", "l", "", "Filter by level (ERROR, WARN, INFO, DEBUG)")
	cmd.Flags().StringVarP(&opts.message, "message", "m", "", "Substring in message")
	cmd.Flags().StringSliceVarP(&opts.where, "where", "w", nil, "Filter by JSON field (field=value or field>=value)")
	cmd.Flags().IntVarP(&opts.limit, "limit", "n", 100, "Maximum number of results")
	cmd.Flags().StringVarP(&opts.output, "output", "o", "table", "Output format: table, json, jsonl")
	cmd.Flags().StringVarP(&opts.dbPath, "db", "d", "./data", "Path to database directory")

	return cmd
}

func runQuery(opts *queryOptions) error {
	// Parse time range
	from, err := parseTime(opts.from, time.Now())
	if err != nil {
		return fmt.Errorf("invalid --from: %w", err)
	}
	to, err := parseTime(opts.to, time.Now())
	if err != nil {
		return fmt.Errorf("invalid --to: %w", err)
	}
	if from.After(to) {
		return fmt.Errorf("--from must be before --to")
	}

	// Open database
	db, err := scoria.Open(scoria.Options{WorkDir: opts.dbPath})
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Ensure we have CFDB
	cfdb, ok := db.(scoria.CFDB)
	if !ok {
		return fmt.Errorf("database does not support column families")
	}

	// Build prefix for Scan (always use "logs:" because timestamps are part of the key)
	prefix := "logs:"

	// Get iterator
	iter := cfdb.ScanCF("raw", []byte(prefix))
	defer iter.Close()

	// Collect results
	results := make([]map[string]interface{}, 0, opts.limit)
	for iter.Next() {
		if len(results) >= opts.limit {
			break
		}
		key := iter.Key()
		value := iter.Value()

		// Parse key to extract timestamp
		ts, err := extractTimestamp(key)
		if err != nil {
			// skip malformed key
			continue
		}
		// Stop if timestamp exceeds --to
		if ts.After(to) {
			break
		}
		// Skip if before --from (when prefix is not precise)
		if ts.Before(from) {
			continue
		}

		// Parse log entry
		data := parseLogEntry(value)
		// Add metadata
		data["_key"] = string(key)
		data["_timestamp"] = ts

		// Apply filters
		if !filterLog(data, opts.level, opts.message, opts.where) {
			continue
		}

		// Add to results
		results = append(results, data)
	}
	if iter.Err() != nil {
		return fmt.Errorf("iteration error: %w", iter.Err())
	}

	// Output
	return outputResults(results, opts.output)
}

// parseTime parses a time string that can be RFC3339, "now", or relative like "-1h".
func parseTime(s string, now time.Time) (time.Time, error) {
	if s == "now" {
		return now, nil
	}
	// Try relative format
	if strings.HasPrefix(s, "-") {
		return parseRelativeTime(s, now)
	}
	// Try RFC3339
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		// Fallback to RFC3339 without nanoseconds
		t, err = time.Parse(time.RFC3339, s)
	}
	return t, err
}
// parseRelativeTime parses strings like "-1h", "-30m", "-1d".
func parseRelativeTime(s string, now time.Time) (time.Time, error) {
	// Remove leading '-'
	durStr := s[1:]
	var duration time.Duration
	switch durStr[len(durStr)-1] {
	case 'h':
		hours := 0
		if _, err := fmt.Sscanf(durStr, "%dh", &hours); err != nil {
			return time.Time{}, fmt.Errorf("invalid hour format: %s", s)
		}
		duration = time.Duration(hours) * time.Hour
	case 'm':
		minutes := 0
		if _, err := fmt.Sscanf(durStr, "%dm", &minutes); err != nil {
			return time.Time{}, fmt.Errorf("invalid minute format: %s", s)
		}
		duration = time.Duration(minutes) * time.Minute
	case 'd':
		days := 0
		if _, err := fmt.Sscanf(durStr, "%dd", &days); err != nil {
			return time.Time{}, fmt.Errorf("invalid day format: %s", s)
		}
		duration = time.Duration(days) * 24 * time.Hour
	case 'y':
		years := 0
		if _, err := fmt.Sscanf(durStr, "%dy", &years); err != nil {
			return time.Time{}, fmt.Errorf("invalid year format: %s", s)
		}
		duration = time.Duration(years) * 365 * 24 * time.Hour
	default:
		return time.Time{}, fmt.Errorf("unknown unit in relative time: %s", s)
	}
	return now.Add(-duration), nil
}

// extractTimestamp extracts timestamp from key "logs:<timestamp>:<uuid>"
func extractTimestamp(key []byte) (time.Time, error) {
	s := string(key)
	if !strings.HasPrefix(s, "logs:") {
		return time.Time{}, fmt.Errorf("malformed key: missing logs prefix")
	}
	// Remove "logs:"
	rest := s[len("logs:"):]
	// Find the last colon separating timestamp and uuid
	lastColon := strings.LastIndex(rest, ":")
	if lastColon == -1 {
		return time.Time{}, fmt.Errorf("malformed key: no colon after timestamp")
	}
	tsStr := rest[:lastColon]
	return time.Parse(time.RFC3339Nano, tsStr)
}

// parseLogEntry attempts to parse value as JSON; if fails, treats as plain text.
// Returns a map with at least "raw" and possibly other fields.
func parseLogEntry(value []byte) map[string]interface{} {
	var data map[string]interface{}
	if err := json.Unmarshal(value, &data); err == nil {
		// Ensure raw is included for reference
		data["_raw"] = string(value)
		return data
	}
	// Plain text
	return map[string]interface{}{
		"message": string(value),
		"_raw":    string(value),
	}
}

// filterLog applies level, message, and where filters to a parsed log entry.
func filterLog(data map[string]interface{}, level, message string, where []string) bool {
	// Level filter
	if level != "" {
		// Try common level fields
		if lvl, ok := data["level"].(string); !ok || !strings.EqualFold(lvl, level) {
			if lvl, ok := data["severity"].(string); !ok || !strings.EqualFold(lvl, level) {
				return false
			}
		}
	}

	// Message substring filter
	if message != "" {
		// Try common message fields
		msg := ""
		if m, ok := data["message"].(string); ok {
			msg = m
		} else if m, ok := data["msg"].(string); ok {
			msg = m
		} else {
			// fallback to raw text
			if raw, ok := data["_raw"].(string); ok {
				msg = raw
			} else {
				msg = ""
			}
		}
		if !strings.Contains(strings.ToLower(msg), strings.ToLower(message)) {
			return false
		}
	}

	// Where filters
	for _, cond := range where {
		if !applyWhereCondition(data, cond) {
			return false
		}
	}

	return true
}

// applyWhereCondition evaluates a single condition like "field=value" or "field>=value".
func applyWhereCondition(data map[string]interface{}, cond string) bool {
	// Split by operator
	ops := []string{"=", ">=", "<=", ">", "<", "!="}
	var op string
	var field, rest string
	for _, o := range ops {
		if strings.Contains(cond, o) {
			op = o
			parts := strings.SplitN(cond, o, 2)
			field = strings.TrimSpace(parts[0])
			rest = strings.TrimSpace(parts[1])
			break
		}
	}
	if op == "" {
		// No operator, treat as existence check
		_, exists := data[field]
		return exists
	}

	value, exists := data[field]
	if !exists {
		return false
	}

	// Convert rest to appropriate type based on value's type
	switch v := value.(type) {
	case string:
		// String comparison
		switch op {
		case "=":
			return v == rest
		case "!=":
			return v != rest
		case ">=":
			return v >= rest
		case "<=":
			return v <= rest
		case ">":
			return v > rest
		case "<":
			return v < rest
		}
	case float64:
		// Numeric comparison
		num, err := strconv.ParseFloat(rest, 64)
		if err != nil {
			return false
		}
		switch op {
		case "=":
			return v == num
		case "!=":
			return v != num
		case ">=":
			return v >= num
		case "<=":
			return v <= num
		case ">":
			return v > num
		case "<":
			return v < num
		}
	case bool:
		// Boolean comparison
		b, err := strconv.ParseBool(rest)
		if err != nil {
			return false
		}
		switch op {
		case "=":
			return v == b
		case "!=":
			return v != b
		}
	}
	// Unsupported type or operator
	return false
}

// outputResults prints results in the requested format.
func outputResults(results []map[string]interface{}, format string) error {
	switch format {
	case "table":
		return outputTable(results)
	case "json":
		return outputJSON(results, false)
	case "jsonl":
		return outputJSON(results, true)
	default:
		return fmt.Errorf("unknown output format: %s", format)
	}
}

// outputTable prints results as a simple table.
func outputTable(results []map[string]interface{}) error {
	if len(results) == 0 {
		fmt.Println("No logs found")
		return nil
	}
	// Print header
	fmt.Printf("%-30s %-10s %s\n", "TIMESTAMP", "LEVEL", "MESSAGE")
	fmt.Println(strings.Repeat("-", 80))
	for _, r := range results {
		ts, _ := r["_timestamp"].(time.Time)
		level := ""
		if l, ok := r["level"].(string); ok {
			level = l
		} else if l, ok := r["severity"].(string); ok {
			level = l
		}
		msg := ""
		if m, ok := r["message"].(string); ok {
			msg = m
		} else if m, ok := r["msg"].(string); ok {
			msg = m
		} else if raw, ok := r["_raw"].(string); ok {
			// truncate long raw
			if len(raw) > 50 {
				msg = raw[:47] + "..."
			} else {
				msg = raw
			}
		}
		fmt.Printf("%-30s %-10s %s\n", ts.Format(time.RFC3339), level, msg)
	}
	return nil
}

// outputJSON prints results as JSON array or JSON lines.
func outputJSON(results []map[string]interface{}, jsonl bool) error {
	// Remove internal fields before output
	cleaned := make([]map[string]interface{}, len(results))
	for i, r := range results {
		clean := make(map[string]interface{})
		for k, v := range r {
			if strings.HasPrefix(k, "_") {
				continue
			}
			clean[k] = v
		}
		// Add timestamp as a regular field if present
		if ts, ok := r["_timestamp"].(time.Time); ok {
			clean["timestamp"] = ts.Format(time.RFC3339Nano)
		}
		cleaned[i] = clean
	}

	var data []byte
	var err error
	if jsonl {
		// Each object on its own line
		for _, obj := range cleaned {
			line, err := json.Marshal(obj)
			if err != nil {
				return err
			}
			fmt.Println(string(line))
		}
		return nil
	} else {
		data, err = json.MarshalIndent(cleaned, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
	}
	return nil
}