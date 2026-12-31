package elasticsearch

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"

	es "github.com/grafana/grafana-elasticsearch-datasource/pkg/elasticsearch/client"
)

const (
	esqlStatsCommand      = "STATS"
	esqlPromQLCommand     = "PROMQL"
	esqlCommandDelimiters = "|,;"
)

// processEsqlLogsResponse processes ES|QL response for logs queries
// Similar to how logs are processed in logs_response_processor.go
func processEsqlLogsResponse(response *es.EsqlResponse, target *Query, configuredFields es.ConfiguredFields, dataplaneEnabled bool) (*backend.DataResponse, error) {
	if response == nil || len(response.Columns) == 0 {
		frame := data.NewFrame(target.RefID)
		if dataplaneEnabled {
			// Match the search path, whose zero-hit frame is fully tagged.
			frame.Fields = buildLogLinesCanonicalFields(nil, nil, configuredFields, nil)
			setPreferredVisType(frame, data.VisTypeLogs)
			setLogLinesFrameMeta(frame)
		}
		return &backend.DataResponse{Frames: []*data.Frame{frame}}, nil
	}

	// Build column index map for quick lookup
	colIndexMap := make(map[string]int)
	for i, col := range response.Columns {
		colIndexMap[col.Name] = i
	}

	// Convert ES|QL rows to document maps (similar to how logs processor handles hits)
	docs := make([]map[string]interface{}, len(response.Values))
	propNames := make(map[string]bool)
	var rowIDs []string
	if dataplaneEnabled {
		rowIDs = make([]string, len(response.Values))
	}

	for rowIdx, row := range response.Values {
		doc := make(map[string]interface{})

		for colIdx, col := range response.Columns {
			if colIdx < len(row) && row[colIdx] != nil {
				value := esqlDocValue(row[colIdx])
				doc[col.Name] = value
				propNames[col.Name] = true

				// Map configured log level field to "level"
				if configuredFields.LogLevelField != "" && col.Name == configuredFields.LogLevelField {
					doc["level"] = value
				}
			}
		}

		if dataplaneEnabled {
			rowIDs[rowIdx] = esqlRowID(doc, rowIdx)
		} else if _, hasID := doc["id"]; !hasID {
			// Legacy frames synthesise an id only when the row carries neither
			// an `id` nor a METADATA `_id` column.
			if _, hasUnderscoreID := doc["_id"]; !hasUnderscoreID {
				doc["id"] = fmt.Sprintf("esql-row-%d", rowIdx)
			}
		}

		// Create _source JSON string for logs panel compatibility
		sourceBytes, _ := json.Marshal(doc)
		doc["_source"] = string(sourceBytes)

		docs[rowIdx] = doc
	}

	sortedPropNames := sortPropNames(propNames, configuredFields, true)
	fields := processDocsToDataFrameFields(docs, sortedPropNames, configuredFields, !dataplaneEnabled)

	if dataplaneEnabled {
		// ES|QL columns have no _source/fields distinction, so all keys are
		// regular Field-category labels; pass nil metadata for every row.
		canonical := buildLogLinesCanonicalFields(docs, rowIDs, configuredFields, nil)
		fields = prependLogLinesCanonicalFields(canonical, fields)
	}

	frame := data.NewFrame(target.RefID, fields...)
	setPreferredVisType(frame, data.VisTypeLogs)
	if dataplaneEnabled {
		setLogLinesFrameMeta(frame)
	}

	// Set logs metadata
	limit := defaultSize
	if len(target.Metrics) > 0 {
		limit = stringToIntWithDefaultValue(target.Metrics[0].Settings.Get("limit").MustString(), defaultSize)
	}
	setLogsCustomMeta(frame, map[string]bool{}, limit, len(response.Values))

	return &backend.DataResponse{
		Frames: []*data.Frame{frame},
	}, nil
}

// esqlDocValue returns the value a decoded _source document holds, so the
// log builders shared with the DSL path get the float64 they expect.
func esqlDocValue(value interface{}) interface{} {
	n, ok := value.(json.Number)
	if !ok {
		return value
	}
	f, _ := n.Float64()
	return f
}

// esqlRowID derives the canonical log-line id for an ES|QL row. A query that
// projects METADATA _id (and _index) yields the document's identity in the
// same <_index>#<_id> form as the search path. Otherwise the row position is
// the only handle available; it is stable within one response only, so a
// pinned or linked row may resolve to a different line after a refresh.
func esqlRowID(doc map[string]interface{}, rowIdx int) string {
	id, ok := doc["_id"].(string)
	if !ok {
		return fmt.Sprintf("esql-row-%d", rowIdx)
	}
	if index, ok := doc["_index"].(string); ok {
		return index + "#" + id
	}
	return id
}

// processEsqlRawDataResponse processes ES|QL response for raw_data queries (table format)
// This is the default processing mode for ES|QL responses
// It uses ES|QL column type metadata to properly handle datetime columns
func processEsqlRawDataResponse(response *es.EsqlResponse, target *Query) (*backend.DataResponse, error) {
	if response == nil || len(response.Columns) == 0 {
		return &backend.DataResponse{
			Frames: []*data.Frame{data.NewFrame(target.RefID)},
		}, nil
	}

	// Create fields directly from ES|QL columns using type metadata
	fields := processEsqlColumnsToFields(response)

	frame := data.NewFrame(target.RefID, fields...)
	setPreferredVisType(frame, data.VisTypeTable)

	return &backend.DataResponse{
		Frames: []*data.Frame{frame},
	}, nil
}

// esqlColumnLayout holds the indices of time, value, and breakdown columns
// identified from an ES|QL response.
type esqlColumnLayout struct {
	timeColIdx       int
	valueColIdx      int
	breakdownColIdxs []int
}

// classifyEsqlColumns inspects ES|QL column metadata and returns the indices
// of the first date column (time), the first numeric column (value), and all
// remaining columns (breakdown dimensions).
func classifyEsqlColumns(columns []es.EsqlColumn) esqlColumnLayout {
	layout := esqlColumnLayout{timeColIdx: -1, valueColIdx: -1}

	for i, col := range columns {
		switch col.Type {
		case "date", "date_nanos":
			if layout.timeColIdx == -1 {
				layout.timeColIdx = i
			}
		case "long", "integer", "short", "byte", "unsigned_long", "counter_long", "counter_integer",
			"double", "float", "half_float", "scaled_float", "counter_double":
			if layout.valueColIdx == -1 {
				layout.valueColIdx = i
			}
		}
	}

	for i := range columns {
		if i != layout.timeColIdx && i != layout.valueColIdx {
			layout.breakdownColIdxs = append(layout.breakdownColIdxs, i)
		}
	}

	return layout
}

// buildEsqlSingleSeriesFrame creates a single time series frame from rows
// when there are no breakdown columns.
func buildEsqlSingleSeriesFrame(response *es.EsqlResponse, layout esqlColumnLayout, metricName string) *data.Frame {
	timeVector := make([]time.Time, 0, len(response.Values))
	valueVector := make([]*float64, 0, len(response.Values))

	for _, row := range response.Values {
		if layout.timeColIdx >= len(row) {
			continue
		}
		ts, ok := parseEsqlDateTime(row[layout.timeColIdx])
		if !ok {
			continue
		}
		var value *float64
		if layout.valueColIdx < len(row) && row[layout.valueColIdx] != nil {
			if v, ok := toFloat64(row[layout.valueColIdx]); ok {
				value = &v
			}
		}
		timeVector = append(timeVector, ts)
		valueVector = append(valueVector, value)
	}

	if len(timeVector) == 0 {
		return nil
	}

	frame := newTimeSeriesFrame(timeVector, nil, valueVector)
	frame.Name = metricName
	return frame
}

// esqlSeriesData holds accumulated time/value vectors and labels for a single
// breakdown group.
type esqlSeriesData struct {
	timeVector  []time.Time
	valueVector []*float64
	labels      map[string]string
}

// buildEsqlMultiSeriesFrames groups rows by breakdown column values and returns
// one time series frame per unique combination of breakdown values.
func buildEsqlMultiSeriesFrames(response *es.EsqlResponse, layout esqlColumnLayout, metricName string) []*data.Frame {
	seriesMap := make(map[string]*esqlSeriesData)
	var seriesOrder []string

	for _, row := range response.Values {
		if layout.timeColIdx >= len(row) {
			continue
		}
		ts, ok := parseEsqlDateTime(row[layout.timeColIdx])
		if !ok {
			continue
		}

		// Build the group key and labels from breakdown columns
		labels := make(map[string]string, len(layout.breakdownColIdxs))
		keyParts := make([]interface{}, len(layout.breakdownColIdxs))
		for i, colIdx := range layout.breakdownColIdxs {
			val := ""
			// A null cell keys as "", matching its "" label.
			keyParts[i] = ""
			if colIdx < len(row) && row[colIdx] != nil {
				val, _ = toString(row[colIdx])
				keyParts[i] = row[colIdx]
			}
			labels[response.Columns[colIdx].Name] = val
		}
		rawKey, _ := json.Marshal(keyParts)
		key := string(rawKey)

		var value *float64
		if layout.valueColIdx < len(row) && row[layout.valueColIdx] != nil {
			if v, ok := toFloat64(row[layout.valueColIdx]); ok {
				value = &v
			}
		}

		sd, exists := seriesMap[key]
		if !exists {
			sd = &esqlSeriesData{labels: labels}
			seriesMap[key] = sd
			seriesOrder = append(seriesOrder, key)
		}
		sd.timeVector = append(sd.timeVector, ts)
		sd.valueVector = append(sd.valueVector, value)
	}

	if len(seriesOrder) == 0 {
		return nil
	}

	frames := make([]*data.Frame, 0, len(seriesOrder))
	for _, key := range seriesOrder {
		sd := seriesMap[key]
		frame := newTimeSeriesFrame(sd.timeVector, sd.labels, sd.valueVector)
		frame.Name = metricName
		frames = append(frames, frame)
	}
	return frames
}

// processEsqlMetricsResponse processes ES|QL response for metrics queries.
// It maps a time column + numeric value column to a timeseries-multi frame
// to match the shape returned by regular/raw DSL metrics queries.
// When breakdown columns are present (columns that are neither time nor numeric),
// rows are grouped by unique breakdown values and separate frames are created.
func processEsqlMetricsResponse(response *es.EsqlResponse, target *Query) (*backend.DataResponse, error) {
	if !hasEsqlMetricsCommand(target.RawQuery) {
		return &backend.DataResponse{}, nil
	}

	if response == nil || len(response.Columns) == 0 {
		return &backend.DataResponse{
			Frames: []*data.Frame{data.NewFrame(target.RefID)},
		}, nil
	}

	layout := classifyEsqlColumns(response.Columns)

	if layout.timeColIdx == -1 || layout.valueColIdx == -1 {
		return processEsqlRawDataResponse(response, target)
	}

	metricName := getMetricName(countType)
	if len(target.Metrics) > 0 && target.Metrics[0] != nil && target.Metrics[0].Type != "" {
		metricName = getMetricName(target.Metrics[0].Type)
	}

	if len(layout.breakdownColIdxs) == 0 {
		frame := buildEsqlSingleSeriesFrame(response, layout, metricName)
		if frame == nil {
			return processEsqlRawDataResponse(response, target)
		}
		return &backend.DataResponse{
			Frames: []*data.Frame{frame},
		}, nil
	}

	frames := buildEsqlMultiSeriesFrames(response, layout, metricName)
	if frames == nil {
		return processEsqlRawDataResponse(response, target)
	}
	return &backend.DataResponse{
		Frames: frames,
	}, nil
}

// stripLeadingEsqlComments removes the comments and whitespace that precede
// the first ES|QL command in query. Only LEADING comments are stripped:
// removing interior comments naively would corrupt string literals that
// contain comment markers, for example URLs such as "http://example.com".
// Because stripping stops at the first non-comment content, string literals
// are never touched. A query that is entirely comments, or that opens with an
// unterminated block comment, yields an empty string.
func stripLeadingEsqlComments(query string) string {
	rest := query
	for {
		rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
		switch {
		case strings.HasPrefix(rest, "//"):
			// Line comment: drop through the end of the line.
			idx := strings.Index(rest, "\n")
			if idx == -1 {
				return ""
			}
			rest = rest[idx+1:]
		case strings.HasPrefix(rest, "/*"):
			// Block comment: drop through the matching terminator.
			idx := strings.Index(rest[2:], "*/")
			if idx == -1 {
				return ""
			}
			rest = rest[2+idx+2:]
		default:
			return rest
		}
	}
}

// hasEsqlMetricsCommand reports whether an ES|QL query contains a command that
// produces aggregated metric time series: the PROMQL source command or a STATS
// processing command.
func hasEsqlMetricsCommand(query string) bool {
	tokens := strings.Fields(strings.ToUpper(query))

	// PROMQL is a source command, so it can only appear as the first token.
	// ES|QL permits comments before the source command, so strip leading
	// comments before checking.
	promqlTokens := strings.Fields(strings.ToUpper(stripLeadingEsqlComments(query)))
	if len(promqlTokens) > 0 && strings.Trim(promqlTokens[0], esqlCommandDelimiters) == esqlPromQLCommand {
		return true
	}

	// STATS is a processing command and can appear anywhere in the pipeline.
	for _, token := range tokens {
		if strings.Trim(token, esqlCommandDelimiters) == esqlStatsCommand {
			return true
		}
	}

	return false
}

// processEsqlColumnsToFields creates data frame fields from ES|QL columns using type metadata
// This properly handles datetime columns based on ES|QL's column type information
func processEsqlColumnsToFields(response *es.EsqlResponse) []*data.Field {
	fields := make([]*data.Field, len(response.Columns))
	isFilterable := true

	for colIdx, col := range response.Columns {
		if hasEsqlMultiValue(response.Values, colIdx) {
			field := data.NewField(col.Name, nil, esqlJSONVector(response.Values, colIdx))
			field.Config = &data.FieldConfig{Filterable: &isFilterable}
			fields[colIdx] = field
			continue
		}

		switch col.Type {
		case "date", "date_nanos":
			// Handle datetime columns - parse ISO 8601 strings to time.Time
			// ES|QL uses "date" for standard datetime and "date_nanos" for nanosecond precision
			timeVector := make([]*time.Time, len(response.Values))
			for rowIdx, row := range response.Values {
				if colIdx < len(row) && row[colIdx] != nil {
					if t, ok := parseEsqlDateTime(row[colIdx]); ok {
						timeVector[rowIdx] = &t
					}
				}
			}
			field := data.NewField(col.Name, nil, timeVector)
			field.Config = &data.FieldConfig{Filterable: &isFilterable}
			fields[colIdx] = field

		case "long", "integer", "short", "byte", "counter_long", "counter_integer":
			// Handle integer columns
			intVector := make([]*int64, len(response.Values))
			for rowIdx, row := range response.Values {
				if colIdx < len(row) && row[colIdx] != nil {
					if v, ok := toInt64(row[colIdx]); ok {
						intVector[rowIdx] = &v
					}
				}
			}
			field := data.NewField(col.Name, nil, intVector)
			field.Config = &data.FieldConfig{Filterable: &isFilterable}
			fields[colIdx] = field

		case "unsigned_long":
			uintVector := make([]*uint64, len(response.Values))
			for rowIdx, row := range response.Values {
				if colIdx < len(row) && row[colIdx] != nil {
					if v, ok := toUint64(row[colIdx]); ok {
						uintVector[rowIdx] = &v
					}
				}
			}
			field := data.NewField(col.Name, nil, uintVector)
			field.Config = &data.FieldConfig{Filterable: &isFilterable}
			fields[colIdx] = field

		case "double", "float", "half_float", "scaled_float", "counter_double":
			// Handle float columns
			floatVector := make([]*float64, len(response.Values))
			for rowIdx, row := range response.Values {
				if colIdx < len(row) && row[colIdx] != nil {
					if v, ok := toFloat64(row[colIdx]); ok {
						floatVector[rowIdx] = &v
					}
				}
			}
			field := data.NewField(col.Name, nil, floatVector)
			field.Config = &data.FieldConfig{Filterable: &isFilterable}
			fields[colIdx] = field

		case "boolean":
			// Handle boolean columns
			boolVector := make([]*bool, len(response.Values))
			for rowIdx, row := range response.Values {
				if colIdx < len(row) && row[colIdx] != nil {
					if v, ok := row[colIdx].(bool); ok {
						boolVector[rowIdx] = &v
					}
				}
			}
			field := data.NewField(col.Name, nil, boolVector)
			field.Config = &data.FieldConfig{Filterable: &isFilterable}
			fields[colIdx] = field

		default:
			// Default to string for all other types
			stringVector := make([]*string, len(response.Values))
			for rowIdx, row := range response.Values {
				if colIdx < len(row) && row[colIdx] != nil {
					if v, ok := toString(row[colIdx]); ok {
						stringVector[rowIdx] = &v
					}
				}
			}
			field := data.NewField(col.Name, nil, stringVector)
			field.Config = &data.FieldConfig{Filterable: &isFilterable}
			fields[colIdx] = field
		}
	}

	return fields
}

func hasEsqlMultiValue(values [][]interface{}, colIdx int) bool {
	for _, row := range values {
		if colIdx < len(row) {
			if _, ok := row[colIdx].([]interface{}); ok {
				return true
			}
		}
	}
	return false
}

// esqlJSONVector returns column colIdx with each non-null cell as the JSON Elasticsearch sent.
func esqlJSONVector(values [][]interface{}, colIdx int) []*json.RawMessage {
	vector := make([]*json.RawMessage, len(values))
	for rowIdx, row := range values {
		if colIdx < len(row) && row[colIdx] != nil {
			if b, err := json.Marshal(row[colIdx]); err == nil {
				raw := json.RawMessage(b)
				vector[rowIdx] = &raw
			}
		}
	}
	return vector
}

// parseEsqlDateTime parses a datetime value from ES|QL response
func parseEsqlDateTime(value interface{}) (time.Time, bool) {
	switch v := value.(type) {
	case string:
		// Try parsing as ISO 8601 format (RFC3339)
		t, err := time.Parse(time.RFC3339, v)
		if err == nil {
			return t, true
		}
		// Try parsing as ISO 8601 with milliseconds
		t, err = time.Parse("2006-01-02T15:04:05.000Z", v)
		if err == nil {
			return t, true
		}
		// Try parsing without timezone
		t, err = time.Parse("2006-01-02T15:04:05", v)
		if err == nil {
			return t, true
		}
		// Try parsing with space separator (2006-01-02 15:04:05)
		t, err = time.Parse("2006-01-02 15:04:05", v)
		if err == nil {
			return t, true
		}
		return time.Time{}, false
	case json.Number:
		ms, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return time.Time{}, false
		}
		return time.UnixMilli(ms), true
	case float64:
		// Assume epoch milliseconds
		return time.UnixMilli(int64(v)), true
	case int64:
		// Assume epoch milliseconds
		return time.UnixMilli(v), true
	default:
		return time.Time{}, false
	}
}

// toInt64 converts a value to int64
func toInt64(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case json.Number:
		i, err := strconv.ParseInt(v.String(), 10, 64)
		return i, err == nil
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}

// toUint64 converts a value to uint64
func toUint64(value interface{}) (uint64, bool) {
	n, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	u, err := strconv.ParseUint(n.String(), 10, 64)
	return u, err == nil
}

// toFloat64 converts a value to float64
func toFloat64(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	case float64:
		return v, true
	case int64:
		return float64(v), true
	case int:
		return float64(v), true
	default:
		return 0, false
	}
}

// toString converts a value to string
func toString(value interface{}) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case json.Number:
		// Elasticsearch writes integral doubles as 2.0. Labels keep the form 2.
		if strings.ContainsAny(v.String(), ".eE") {
			f, _ := v.Float64()
			return strconv.FormatFloat(f, 'f', -1, 64), true
		}
		return v.String(), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case int64:
		return fmt.Sprintf("%d", v), true
	case bool:
		if v {
			return "true", true
		}
		return "false", true
	case []interface{}:
		b, err := json.Marshal(v)
		return string(b), err == nil
	default:
		return fmt.Sprintf("%v", value), true
	}
}

// processEsqlRawDocumentResponse processes ES|QL response for raw_document queries (JSON format)
// Each row is returned as a complete JSON document
func processEsqlRawDocumentResponse(response *es.EsqlResponse, target *Query) (*backend.DataResponse, error) {
	if response == nil || len(response.Columns) == 0 {
		return &backend.DataResponse{
			Frames: []*data.Frame{data.NewFrame(target.RefID)},
		}, nil
	}

	// Convert each row to a JSON document
	fieldVector := make([]*json.RawMessage, len(response.Values))

	for rowIdx, row := range response.Values {
		doc := make(map[string]interface{})

		for colIdx, col := range response.Columns {
			if colIdx < len(row) {
				doc[col.Name] = row[colIdx]
			}
		}

		bytes, err := json.Marshal(doc)
		if err != nil {
			continue
		}
		value := json.RawMessage(bytes)
		fieldVector[rowIdx] = &value
	}

	isFilterable := true
	field := data.NewField(target.RefID, nil, fieldVector)
	field.Config = &data.FieldConfig{Filterable: &isFilterable}

	frame := data.NewFrame(target.RefID, field)
	setPreferredVisType(frame, data.VisTypeTable)

	return &backend.DataResponse{
		Frames: []*data.Frame{frame},
	}, nil
}
